package detect

import (
	"strings"
	"testing"
)

func TestBirthDatesAreHiddenWhole(t *testing.T) {
	labels := NewEngine().NERLabels
	ent := func(text, part, label string) Entity {
		i := strings.Index(text, part)
		return Entity{Label: label, Text: part, Start: i, End: i + len(part), Score: 0.9}
	}
	for text, want := range map[string]string{
		"born on March 3, 1984 and asks": "March 3, 1984",
		"born on 3rd of March 1984 here": "3rd of March 1984",
		"born 1984-03-03 in Porto":       "1984-03-03",
		"born 03/03/1984 in Porto":       "03/03/1984",
	} {
		got := wholeDates(text, []Entity{ent(text, "3", "date of birth"), ent(text, "1984", "date of birth")}, labels)
		if len(got) != 1 || got[0].Text != want || text[got[0].Start:got[0].End] != want {
			t.Fatalf("%q: %+v", text, got)
		}
	}
	text := "Ines met us on March 3, 1984 in room 12"
	same := []Entity{ent(text, "Ines", "person"), ent(text, "12", "username")}
	if got := wholeDates(text, same, labels); len(got) != 2 || got[0] != same[0] || got[1] != same[1] {
		t.Fatalf("only birth dates may grow: %+v", got)
	}
	if got := wholeDates("born in 1984", []Entity{ent("born in 1984", "1984", "date of birth")}, labels); len(got) != 1 || got[0].Text != "1984" {
		t.Fatalf("a lone year stays: %+v", got)
	}
}
