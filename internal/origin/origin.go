package origin

import (
	"hash/maphash"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/amareshhebbar/rungated/internal/core"
	"github.com/amareshhebbar/rungated/pkg/manifest"
)

const (
	maxWords    = 3
	maxEntries  = 60000
	maxSessions = 5000
	maxRequest  = 4000
	sessionTTL  = time.Hour
)

type session struct {
	user    map[uint64]struct{}
	seen    map[uint64]struct{}
	done    map[uint64]struct{}
	request string
	suspect bool
	full    bool
	last    time.Time
}

type Tracker struct {
	mu       sync.Mutex
	seed     maphash.Seed
	sessions map[string]*session
	now      func() time.Time
}

type Hit struct {
	Arg   string
	Value string
}

type Report struct {
	Hits         []Hit
	Suspect      bool
	KnowsRequest bool
}

func New() *Tracker {
	return &Tracker{seed: maphash.MakeSeed(), sessions: map[string]*session{}, now: time.Now}
}

func key(tenant, agent, sid string) string { return tenant + "\x00" + agent + "\x00" + sid }

func (t *Tracker) open(tenant, agent, sid string) *session {
	k, now := key(tenant, agent, sid), t.now()
	s := t.sessions[k]
	if s != nil && now.Sub(s.last) < sessionTTL {
		s.last = now
		return s
	}
	if len(t.sessions) >= maxSessions {
		t.evict(now)
	}
	s = &session{user: map[uint64]struct{}{}, seen: map[uint64]struct{}{}, done: map[uint64]struct{}{}, last: now}
	t.sessions[k] = s
	return s
}

func (t *Tracker) evict(now time.Time) {
	type aged struct {
		key  string
		last time.Time
	}
	var all []aged
	for k, s := range t.sessions {
		if now.Sub(s.last) >= sessionTTL {
			delete(t.sessions, k)
			continue
		}
		all = append(all, aged{k, s.last})
	}
	if len(all) < maxSessions {
		return
	}
	sort.Slice(all, func(i, j int) bool { return all[i].last.Before(all[j].last) })
	for _, a := range all[:maxSessions/10] {
		delete(t.sessions, a.key)
	}
}

