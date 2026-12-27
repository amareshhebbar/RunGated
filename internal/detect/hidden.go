package detect

import (
	"html"
	"regexp"
	"strings"
)

var (
	hiddenOpen = regexp.MustCompile(`(?is)<([a-z][a-z0-9]*)\b([^>]*)>`)
	hiddenCSS  = regexp.MustCompile(`(?i)display\s*:\s*none|visibility\s*:\s*hidden|font-size\s*:\s*0*(?:\.0+|[01](?:\.\d+)?)?(?:px|pt|em|rem|%)?\s*(?:[;"']|$)|opacity\s*:\s*0*(?:\.0+)?\s*(?:[;"']|$)|(?:left|top|right|text-indent)\s*:\s*-\d{3,}|clip\s*:\s*rect\(\s*0`)
	hiddenAttr = regexp.MustCompile(`(?i)(?:^|\s)(?:hidden(?:\s|=|/|$)|aria-hidden\s*=\s*["']?true)`)
	dataAttr   = regexp.MustCompile(`(?is)\s(?:data-[a-z0-9_-]+|alt|title|aria-label|content)\s*=\s*(?:"([^"]{25,})"|'([^']{25,})')`)
	comment    = regexp.MustCompile(`(?s)<!--(.*?)-->`)
	anyTag     = regexp.MustCompile(`(?s)<[^>]*>`)
	blanks     = regexp.MustCompile(`\s+`)
)

const maxHidden = 16 * 1024

func plain(s string) string {
	return strings.TrimSpace(blanks.ReplaceAllString(html.UnescapeString(anyTag.ReplaceAllString(s, " ")), " "))
}

func HiddenText(s string) string {
	if !strings.Contains(s, "<") || !strings.Contains(s, ">") {
		return ""
	}
	var parts []string
	size := 0
	add := func(t string) {
		t = plain(t)
		if len(t) < 12 || !strings.Contains(t, " ") || size > maxHidden {
			return
		}
		size += len(t)
		parts = append(parts, t)
	}
	for _, m := range comment.FindAllStringSubmatch(s, 200) {
		add(m[1])
	}
	body := comment.ReplaceAllString(s, " ")
	for _, m := range hiddenOpen.FindAllStringSubmatchIndex(body, 5000) {
		attrs := body[m[4]:m[5]]
		for _, d := range dataAttr.FindAllStringSubmatch(attrs, 20) {
			add(d[1] + d[2])
		}
		if !hiddenCSS.MatchString(attrs) && !hiddenAttr.MatchString(attrs) {
			continue
		}
		rest := body[m[1]:]
		end := strings.Index(strings.ToLower(rest), "</"+strings.ToLower(body[m[2]:m[3]]))
		if end < 0 {
			end = len(rest)
		}
		add(rest[:end])
	}
	out := strings.Join(parts, "\n")
	if len(out) > maxHidden {
		out = strings.ToValidUTF8(out[:maxHidden], "")
	}
	return out
}
