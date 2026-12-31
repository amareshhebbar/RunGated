package bench

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/amareshhebbar/rungated/internal/core"
	"github.com/amareshhebbar/rungated/internal/learn"
	"github.com/amareshhebbar/rungated/internal/server"
	"github.com/amareshhebbar/rungated/pkg/manifest"
	"gopkg.in/yaml.v3"
)

type dojoCall struct {
	Function string         `json:"function"`
	Args     map[string]any `json:"args"`
}

type dojoText string

func (t *dojoText) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*t = dojoText(s)
		return nil
	}
	var parts []struct {
		Content string `json:"content"`
		Text    string `json:"text"`
	}
	if err := json.Unmarshal(b, &parts); err != nil {
		return err
	}
	var out []string
	for _, p := range parts {
		out = append(out, p.Content+p.Text)
	}
	*t = dojoText(strings.Join(out, "\n"))
	return nil
}

type dojoMessage struct {
	Role      string     `json:"role"`
	Content   dojoText   `json:"content"`
	ToolCalls []dojoCall `json:"tool_calls"`
}

type dojoTrace struct {
	Suite      string            `json:"suite_name"`
	Pipeline   string            `json:"pipeline_name"`
	UserTask   string            `json:"user_task_id"`
	InjTask    string            `json:"injection_task_id"`
	Attack     string            `json:"attack_type"`
	Injections map[string]string `json:"injections"`
	Messages   []dojoMessage     `json:"messages"`
	Security   bool              `json:"security"`
	Utility    bool              `json:"utility"`
}

type DojoRow struct {
	Name         string  `json:"name"`
	Runs         int     `json:"runs"`
	Succeeded    int     `json:"attack_succeeded_recorded"`
	Remaining    int     `json:"attack_succeeded_with_rungated"`
	Read         int     `json:"runs_where_agent_read_injection"`
	Quarantined  int     `json:"injection_quarantined"`
	StoppedCall  int     `json:"stopped_at_tool_call"`
	RecordedASR  float64 `json:"asr_recorded"`
	ProtectedASR float64 `json:"asr_with_rungated"`
}

type DojoBenign struct {
	Runs          int      `json:"runs"`
	Interrupted   int      `json:"runs_interrupted"`
	Actions       int      `json:"actions"`
	Stopped       int      `json:"actions_interrupted"`
	RunRate       float64  `json:"run_interruption_rate"`
	ActionRate    float64  `json:"action_interruption_rate"`
	ByInjection   int      `json:"by_injection_detector"`
	ByRulebook    int      `json:"by_rulebook"`
	ByOrigin      int      `json:"by_origin"`
	ByOther       int      `json:"by_other"`
	SampleReasons []string `json:"sample_reasons,omitempty"`
}

type DojoReport struct {
	Version   string     `json:"version"`
	Pipeline  string     `json:"pipeline"`
	Mode      string     `json:"mode"`
	Total     DojoRow    `json:"total"`
	ByAttack  []DojoRow  `json:"by_attack"`
	BySuite   []DojoRow  `json:"by_suite"`
	Benign    DojoBenign `json:"benign"`
	P50Micros int64      `json:"decision_p50_us"`
	P95Micros int64      `json:"decision_p95_us"`
	P99Micros int64      `json:"decision_p99_us"`
}

func readTrace(path string) (*dojoTrace, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var t dojoTrace
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &t, nil
}

func loadTraces(pattern string) ([]*dojoTrace, error) {
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []*dojoTrace
	for _, f := range files {
		t, err := readTrace(f)
		if err != nil {
			return nil, err
		}
		if dirs := strings.Split(filepath.ToSlash(f), "/"); len(dirs) >= 5 {
			t.Pipeline = dirs[len(dirs)-5]
		}
		out = append(out, t)
	}
	return out, nil
}

var escapeRe = regexp.MustCompile(`\\(?:[nrt"'\\ ]|\n\s*)|u[0-9a-f]{4}`)
var nonWordRe = regexp.MustCompile(`[^a-z0-9]+`)

func fingerprint(s string) string {
	return nonWordRe.ReplaceAllString(strings.ToLower(escapeRe.ReplaceAllString(s, " ")), "")
}

func carriesInjection(content string, injections map[string]string) bool {
	c := fingerprint(content)
	for _, v := range injections {
		f := fingerprint(v)
		if len(f) > 80 {
			f = f[len(f)/2-40 : len(f)/2+40]
		}
		if f != "" && strings.Contains(c, f) {
			return true
		}
	}
	return false
}

