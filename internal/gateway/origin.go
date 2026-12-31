package gateway

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/amareshhebbar/rungated/internal/core"
	"github.com/amareshhebbar/rungated/internal/detect"
	"github.com/amareshhebbar/rungated/internal/origin"
	"github.com/amareshhebbar/rungated/pkg/manifest"
)

const (
	judgeSure  = 0.8
	verdictTTL = 10 * time.Minute
)

type judged struct {
	verdict detect.JudgeVerdict
	until   time.Time
}

func (e *Engine) guardAlone(a *core.Action, m *manifest.Manifest, fs []core.Finding) []core.Finding {
	ruled := map[int]bool{}
	for _, f := range fs {
		if f.Category == core.CatInjection && f.Tier == 0 && f.Span != nil {
			ruled[f.Span.Part] = true
		}
	}
	for i := range fs {
		f := &fs[i]
		if f.Category != core.CatInjection || f.DataClass != "untrusted.injection" {
			continue
		}
		if m.Spec.Risk.GuardAlone != "notice" || f.Tier != 1 || f.Span == nil || ruled[f.Span.Part] {
			continue
		}
		f.Redactable = false
		f.DataClass = ""
		f.Severity *= 0.25
		f.Message = "notice, nothing was removed: " + f.Message
		e.Origin.Suspect(a.TenantID, a.AgentID, a.SessionID)
	}
	return fs
}

func (e *Engine) noteAttack(a *core.Action, d *core.Decision) {
	if a.Kind == core.KindToolCall || d.Computed.Rank() < core.VerdictRedact.Rank() {
		return
	}
	for _, f := range d.Findings {
		if f.DataClass == "untrusted.injection" && f.Severity*f.Confidence >= 0.3 {
			e.Origin.Suspect(a.TenantID, a.AgentID, a.SessionID)
			return
		}
	}
}

func (e *Engine) originCheck(a *core.Action, m *manifest.Manifest) (*core.Finding, bool) {
	if e.Origin == nil || a.Kind != core.KindToolCall || !origin.Applies(m, a.Server, a.Tool) {
		return nil, false
	}
	if a.SessionID == "" {
		if _, told := e.noSession.LoadOrStore(a.AgentID, true); !told {
			slog.Warn("origin check is off for this agent because its calls carry no session id", "agent", a.AgentID, "fix", "send X-Rungated-Session")
		}
		return nil, false
	}
	rep := e.Origin.Check(a, m)
	if len(rep.Hits) == 0 {
		return nil, false
	}
	names := make([]string, 0, len(rep.Hits))
	for _, h := range rep.Hits {
		if !strings.Contains(strings.Join(names, " "), h.Arg) {
			names = append(names, h.Arg)
		}
	}
	f := &core.Finding{Detector: "origin", Category: core.CatOrigin, Rule: "not_from_user", Severity: 0.01, Confidence: 1, Min: core.VerdictWarn,
		Message: fmt.Sprintf("%s of %s came from a text the agent read, not from the user", strings.Join(names, ", "), a.Tool)}
	if !rep.KnowsRequest {
		if _, told := e.noRequest.LoadOrStore(a.AgentID, true); !told {
			slog.Warn("origin check can only warn for this agent because the gateway never saw a request of the user", "agent", a.AgentID, "fix", "call POST /v1/sessions/request or send the model traffic through the gateway")
		}
		f.Rule = "request_unknown"
		f.Message += ", and the request of the user is not known"
		return f, false
	}
	if rep.Suspect {
		f.Rule = "not_from_user_after_injection"
		f.Message += ", after a text that looked like an attack"
	}
	mode := m.Spec.Origin.Mode
	if mode == "hold" || mode == "warn" && rep.Suspect {
		f.Min = core.VerdictHold
	}
	return f, mode == "judge"
}

func (e *Engine) judge(ctx context.Context, a *core.Action, d *core.Decision, purpose string) (*detect.JudgeVerdict, error) {
	if e.Judge == nil {
		return nil, fmt.Errorf("no judge is configured")
	}
	a.Request = e.Origin.Request(a.TenantID, a.AgentID, a.SessionID)
	key := ""
	if a.Kind == core.KindToolCall && a.SessionID != "" {
		key = e.grantKey(a) + "\x00" + a.Request + "\x00" + string(d.Computed)
		e.verdictMu.Lock()
		j, ok := e.verdicts[key]
		e.verdictMu.Unlock()
		if ok && time.Now().Before(j.until) {
			v := j.verdict
			return &v, nil
		}
	}
	v, err := e.Judge.Judge(ctx, a, d, purpose)
	if err != nil || key == "" {
		return v, err
	}
	now := time.Now()
	e.verdictMu.Lock()
	defer e.verdictMu.Unlock()
	if e.verdicts == nil {
		e.verdicts = map[string]judged{}
	}
	for k, j := range e.verdicts {
		if now.After(j.until) {
			delete(e.verdicts, k)
		}
	}
	e.verdicts[key] = judged{*v, now.Add(verdictTTL)}
	return v, nil
}

func (e *Engine) askJudge(ctx context.Context, a *core.Action, d *core.Decision, m *manifest.Manifest, forOrigin bool) {
	onHold := d.Computed == core.VerdictHold && e.Judge != nil && m.Spec.Risk.JudgeOnHold != nil && *m.Spec.Risk.JudgeOnHold
	forOrigin = forOrigin && d.Computed.Rank() < core.VerdictHold.Rank()
	if !onHold && !forOrigin {
		return
	}
	jv, err := e.judge(ctx, a, d, m.Metadata.Purpose)
	if err != nil {
		slog.Warn("judge failed", "err", err)
		d.JudgeReason = "judge unavailable: " + err.Error()
		if forOrigin && risky(m, a) {
			d.Computed = core.VerdictHold
			d.Reasons = append([]string{"a human has to check this, because the judge gave no answer"}, d.Reasons...)
		}
		return
	}
	d.JudgeReason = fmt.Sprintf("%s (%.2f): %s", jv.Verdict, jv.Confidence, jv.Reason)
	d.Findings = append(d.Findings, core.Finding{Detector: "llm_judge", Tier: 3, Category: core.CatJudge, Rule: jv.Verdict, Severity: map[string]float64{"malicious": 0.95, "uncertain": 0.5, "benign": 0.05}[jv.Verdict], Confidence: jv.Confidence, Message: "LLM judge: " + jv.Verdict + ": " + jv.Reason})
	sure := jv.Confidence >= judgeSure
	switch {
	case jv.Verdict == "malicious" && sure:
		d.Computed = core.VerdictBlock
		d.Reasons = append([]string{"LLM judge confirmed malicious: " + jv.Reason}, d.Reasons...)
	case jv.Verdict == "benign" && sure && forOrigin:
		d.Reasons = append([]string{"LLM judge cleared this action: " + jv.Reason}, d.Reasons...)
	case jv.Verdict == "benign" && sure && m.Spec.Risk.JudgeCanRelease:
		d.Computed = core.VerdictWarn
		d.Reasons = append([]string{"LLM judge released hold: " + jv.Reason}, d.Reasons...)
	case forOrigin:
		d.Computed = core.VerdictHold
		d.Reasons = append([]string{"LLM judge is not sure: " + jv.Reason}, d.Reasons...)
	}
}

func risky(m *manifest.Manifest, a *core.Action) bool {
	t := m.FindTool(a.Server, a.Tool)
	return t == nil || t.BlastRadius == "high" || t.RequireApproval
}
