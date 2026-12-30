package detect

import (
	"regexp"
	"strings"
)

const monthName = `(?:jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sept?(?:ember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\.?`

var fullDate = regexp.MustCompile(`(?i)\b(?:` + monthName + `\s+\d{1,2}(?:st|nd|rd|th)?(?:\s*,\s*|\s+)\d{4}|\d{1,2}(?:st|nd|rd|th)?\s+(?:of\s+)?` + monthName + `\s*,?\s*\d{4}|\d{4}[-/.]\d{1,2}[-/.]\d{1,2}|\d{1,2}[-/.]\d{1,2}[-/.](?:\d{4}|\d{2}))\b`)

func wholeDates(text string, ents []Entity, labels map[string]string) []Entity {
	birth := func(en Entity) bool { return labels[strings.ToLower(en.Label)] == "pii.dob" }
	found := false
	for _, en := range ents {
		found = found || birth(en)
	}
	if !found {
		return ents
	}
	dates := fullDate.FindAllStringIndex(text, -1)
	at := map[int]int{}
	var out []Entity
	for _, en := range ents {
		hit := -1
		if birth(en) {
			for i, d := range dates {
				if en.Start < d[1] && en.End > d[0] {
					hit = i
					break
				}
			}
		}
		if hit < 0 {
			out = append(out, en)
			continue
		}
		d := dates[hit]
		if k, ok := at[hit]; ok {
			out[k].Start, out[k].End = min(out[k].Start, en.Start), max(out[k].End, en.End)
			out[k].Score = max(out[k].Score, en.Score)
			out[k].Text = text[out[k].Start:out[k].End]
			continue
		}
		en.Start, en.End = min(en.Start, d[0]), max(en.End, d[1])
		en.Text = text[en.Start:en.End]
		at[hit] = len(out)
		out = append(out, en)
	}
	return out
}
