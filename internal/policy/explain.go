package policy

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/amareshhebbar/rungated/pkg/manifest"
)

func dropNulls(args map[string]any, declared map[string]manifest.ArgRule) map[string]any {
	var out map[string]any
	for k, v := range args {
		if _, ok := declared[k]; v != nil || !ok {
			continue
		}
		if out == nil {
			out = make(map[string]any, len(args))
			for k2, v2 := range args {
				out[k2] = v2
			}
		}
		delete(out, k)
	}
	if out == nil {
		return args
	}
	return out
}

func withoutNulls(m *manifest.Manifest, server, tool string, args map[string]any) map[string]any {
	declared := map[string]manifest.ArgRule{}
	first := true
	for _, t := range m.Spec.Tools {
		if t.Name != tool || (t.Server != "" && t.Server != server) {
			continue
		}
		if first {
			for k, r := range t.Args {
				declared[k] = r
			}
			first = false
			continue
		}
		for k := range declared {
			if _, ok := t.Args[k]; !ok {
				delete(declared, k)
			}
		}
	}
	return dropNulls(args, declared)
}

func num(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func globMatch(pattern, s string) bool {
	parts := strings.Split(pattern, "*")
	for i := range parts {
		parts[i] = regexp.QuoteMeta(parts[i])
	}
	ok, err := regexp.MatchString("^(?s:"+strings.Join(parts, ".*")+")$", s)
	return err == nil && ok
}

func explainArg(name string, r manifest.ArgRule, v any, present bool) string {
	if !present {
		if r.Required {
			return "argument " + name + " is required"
		}
		return ""
	}
	typ := ArgType(v)
	switch r.Type {
	case "", "any":
	case "number":
		if typ != "integer" && typ != "number" {
			return fmt.Sprintf("argument %s must be a number, got %s", name, typ)
		}
	default:
		if typ != r.Type {
			return fmt.Sprintf("argument %s must be of type %s, got %s", name, r.Type, typ)
		}
	}
	s, isStr := v.(string)
	if len(r.Enum) > 0 {
		found := false
		for _, e := range r.Enum {
			found = found || (isStr && e == s)
		}
		if !found {
			return "argument " + name + " is not one of the allowed values"
		}
	}
	if len(r.Like) > 0 {
		found := false
		for _, l := range r.Like {
			found = found || (isStr && globMatch(l, s))
		}
		if !found {
			return "argument " + name + " does not match an allowed pattern: " + strings.Join(r.Like, ", ")
		}
	}
	for _, d := range r.Deny {
		if isStr && globMatch(d, s) {
			return "argument " + name + " matches a denied pattern: " + d
		}
	}
	if f, ok := numeric(v); r.Min != nil || r.Max != nil {
		if !ok {
			return "argument " + name + " must be a number"
		}
		if r.Min != nil && milli(f) < milli(*r.Min) {
			return fmt.Sprintf("argument %s is below the minimum of %s", name, num(*r.Min))
		}
		if r.Max != nil && milli(f) > milli(*r.Max) {
			return fmt.Sprintf("argument %s is above the maximum of %s", name, num(*r.Max))
		}
	}
	if r.MaxLength > 0 && argLen(v) > r.MaxLength {
		return fmt.Sprintf("argument %s is longer than %d", name, r.MaxLength)
	}
	if r.Pattern != "" {
		if ok, err := regexp.MatchString(r.Pattern, s); !isStr || err != nil || !ok {
			return "argument " + name + " does not match " + r.Pattern
		}
	}
	return ""
}

func ExplainTool(m *manifest.Manifest, server, tool, method string, args map[string]any) []string {
	var named, found []manifest.Tool
	for _, t := range m.Spec.Tools {
		if t.Name != tool {
			continue
		}
		named = append(named, t)
		if t.Server == "" || t.Server == server {
			found = append(found, t)
		}
	}
	if len(named) == 0 {
		return []string{"tool " + tool + " is not in the agent's rulebook"}
	}
	if len(found) == 0 {
		return []string{fmt.Sprintf("tool %s is only allowed on server %s", tool, named[0].Server)}
	}
	t := found[0]
	args = withoutNulls(m, server, tool, args)
	var out []string
	if len(t.Methods) > 0 && method != "" {
		ok := false
		for _, x := range t.Methods {
			ok = ok || x == method
		}
		if !ok {
			out = append(out, "method "+method+" is not allowed")
		}
	}
	names := make([]string, 0, len(args)+len(t.Args))
	for n := range t.Args {
		names = append(names, n)
	}
	if !t.ExtraArgs {
		for n := range args {
			if _, ok := t.Args[n]; !ok {
				out = append(out, "argument "+n+" is not in the rulebook")
			}
		}
	}
	sort.Strings(out)
	sort.Strings(names)
	for _, n := range names {
		v, present := args[n]
		if msg := explainArg(n, t.Args[n], v, present); msg != "" {
			out = append(out, msg)
		}
	}
	return out
}
