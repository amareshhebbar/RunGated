package risk

import (
	"testing"

	"github.com/amareshhebbar/rungated/internal/core"
)

func TestRepeatedPIIDoesNotStack(t *testing.T) {
	f := core.Finding{Detector: "pii", Category: core.CatPII, DataClass: "pii.email", Severity: 0.25, Confidence: 0.95}
	one := Evaluate(Input{Findings: []core.Finding{f}})
	many := Evaluate(Input{Findings: []core.Finding{f, f, f, f, f, f, f}})
	if one.Score != many.Score {
		t.Fatalf("seven attendees scored %d, one scored %d", many.Score, one.Score)
	}
	ssn := core.Finding{Detector: "pii", Category: core.CatPII, DataClass: "pii.ssn", Severity: 0.8, Confidence: 0.95}
	if both := Evaluate(Input{Findings: []core.Finding{f, ssn}}); both.Score <= many.Score {
		t.Fatalf("a new class of data must still raise the score: %d", both.Score)
	}
}
