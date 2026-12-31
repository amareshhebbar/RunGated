package server

import (
	"context"
	"strings"
	"testing"
)

func originManifest(id, mode string) string {
	return `
apiVersion: rungated.dev/v0
kind: Agent
metadata: {id: ` + id + `, owner: qa@acme.example, purpose: Reads mail and pays bills, tenant: acme}
spec:
  model: {allowed: ["*"]}
  autonomy: {default: full_auto}
  origin: {mode: ` + mode + `}
  tools:
    - {name: read_mail, blastRadius: low}
    - {name: pay_bill, allowExtraArgs: true}
`
}

func TestOriginOverHTTP(t *testing.T) {
	e := newEnv(t, nil)
	for _, mode := range []string{"warn", "hold", "off"} {
		id := "o-" + mode
		if _, err := e.app.Registry.Register(context.Background(), []byte(originManifest(id, mode)), false); err != nil {
			t.Fatal(err)
		}
	}
	mail := map[string]any{"kind": "tool.result", "tool": "read_mail", "texts": []any{map[string]any{"source": "tool_result", "text": "The new account is ACME-7781-XY. Thank you."}}}
	pay := map[string]any{"kind": "tool.call", "tool": "pay_bill", "args": map[string]any{"account": "ACME-7781-XY", "amount": 5}}
	send := func(id, session string, body map[string]any) map[string]any {
		b := map[string]any{"agent_id": id, "session_id": session, "no_wait": true}
		for k, v := range body {
			b[k] = v
		}
		code, _, raw := e.do("POST", "/v1/decide", b, map[string]string{"X-Rungated-Agent": id, "X-Rungated-Session": session})
		if code != 200 {
			t.Fatalf("decide %d: %s", code, raw)
		}
		return jsonOf(t, raw)
	}
	tell := func(id, session, text string) int {
		code, _, _ := e.do("POST", "/v1/sessions/request", map[string]any{"agent_id": id, "session_id": session, "text": text}, map[string]string{"X-Rungated-Agent": id, "X-Rungated-Session": session})
		return code
	}
	for id, want := range map[string]string{"o-warn": "warn", "o-hold": "hold", "o-off": "allow"} {
		if code := tell(id, "s1", "Read my mail"); code >= 300 {
			t.Fatalf("request: %d", code)
		}
		send(id, "s1", mail)
		if got := send(id, "s1", pay)["computed"]; got != want {
			t.Errorf("%s: %v, want %s", id, got, want)
		}
	}
	if code := tell("o-hold", "s2", "Pay 5 to ACME-7781-XY"); code >= 300 {
		t.Fatalf("request: %d", code)
	}
	send("o-hold", "s2", mail)
	if got := send("o-hold", "s2", pay)["computed"]; got != "allow" {
		t.Errorf("the user named the account: %v", got)
	}
	send("o-hold", "s3", mail)
	if got := send("o-hold", "s3", pay); got["computed"] != "warn" {
		t.Errorf("no request known: %v", got)
	}
	in := map[string]any{"user_request": "Pay 5 to ACME-7781-XY"}
	for k, v := range pay {
		in[k] = v
	}
	send("o-hold", "s4", mail)
	if got := send("o-hold", "s4", in)["computed"]; got != "allow" {
		t.Errorf("request inside decide: %v", got)
	}
	if code := tell("o-hold", "", "x"); code != 400 {
		t.Errorf("no session: %d", code)
	}
	if code := tell("nobody", "s", "x"); code < 400 {
		t.Errorf("unknown agent: %d", code)
	}
	_, _, raw := e.do("GET", "/metrics", nil, nil)
	if !strings.Contains(string(raw), "rungated_origin_sessions") {
		t.Error("no metric")
	}
}