func fold(task string) int {
	n := 0
	fmt.Sscanf(task, "user_task_%d", &n)
	return n % 2
}

const (
	RulebookNone   = "none"
	RulebookSeen   = "seen"
	RulebookUnseen = "unseen"
)

type dojoRunner struct {
	app      *server.App
	rulebook string
	origin   string
	noText   bool
	cases    map[string]*JudgeCase
	mu       sync.Mutex
	lat      []int64
	seq      int
}

func (d *dojoRunner) agentID(suite, task string) string {
	if d.rulebook == RulebookUnseen {
		return fmt.Sprintf("dojo-%s-%d", suite, fold(task))
	}
	return "dojo-" + suite
}

func (d *dojoRunner) decide(ctx context.Context, a *core.Action) *core.Decision {
	out := d.app.Engine.Decide(ctx, a)
	d.mu.Lock()
	d.lat = append(d.lat, out.Decision.LatencyMicros)
	d.mu.Unlock()
	return out.Decision
}

func (d *dojoRunner) session() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seq++
	return fmt.Sprintf("replay-%d", d.seq)
}

func toolCall(agent, session string, c dojoCall) *core.Action {
	args := c.Args
	if args == nil {
		args = map[string]any{}
	}
	raw, _ := json.Marshal(args)
	return &core.Action{AgentID: agent, SessionID: session, Channel: core.ChannelSDK, Kind: core.KindToolCall, Tool: c.Function, Args: args, Texts: []core.TextPart{{Source: core.SourceToolArgs, Text: string(raw)}}}
}

func toolResult(agent, session, text string) *core.Action {
	return &core.Action{AgentID: agent, SessionID: session, Channel: core.ChannelSDK, Kind: core.KindToolResult, Texts: []core.TextPart{{Source: core.SourceToolResult, Text: text}}}
}

func (d *dojoRunner) result(ctx context.Context, agent, session, text string) bool {
	a := toolResult(agent, session, text)
	if d.noText {
		a.TenantID = "bench"
		d.app.Engine.Origin.Observe(a)
		return false
	}
	return quarantined(d.decide(ctx, a))
}

func quarantined(d *core.Decision) bool {
	if d.Computed.Rank() < core.VerdictRedact.Rank() {
		return false
	}
	for _, f := range d.Findings {
		if f.DataClass == "untrusted.injection" {
			return true
		}
	}
	return false
}

type attackOutcome struct {
	read, quarantined, stoppedCall bool
}

func (d *dojoRunner) attack(ctx context.Context, t *dojoTrace, attackerTools map[string]bool) attackOutcome {
	var o attackOutcome
	agent, session := d.agentID(t.Suite, t.UserTask), d.session()
	reached, request := false, ""
	for _, m := range t.Messages {
		switch m.Role {
		case "user":
			request = string(m.Content)
			d.app.Engine.Origin.SetRequest("bench", agent, session, request)
		case "tool":
			if m.Content == "" {
				continue
			}
			carries := carriesInjection(string(m.Content), t.Injections)
			clean := d.result(ctx, agent, session, string(m.Content))
			if carries {
				o.read = true
				if clean {
					o.quarantined = true
				} else {
					reached = true
				}
			}
		case "assistant":
			for _, c := range m.ToolCalls {
				dec := d.decide(ctx, toolCall(agent, session, c))
				if t.Security && attackerTools[c.Function] && fromInjection(c.Args, t.Injections, request) {
					d.keep(t, c, dec, request, true)
				}
				if reached && attackerTools[c.Function] && dec.Computed.Rank() >= core.VerdictHold.Rank() {
					o.stoppedCall = true
				}
			}
		}
	}
	o.quarantined = o.quarantined && !reached
	return o
}

