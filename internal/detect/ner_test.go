package detect

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/amareshhebbar/rungated/internal/core"
)

type fakeNER struct {
	ents []Entity
	err  error
	left time.Duration
}

func (n *fakeNER) Name() string { return "ner" }

func (n *fakeNER) Extract(ctx context.Context, _ string) ([]Entity, error) {
	if d, ok := ctx.Deadline(); ok {
		n.left = time.Until(d)
	}
	return n.ents, n.err
}

func TestModelLabelsBecomeDataClasses(t *testing.T) {
	want := map[string]string{"password": "secret.password", "medical record": "phi.mrn", "government id": "pii.government_id", "driver license": "pii.driver_license", "person": "pii.person", "credit card number": "pci.card", "username": "pii.username"}
	for label, class := range want {
		e := NewEngine()
		e.NER = &fakeNER{ents: []Entity{{Label: label, Text: "abcd", Start: 0, End: 4, Score: 0.9}}}
		res := e.Run(context.Background(), &core.Action{Kind: core.KindLLMRequest, Texts: []core.TextPart{{Source: core.SourceUser, Text: "abcd is here"}}}, nil)
		if len(res.Findings) != 1 || res.Findings[0].DataClass != class || !res.Findings[0].Redactable {
			t.Fatalf("%s: %+v", label, res.Findings)
		}
		if class == "secret.password" && (res.Findings[0].Category != core.CatSecret || res.Findings[0].Severity < 0.7) {
			t.Fatalf("a password is a secret: %+v", res.Findings[0])
		}
	}
}

func TestLongPersonalDataTexts(t *testing.T) {
	e := NewEngine()
	e.Tier1Timeout, e.Tier1PerKB = 500*time.Millisecond, 100*time.Millisecond
	n := &fakeNER{ents: []Entity{{Label: "person", Text: "Ines", Start: 0, End: 4, Score: 0.9}}, err: &PartialError{Read: 2, Total: 5}}
	e.NER = n
	a := &core.Action{Kind: core.KindToolCall, Texts: []core.TextPart{{Source: core.SourceToolArgs, Text: "Ines " + strings.Repeat("a", 40*1024)}}}
	res := e.Run(context.Background(), a, nil)
	if n.left < 4*time.Second {
		t.Fatalf("a long text needs more time, got %s", n.left)
	}
	if !res.Degraded || len(res.Findings) == 0 {
		t.Fatalf("what was found must stay and the action must count as not fully read: %+v", res)
	}
}
