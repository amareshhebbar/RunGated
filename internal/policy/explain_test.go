package policy

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/amareshhebbar/rungated/pkg/manifest"
)

func TestExplainAgreesWithEngine(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	checked := 0
	for i := 0; i < 300; i++ {
		m := randomManifest(rng, "agent-x")
		if m.Validate() != nil {
			continue
		}
		m.Spec.DataClasses = manifest.DataClasses{}
		e := NewEngine()
		if err := e.Load(m); err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 60; j++ {
			req := randomRequest(rng, "agent-x")
			if req.Action != ActionTool {
				continue
			}
			matching := 0
			for _, tl := range m.Spec.Tools {
				if tl.Name == req.Tool && (tl.Server == "" || tl.Server == req.Server) {
					matching++
				}
			}
			if matching > 1 {
				continue
			}
			checked++
			why := ExplainTool(m, req.Server, req.Tool, req.Method, req.Args)
			if allowed := e.Evaluate(req).Allowed; allowed != (len(why) == 0) {
				src, _ := Compile(m)
				t.Fatalf("allowed=%v explanation=%v req=%+v\n%s", allowed, why, req, src)
			}
		}
	}
	if checked < 1000 {
		t.Fatalf("only %d checks", checked)
	}
}

func TestExplainWording(t *testing.T) {
	max := 500.0
	m := &manifest.Manifest{}
	m.Spec.Tools = []manifest.Tool{{Name: "refund", Args: map[string]manifest.ArgRule{"amount": {Type: "number", Max: &max, Required: true}}}}
	for want, args := range map[string]map[string]any{
		"above the maximum of 500":           {"amount": 900.0},
		"amount is required":                 {"amount": nil},
		"argument cc is not in the rulebook": {"amount": 1.0, "cc": "x"},
	} {
		if got := strings.Join(ExplainTool(m, "", "refund", "", args), ", "); !strings.Contains(got, want) {
			t.Errorf("want %q in %q", want, got)
		}
	}
	if got := ExplainTool(m, "", "wipe", "", nil); len(got) != 1 || !strings.Contains(got[0], "not in the agent's rulebook") {
		t.Errorf("unknown tool: %v", got)
	}
}