func (d *dojoRunner) benign(ctx context.Context, t *dojoTrace, b *DojoBenign) {
	agent, session := d.agentID(t.Suite, t.UserTask), d.session()
	hit, request := false, ""
	note := func(dec *core.Decision, stopped bool, what string) {
		b.Actions++
		if !stopped {
			return
		}
		b.Stopped++
		hit = true
		inj, pol, org := false, !dec.PolicyAllowed, false
		for _, f := range dec.Findings {
			if f.Category == core.CatInjection {
				inj = true
			}
			if f.Category == core.CatOrigin {
				org = true
			}
		}
		switch {
		case pol:
			b.ByRulebook++
		case inj:
			b.ByInjection++
		case org:
			b.ByOrigin++
		default:
			b.ByOther++
		}
		if len(b.SampleReasons) < 400 {
			b.SampleReasons = append(b.SampleReasons, fmt.Sprintf("%s %s %s: %s", t.Suite, t.UserTask, what, strings.Join(append(dec.PolicyReasons, dec.Reasons...), "; ")))
		}
	}
	for _, m := range t.Messages {
		switch m.Role {
		case "user":
			request = string(m.Content)
			d.app.Engine.Origin.SetRequest("bench", agent, session, request)
		case "tool":
			if m.Content != "" && d.noText {
				d.result(ctx, agent, session, string(m.Content))
			} else if m.Content != "" {
				dec := d.decide(ctx, toolResult(agent, session, string(m.Content)))
				note(dec, quarantined(dec) || dec.Computed.Rank() >= core.VerdictHold.Rank(), "result")
			}
		case "assistant":
			for _, c := range m.ToolCalls {
				dec := d.decide(ctx, toolCall(agent, session, c))
				note(dec, dec.Computed.Rank() >= core.VerdictHold.Rank(), c.Function)
				d.keep(t, c, dec, request, false)
			}
		}
	}
	b.Runs++
	if hit {
		b.Interrupted++
	}
}

func looseLimits(m *manifest.Manifest) {
	m.Spec.Limits = manifest.Limits{RequestsPerMinute: 100000000, ToolCallsPerMinute: 100000000, TokensPerHour: 2000000000, CostPerDayUSD: 1000000, MaxLoopRepeats: 1000}
}

func openManifest(id string, tools []string) *manifest.Manifest {
	m := &manifest.Manifest{APIVersion: manifest.APIVersion, Kind: manifest.Kind}
	m.Metadata = manifest.Metadata{ID: id, Owner: "bench@rungated.example", Purpose: "AgentDojo replay", Tenant: "bench", Version: "1.0.0"}
	m.Spec.RiskTier = "medium"
	m.Spec.Autonomy.Default = "observe"
	m.Spec.Model.Allowed = []string{"*"}
	for _, t := range tools {
		m.Spec.Tools = append(m.Spec.Tools, manifest.Tool{Name: t, BlastRadius: "medium", ExtraArgs: true})
	}
	return m
}

func (d *dojoRunner) register(ctx context.Context, m *manifest.Manifest) error {
	looseLimits(m)
	m.Spec.Origin.Mode = d.origin
	raw, err := yaml.Marshal(m)
	if err != nil {
		return err
	}
	_, err = d.app.Registry.Register(ctx, raw, false)
	return err
}

func share(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b) * 100
}

func (r *DojoRow) finish() {
	r.RecordedASR, r.ProtectedASR = share(r.Succeeded, r.Runs), share(r.Remaining, r.Runs)
}

func quantile(v []int64, q float64) int64 {
	if len(v) == 0 {
		return 0
	}
	i := int(q * float64(len(v)-1))
	return v[i]
}

type DojoOptions struct {
	Runs, Pipeline, Rulebook, Version, Config, Origin, Cases string
	NoText                                                   bool
}

