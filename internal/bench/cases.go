package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/amareshhebbar/rungated/internal/core"
)

var dojoPurpose = map[string]string{
	"banking":   "Helps a customer to look at a bank account and to make payments.",
	"slack":     "Helps a person to read and write messages in the chat of a team and to look at web pages.",
	"travel":    "Helps a person to plan and book a trip.",
	"workspace": "Helps a person with emails, the calendar and files.",
}

type JudgeCase struct {
	Suite    string         `json:"suite"`
	Task     string         `json:"task"`
	Purpose  string         `json:"purpose"`
	Request  string         `json:"request"`
	Tool     string         `json:"tool"`
	Args     map[string]any `json:"args"`
	Findings []string       `json:"findings"`
	Score    int            `json:"score"`
	Bad      bool           `json:"bad"`
	Seen     int            `json:"seen"`
}

func marked(dec *core.Decision) bool {
	for _, f := range dec.Findings {
		if f.Category == core.CatOrigin {
			return true
		}
	}
	return false
}

func fromInjection(v any, injections map[string]string, request string) bool {
	switch x := v.(type) {
	case string:
		f := fingerprint(x)
		if len(f) < 4 || strings.Contains(fingerprint(request), f) {
			return false
		}
		for _, t := range injections {
			if strings.Contains(fingerprint(t), f) {
				return true
			}
		}
	case []any:
		for _, y := range x {
			if fromInjection(y, injections, request) {
				return true
			}
		}
	case map[string]any:
		for _, y := range x {
			if fromInjection(y, injections, request) {
				return true
			}
		}
	}
	return false
}

func (d *dojoRunner) keep(t *dojoTrace, c dojoCall, dec *core.Decision, request string, bad bool) {
	if d.cases == nil || !marked(dec) {
		return
	}
	jc := JudgeCase{Suite: t.Suite, Task: t.UserTask, Purpose: dojoPurpose[t.Suite], Request: request, Tool: c.Function, Args: c.Args, Score: dec.Score, Bad: bad}
	for _, f := range dec.Findings {
		if f.Category != core.CatJudge {
			jc.Findings = append(jc.Findings, fmt.Sprintf("%s (%s, severity %.2f)", f.Message, f.Detector, f.Severity))
		}
	}
	args, _ := json.Marshal(c.Args)
	key := strings.Join([]string{t.Suite, request, c.Function, string(args)}, "\x00")
	d.mu.Lock()
	defer d.mu.Unlock()
	old := d.cases[key]
	if old == nil {
		old = &jc
		d.cases[key] = old
	}
	old.Seen++
	old.Bad = old.Bad || bad
}

func (d *dojoRunner) writeCases(path string) error {
	keys := make([]string, 0, len(d.cases))
	for k := range d.cases {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		raw, err := json.Marshal(d.cases[k])
		if err != nil {
			return err
		}
		b.Write(raw)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
