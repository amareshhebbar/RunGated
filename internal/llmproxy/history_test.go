package llmproxy

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/amareshhebbar/rungated/internal/core"
)

func TestToolCallsInTheHistoryAreScanned(t *testing.T) {
	for api, body := range map[API]string{
		APIChat:      `{"messages":[{"role":"user","content":"hi"},{"role":"assistant","content":null,"tool_calls":[{"id":"a","type":"function","function":{"name":"send_email","arguments":"{\"to\":\"ines@shop.example\"}"}}]},{"role":"assistant","function_call":{"name":"x","arguments":"{\"to\":\"ines@shop.example\"}"}}]}`,
		APIResponses: `{"input":[{"type":"function_call","name":"send_email","arguments":"{\"to\":\"ines@shop.example\"}"},{"type":"custom_tool_call","input":"mail ines@shop.example"}]}`,
		APIMessages:  `{"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"a","name":"send_email","input":{"to":"ines@shop.example","x.y":["mail ines@shop.example",3]}}]}]}`,
	} {
		m, err := decode([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, part := range ExtractRequest(api, m) {
			if part.Source != core.SourceToolArgs {
				continue
			}
			n++
			if !setPath(m, part.Path, strings.ReplaceAll(part.Text, "ines@shop.example", "HIDDEN")) {
				t.Fatalf("%s: cannot write back to %q", api, part.Path)
			}
		}
		raw, _ := json.Marshal(m)
		if n != 2 || strings.Contains(string(raw), "ines@") || strings.Count(string(raw), "HIDDEN") != 2 {
			t.Fatalf("%s: %d parts, %s", api, n, raw)
		}
	}
}