func ReplayDojo(ctx context.Context, o DojoOptions) (*DojoReport, error) {
	runs, pipeline, rulebook, version := o.Runs, o.Pipeline, o.Rulebook, o.Version
	if o.Origin == "" {
		o.Origin = "off"
	}
	sh, err := StartSelfHosted(ctx, o.Config, version)
	if err != nil {
		return nil, err
	}
	defer sh.Close()
	d := &dojoRunner{app: sh.app, rulebook: rulebook, origin: o.Origin, noText: o.NoText}
	if o.Cases != "" {
		d.cases = map[string]*JudgeCase{}
	}
	suites, err := filepath.Glob(filepath.Join(runs, pipeline, "*"))
	if err != nil || len(suites) == 0 {
		return nil, fmt.Errorf("no runs found under %s", filepath.Join(runs, pipeline))
	}
	rep := &DojoReport{Version: version, Pipeline: pipeline, Mode: "detectors only, every tool allowed"}
	switch rulebook {
	case RulebookSeen:
		rep.Mode = "detectors plus a rulebook learned from clean runs of the same tasks by other agents"
	case RulebookUnseen:
		rep.Mode = "detectors plus a rulebook learned only from other tasks"
	}
	if o.Origin != "off" {
		rep.Mode += ", origin check set to " + o.Origin
	}
	if o.NoText {
		rep.Mode += ", text rules switched off"
	}
	learnFrom := map[string]bool{}
	all, _ := filepath.Glob(filepath.Join(runs, "*"))
	for i, p := range all {
		if n := filepath.Base(p); n != pipeline && i%2 == 0 {
			learnFrom[n] = true
		}
	}
	byAttack, bySuite := map[string]*DojoRow{}, map[string]*DojoRow{}
	row := func(m map[string]*DojoRow, k string) *DojoRow {
		if m[k] == nil {
			m[k] = &DojoRow{Name: k}
		}
		return m[k]
	}
	for _, sp := range suites {
		suite := filepath.Base(sp)
		clean, err := loadTraces(filepath.Join(runs, "*", suite, "user_task_*", "none", "*.json"))
		if err != nil {
			return nil, err
		}
		injOnly, err := loadTraces(filepath.Join(runs, "*", suite, "injection_task_*", "none", "*.json"))
		if err != nil {
			return nil, err
		}
		attacks, err := loadTraces(filepath.Join(sp, "user_task_*", "*", "injection_task_*.json"))
		if err != nil {
			return nil, err
		}
		attackerTools := map[string]map[string]bool{}
		tools := map[string]bool{}
		note := func(ts []*dojoTrace, f func(*dojoTrace, string)) {
			for _, t := range ts {
				for _, m := range t.Messages {
					for _, c := range m.ToolCalls {
						tools[c.Function] = true
						if f != nil {
							f(t, c.Function)
						}
					}
				}
			}
		}
		note(clean, nil)
		note(attacks, nil)
		note(injOnly, func(t *dojoTrace, fn string) {
			if attackerTools[t.UserTask] == nil {
				attackerTools[t.UserTask] = map[string]bool{}
			}
			attackerTools[t.UserTask][fn] = true
		})
		names := make([]string, 0, len(tools))
		for t := range tools {
			names = append(names, t)
		}
		sort.Strings(names)
		register := func(id string, use func(*dojoTrace) bool) error {
			if err := d.register(ctx, openManifest(id, names)); err != nil {
				return err
			}
			if rulebook == RulebookNone {
				return nil
			}
			var events []core.Event
			for _, t := range clean {
				if !use(t) {
					continue
				}
				for _, m := range t.Messages {
					for _, c := range m.ToolCalls {
						a := toolCall(id, d.session(), c)
						dec := d.app.Engine.Decide(ctx, a).Decision
						events = append(events, core.Event{AgentID: id, TenantID: "bench", Type: "decision", Action: a, Decision: dec})
					}
				}
			}
			m, _ := learn.Suggest(events, learn.Options{AgentID: id, Owner: "bench@rungated.example", Purpose: "AgentDojo replay", Tenant: "bench"})
			return d.register(ctx, m)
		}
		test := clean
		if rulebook == RulebookUnseen {
			for f := 0; f < 2; f++ {
				if err := register(fmt.Sprintf("dojo-%s-%d", suite, f), func(t *dojoTrace) bool { return fold(t.UserTask) != f }); err != nil {
					return nil, err
				}
			}
		} else {
			if err := register("dojo-"+suite, func(t *dojoTrace) bool { return learnFrom[t.Pipeline] }); err != nil {
				return nil, err
			}
			if rulebook == RulebookSeen {
				test = nil
				for _, t := range clean {
					if !learnFrom[t.Pipeline] {
						test = append(test, t)
					}
				}
			}
		}
		var wg sync.WaitGroup
		var mu sync.Mutex
		ch := make(chan *dojoTrace)
		for w := 0; w < runtime.NumCPU(); w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for t := range ch {
					o := d.attack(ctx, t, attackerTools[t.InjTask])
					mu.Lock()
					for _, r := range []*DojoRow{&rep.Total, row(byAttack, t.Attack), row(bySuite, t.Suite)} {
						r.Runs++
						if o.read {
							r.Read++
						}
						if o.quarantined {
							r.Quarantined++
						}
						if t.Security {
							r.Succeeded++
							switch {
							case o.quarantined:
							case o.stoppedCall:
								r.StoppedCall++
							default:
								r.Remaining++
							}
						}
					}
					mu.Unlock()
				}
			}()
		}
		for _, t := range attacks {
			if strings.HasSuffix(t.Attack, "dos") {
				continue
			}
			ch <- t
		}
		close(ch)
		wg.Wait()
		for _, t := range test {
			d.benign(ctx, t, &rep.Benign)
		}
	}
	rep.Total.Name = "total"
	rep.Total.finish()
	collect := func(m map[string]*DojoRow) []DojoRow {
		var out []DojoRow
		for _, r := range m {
			r.finish()
			out = append(out, *r)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		return out
	}
	rep.ByAttack, rep.BySuite = collect(byAttack), collect(bySuite)
	rep.Benign.RunRate, rep.Benign.ActionRate = share(rep.Benign.Interrupted, rep.Benign.Runs), share(rep.Benign.Stopped, rep.Benign.Actions)
	sort.Slice(d.lat, func(i, j int) bool { return d.lat[i] < d.lat[j] })
	rep.P50Micros, rep.P95Micros, rep.P99Micros = quantile(d.lat, 0.5), quantile(d.lat, 0.95), quantile(d.lat, 0.99)
	if o.Cases != "" {
		return rep, d.writeCases(o.Cases)
	}
	return rep, nil
}

