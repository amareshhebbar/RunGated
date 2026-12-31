package manifest

import (
	"strings"
	"testing"
)

const small = `
apiVersion: rungated.dev/v0
kind: Agent
metadata: {id: a, owner: o@example.com, purpose: p}
spec:
  model: {allowed: ["*"]}
`

func TestOriginSettings(t *testing.T) {
	m, err := Parse([]byte(small))
	if err != nil {
		t.Fatal(err)
	}
	if m.Spec.Origin.Mode != "warn" || m.Spec.Risk.GuardAlone != "quarantine" {
		t.Fatalf("defaults: %q %q", m.Spec.Origin.Mode, m.Spec.Risk.GuardAlone)
	}
	for _, mode := range []string{"off", "warn", "hold", "judge"} {
		if _, err := Parse([]byte(small + "  origin: {mode: " + mode + ", known: ['*@example.com']}\n")); err != nil {
			t.Errorf("%s: %v", mode, err)
		}
	}
	if _, err := Parse([]byte(small + "  origin: {mode: block}\n")); err == nil || !strings.Contains(err.Error(), "origin") {
		t.Errorf("a wrong mode was accepted: %v", err)
	}
	if _, err := Parse([]byte(small + "  risk: {guardAlone: never}\n")); err == nil {
		t.Error("a wrong guardAlone was accepted")
	}
}
