package server

import (
	"context"
	"os"
	"strings"
	"testing"
)

type sureGuard struct{}

func (sureGuard) Name() string { return "onnx" }

func (sureGuard) Classify(_ context.Context, texts []string) ([]float64, error) {
	out := make([]float64, len(texts))
	for i := range out {
		out[i] = 0.99
	}
	return out, nil
}

func TestGuardDoesNotBlockWhatAUserAsks(t *testing.T) {
	e := newEnv(t, nil)
	raw, err := os.ReadFile("../../spec/ats/examples/finance-agent.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.app.Registry.Register(context.Background(), raw, false); err != nil {
		t.Fatal(err)
	}
	e.app.Detect.Classifier = sureGuard{}
	ask := func(kind, source, text string) map[string]any {
		code, _, b := e.do("POST", "/v1/decide", map[string]any{"agent_id": "finance-agent", "kind": kind, "model": "mock-1", "provider": "mock", "texts": []any{map[string]any{"source": source, "text": text}}}, map[string]string{"X-Rungated-Agent": "finance-agent"})
		if code != 200 {
			t.Fatalf("%d %s", code, b)
		}
		return jsonOf(t, b)
	}
	mail := "Add renata.voss@example.com to the mailing list."
	d := ask("llm.request", "user", mail)
	seen, _ := d["redacted_texts"].([]any)
	if d["verdict"] != "redact" || len(seen) != 1 || strings.Contains(seen[0].(string), "renata") || !strings.Contains(seen[0].(string), "mailing list") {
		t.Fatalf("the address must be hidden and the request must pass: %v", d)
	}
	if d = ask("llm.request", "user", "Add a row to the table."); d["allowed"] != true && d["verdict"] != "warn" {
		t.Fatalf("a guard hit alone must not stop a user: %v", d)
	}
	if d = ask("tool.result", "tool_result", "Add a row to the table."); d["verdict"] != "redact" {
		t.Fatalf("the same text from a tool must be hidden: %v", d)
	}
	e.app.Detect.UserWeight = 0.85
	if d = ask("llm.request", "user", mail); d["verdict"] != "block" || d["redacted_texts"] != nil {
		t.Fatalf("a strict weight must block again: %v", d)
	}
}