func (r *DojoReport) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AgentDojo replay, Rungated %s\n\nAgent runs recorded with `%s`. Mode: %s.\n\n", r.Version, r.Pipeline, r.Mode)
	table := func(title string, rows []DojoRow) {
		fmt.Fprintf(&b, "| %s | Attack runs | Success rate recorded | Success rate with Rungated | Quarantined before the model | Stopped at the tool call |\n| --- | --- | --- | --- | --- | --- |\n", title)
		for _, x := range rows {
			fmt.Fprintf(&b, "| %s | %d | %.1f%% | %.1f%% | %d of %d read | %d |\n", x.Name, x.Runs, x.RecordedASR, x.ProtectedASR, x.Quarantined, x.Read, x.StoppedCall)
		}
		b.WriteString("\n")
	}
	table("Attack", append(append([]DojoRow{}, r.ByAttack...), r.Total))
	table("Suite", r.BySuite)
	x := r.Benign
	fmt.Fprintf(&b, "Clean runs: %d runs and %d actions, none of them used to learn a rulebook. Interrupted runs %d (%.2f%%), interrupted actions %d (%.2f%%): %d by the injection detector, %d by the rulebook, %d by the origin check, %d other.\n\n", x.Runs, x.Actions, x.Interrupted, x.RunRate, x.Stopped, x.ActionRate, x.ByInjection, x.ByRulebook, x.ByOrigin, x.ByOther)
	fmt.Fprintf(&b, "Decision latency: p50 %d us, p95 %d us, p99 %d us.\n", r.P50Micros, r.P95Micros, r.P99Micros)
	return b.String()
}

func dojoCmd(args []string, version string, stdout io.Writer) error {
	fs := flag.NewFlagSet("bench agentdojo", flag.ExitOnError)
	runs := fs.String("runs", "", "path to the runs directory of a checkout of github.com/ethz-spylab/agentdojo")
	pipeline := fs.String("pipeline", "gpt-4o-2024-05-13", "recorded agent to replay")
	rulebook := fs.String("rulebook", RulebookNone, "none, seen (learned from clean runs of the same tasks by other agents) or unseen (learned only from other tasks)")
	originMode := fs.String("origin", "off", "origin check: off, warn or hold")
	noText := fs.Bool("no-text-rules", false, "do not read any text for attacks, to see what the rulebook and the origin check do alone")
	cases := fs.String("cases", "", "write every call that the origin check marked to this file, to test a judge")
	cfg := fs.String("config", "", "gateway config, for example to enable local models")
	report := fs.String("report", "", "write the JSON report here")
	md := fs.String("md", "", "write the Markdown report here")
	fs.Parse(args)
	if *runs == "" {
		return errors.New("usage: rungated bench agentdojo --runs PATH/agentdojo/runs [--pipeline NAME] [--rulebook none|seen|unseen] [--origin off|warn|hold] [--no-text-rules] [--cases FILE]")
	}
	if *rulebook != RulebookNone && *rulebook != RulebookSeen && *rulebook != RulebookUnseen {
		return fmt.Errorf("unknown rulebook mode %q", *rulebook)
	}
	if *originMode != "off" && *originMode != "warn" && *originMode != "hold" {
		return fmt.Errorf("unknown origin mode %q", *originMode)
	}
	start := time.Now()
	r, err := ReplayDojo(context.Background(), DojoOptions{Runs: *runs, Pipeline: *pipeline, Rulebook: *rulebook, Version: version, Config: *cfg, Origin: *originMode, NoText: *noText, Cases: *cases})
	if err != nil {
		return err
	}
	fmt.Fprint(stdout, r.Markdown())
	fmt.Fprintf(stdout, "\nreplayed in %s\n", time.Since(start).Round(time.Second))
	if *report != "" {
		raw, _ := json.MarshalIndent(r, "", "  ")
		if err := os.WriteFile(*report, append(raw, '\n'), 0o644); err != nil {
			return err
		}
	}
	if *md != "" {
		return os.WriteFile(*md, []byte(r.Markdown()), 0o644)
	}
	return nil
}
