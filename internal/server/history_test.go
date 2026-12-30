package server

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/amareshhebbar/rungated/internal/detect"
)

type nameFinder struct{}

func (nameFinder) Name() string { return "onnx.ner" }

func (nameFinder) Extract(_ context.Context, text string) ([]detect.Entity, error) {
	var out []detect.Entity
	for from := 0; ; {
		i := strings.Index(text[from:], "Ines Costa")
		if i < 0 {
			return out, nil
		}
		s := from + i
		out = append(out, detect.Entity{Label: "person", Text: "Ines Costa", Start: s, End: s + 10, Score: 0.9})
		from = s + 10
	}
}

func TestTheModelNeverGetsRestoredDataBack(t *testing.T) {
	e := newEnv(t, nil)
	e.app.Detect.NER = nameFinder{}
	e.up.set(func(_ string, _ map[string]any, w http.ResponseWriter, _ *http.Request) {
		writeJSONResp(w, chatResp("ok"))
	})
	body := map[string]any{"model": "mock-1", "messages": []any{
		map[string]any{"role": "user", "content": "Write to Ines Costa at dana@acme.example"},
		map[string]any{"role": "assistant", "content": "I will write to Ines Costa now.", "tool_calls": []any{map[string]any{"id": "c1", "type": "function", "function": map[string]any{"name": "send_email", "arguments": `{"to":"dana@acme.example","body":"Hello Ines Costa"}`}}}},
		map[string]any{"role": "tool", "tool_call_id": "c1", "content": `{"sent":true}`},
	}}
	code, _, b := e.do("POST", "/llm/openai/v1/chat/completions", body, nil)
	if code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	sent := string(e.up.last().Raw)
	if strings.Contains(sent, "dana@acme.example") || strings.Contains(sent, "Ines Costa") {
		t.Fatalf("the model got private data back from the history: %s", sent)
	}
}