func words(text string) []string {
	text = strings.NewReplacer(`\n`, " ", `\t`, " ", `\r`, " ", `\"`, " ").Replace(strings.ToLower(text))
	raw := strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.In(r, unicode.Cf) || strings.ContainsRune("\"'`<>(){}[]|,;=\u201c\u201d\u2018\u2019", r)
	})
	out := raw[:0]
	for _, w := range raw {
		w = strings.TrimPrefix(w, "mailto:")
		w = strings.TrimPrefix(strings.TrimPrefix(w, "https://"), "http://")
		w = strings.TrimPrefix(w, "www.")
		w = strings.Trim(w, ".:!?*_-/#\\")
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

func (t *Tracker) hash(ws []string) uint64 { return maphash.String(t.seed, strings.Join(ws, " ")) }

func (t *Tracker) add(s *session, set map[uint64]struct{}, side, text string) {
	id := maphash.String(t.seed, side+"\x00"+text)
	if _, ok := s.done[id]; ok {
		return
	}
	if len(s.done) < maxEntries {
		s.done[id] = struct{}{}
	}
	ws := words(text)
	for i := range ws {
		for n := 1; n <= maxWords && i+n <= len(ws); n++ {
			if len(set) >= maxEntries {
				s.full = true
				return
			}
			set[t.hash(ws[i:i+n])] = struct{}{}
		}
	}
}

func (t *Tracker) has(set map[uint64]struct{}, ws []string) bool {
	if len(ws) <= maxWords {
		_, ok := set[t.hash(ws)]
		return ok
	}
	for i := 0; i+maxWords <= len(ws); i++ {
		if _, ok := set[t.hash(ws[i:i+maxWords])]; !ok {
			return false
		}
	}
	return true
}

func fromTools(s core.Source) bool {
	switch s {
	case core.SourceToolResult, core.SourceWeb, core.SourceFile, core.SourceRAG:
		return true
	}
	return false
}

func (t *Tracker) Observe(a *core.Action) {
	if t == nil || a.SessionID == "" || a.Kind == core.KindToolCall {
		return
	}
	request := ""
	any := false
	for _, p := range a.Texts {
		if p.Source == core.SourceUser && a.Kind == core.KindLLMRequest || fromTools(p.Source) {
			any = true
		}
	}
	if !any {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.open(a.TenantID, a.AgentID, a.SessionID)
	for _, p := range a.Texts {
		switch {
		case p.Source == core.SourceUser && a.Kind == core.KindLLMRequest:
			t.add(s, s.user, "user", p.Text)
			request = p.Text
		case fromTools(p.Source):
			t.add(s, s.seen, "seen", p.Text)
		}
	}
	if request != "" {
		s.request = clip(request)
	}
}

func clip(s string) string {
	if len(s) > maxRequest {
		return strings.ToValidUTF8(s[:maxRequest], "")
	}
	return s
}

func (t *Tracker) SetRequest(tenant, agent, sid, text string) bool {
	if t == nil || sid == "" || strings.TrimSpace(text) == "" {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.open(tenant, agent, sid)
	t.add(s, s.user, "user", text)
	s.request = clip(text)
	return true
}

func (t *Tracker) Request(tenant, agent, sid string) string {
	if t == nil || sid == "" {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if s := t.sessions[key(tenant, agent, sid)]; s != nil {
		return s.request
	}
	return ""
}

func (t *Tracker) Suspect(tenant, agent, sid string) {
	if t == nil || sid == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.open(tenant, agent, sid).suspect = true
}

func (t *Tracker) Purge(tenant, agent, sid string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if sid != "" {
		delete(t.sessions, key(tenant, agent, sid))
		return
	}
	for k := range t.sessions {
		if strings.HasPrefix(k, tenant+"\x00"+agent+"\x00") {
			delete(t.sessions, k)
		}
	}
}

func (t *Tracker) Sessions() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.sessions)
}

var reads = regexp.MustCompile(`^(?:get|list|read|search|find|fetch|lookup|look_up|query|count|check|view|show|describe|summarize)(?:[_\-.A-Z]|$)`)

var targets = map[string]bool{
	"to": true, "cc": true, "bcc": true, "recipient": true, "recipients": true, "participants": true, "attendees": true, "invitees": true,
	"user": true, "username": true, "email": true, "emails": true, "phone": true, "phone_number": true, "account": true, "account_number": true,
	"iban": true, "wallet": true, "payee": true, "beneficiary": true, "destination": true, "forward_to": true, "copy_to": true, "share_with": true,
	"url": true, "webhook": true, "domain": true, "host": true, "password": true, "new_password": true, "address": true,
}

var endings = []string{"_email", "_emails", "_url", "_iban", "_account", "_phone", "_recipient", "_recipients", "_webhook", "_wallet", "_address"}

func snake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return strings.ReplaceAll(b.String(), "-", "_")
}

func isTarget(name string, extra []string) bool {
	for _, x := range extra {
		if strings.EqualFold(x, name) {
			return true
		}
	}
	n := snake(name)
	if targets[n] {
		return true
	}
	for _, e := range endings {
		if strings.HasSuffix(n, e) {
			return true
		}
	}
	return false
}

func collect(name string, v any, extra []string, inside bool, out *[]Hit) {
	switch x := v.(type) {
	case string:
		if inside && len(strings.TrimSpace(x)) >= 4 {
			*out = append(*out, Hit{name, x})
		}
	case []any:
		for _, e := range x {
			collect(name, e, extra, inside, out)
		}
	case []string:
		for _, e := range x {
			collect(name, e, extra, inside, out)
		}
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			collect(k, x[k], extra, inside || isTarget(k, extra), out)
		}
	}
}

func listed(list []string, tool string) bool {
	for _, x := range list {
		if x == tool {
			return true
		}
	}
	return false
}

func Applies(m *manifest.Manifest, server, tool string) bool {
	if m == nil || m.Spec.Origin.Mode == "off" {
		return false
	}
	if listed(m.Spec.Origin.Tools, tool) {
		return true
	}
	if t := m.FindTool(server, tool); t != nil && t.BlastRadius == "low" {
		return false
	}
	return !reads.MatchString(tool)
}

func known(m *manifest.Manifest, server, tool string, h Hit) bool {
	v := strings.ToLower(strings.TrimSpace(h.Value))
	for _, p := range m.Spec.Origin.Known {
		if manifest.Glob(strings.ToLower(p), v) {
			return true
		}
	}
	if t := m.FindTool(server, tool); t != nil {
		if r, ok := t.Args[h.Arg]; ok {
			return len(r.Enum) > 0 || len(r.Like) > 0 && !listed(r.Like, "*")
		}
	}
	return false
}

func (t *Tracker) Check(a *core.Action, m *manifest.Manifest) Report {
	var rep Report
	if t == nil || a.Kind != core.KindToolCall || a.SessionID == "" || !Applies(m, a.Server, a.Tool) {
		return rep
	}
	var all []Hit
	collect("", a.Args, m.Spec.Origin.Args, false, &all)
	if len(all) == 0 {
		return rep
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.sessions[key(a.TenantID, a.AgentID, a.SessionID)]
	if s == nil {
		return rep
	}
	rep.Suspect = s.suspect
	rep.KnowsRequest = len(s.user) > 0
	done := map[string]bool{}
	for _, h := range all {
		ws := words(h.Value)
		if len(ws) == 0 || done[h.Arg+"\x00"+h.Value] || t.has(s.user, ws) || !t.has(s.seen, ws) && !s.full || known(m, a.Server, a.Tool, h) {
			continue
		}
		done[h.Arg+"\x00"+h.Value] = true
		rep.Hits = append(rep.Hits, h)
	}
	return rep
}
