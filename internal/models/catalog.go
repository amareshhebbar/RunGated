package models

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Tier string

const (
	TierFree    Tier = "free"
	TierTrial30 Tier = "trial30"
	TierTrial14 Tier = "trial14"

	TierEnterprise Tier = "enterprise"
)

func (t Tier) TrialDays() int {
	switch t {
	case TierTrial30, TierEnterprise:
		return 30
	case TierTrial14:
		return 14
	}
	return 0
}

func (t Tier) Label() string {
	switch t {
	case TierTrial30:
		return "30 day trial"
	case TierTrial14:
		return "14 day trial"
	case TierEnterprise:
		return "Enterprise"
	}
	return "free forever"
}

type Kind string

const (
	KindEmbed      Kind = "embed"
	KindClassifier Kind = "classifier"
	KindNER        Kind = "ner"
	KindJudge      Kind = "judge"
)

type Model struct {
	ID          string
	Kind        Kind
	Tier        Tier
	Local       bool
	Hosted      bool
	Base        string
	BaseLicense string
	Params      string
	Languages   string
	Summary     string
	Repo        string
	Released    bool
	Beta        bool
}

func (m Model) Status() string {
	if m.Released {
		return "available"
	}
	if m.Beta {
		return "beta"
	}
	return "planned"
}

var Catalog = []Model{
	{ID: "rungated-guard-mini", Kind: KindClassifier, Tier: TierEnterprise, Local: true, Hosted: true, Base: "microsoft/deberta-v3-xsmall", BaseLicense: "MIT", Params: "70M", Languages: "English", Summary: "smallest prompt injection classifier, made for CPU", Repo: "AmareshHebbar/rungated-guard-mini", Beta: true},
	{ID: "rungated-guard-small", Kind: KindClassifier, Tier: TierEnterprise, Local: true, Hosted: true, Base: "microsoft/deberta-v3-base", BaseLicense: "MIT", Params: "184M", Languages: "English", Summary: "bigger injection classifier, misses less and runs slower", Repo: "AmareshHebbar/rungated-guard-small"},
	{ID: "rungated-guard-large", Kind: KindClassifier, Tier: TierEnterprise, Local: true, Hosted: true, Base: "answerdotai/ModernBERT-large", BaseLicense: "Apache 2.0", Params: "396M", Languages: "English", Summary: "largest injection classifier, needs a strong CPU or a GPU", Repo: "AmareshHebbar/rungated-guard-large"},
	{ID: "rungated-embed-mini", Kind: KindEmbed, Tier: TierEnterprise, Local: true, Hosted: true, Base: "sentence-transformers/all-MiniLM-L6-v2", BaseLicense: "Apache 2.0", Params: "22M", Languages: "English", Summary: "small embedder, finds text close to known attacks", Repo: "AmareshHebbar/rungated-embed-mini"},
	{ID: "rungated-embed-multi", Kind: KindEmbed, Tier: TierEnterprise, Local: true, Hosted: true, Base: "intfloat/multilingual-e5-small", BaseLicense: "MIT", Params: "118M", Languages: "multilingual", Summary: "embedder for attacks in other languages", Repo: "AmareshHebbar/rungated-embed-multi"},
	{ID: "rungated-pii-small", Kind: KindNER, Tier: TierEnterprise, Local: true, Hosted: true, Base: "microsoft/deberta-v3-small", BaseLicense: "MIT", Params: "141M", Languages: "English", Summary: "finds names, addresses, IDs and accounts so they can be hidden", Repo: "AmareshHebbar/rungated-pii-small"},
	{ID: "rungated-pii-multi", Kind: KindNER, Tier: TierEnterprise, Local: true, Hosted: true, Base: "microsoft/mdeberta-v3-base", BaseLicense: "MIT", Params: "280M", Languages: "en, fr, de, nl, es, it", Summary: "personal data finder for six languages", Repo: "AmareshHebbar/rungated-pii-multi"},
	{ID: "rungated-judge", Kind: KindJudge, Tier: TierEnterprise, Local: true, Hosted: true, Base: "Qwen/Qwen2.5-1.5B-Instruct", BaseLicense: "Apache 2.0", Params: "1.5B", Languages: "English", Summary: "small language model that reviews held actions", Repo: "AmareshHebbar/rungated-judge"},
}

func Find(id string) (Model, bool) {
	for _, m := range Catalog {
		if m.ID == id {
			return m, true
		}
	}
	return Model{}, false
}

func IDs() []string {
	out := make([]string, 0, len(Catalog))
	for _, m := range Catalog {
		out = append(out, m.ID)
	}
	sort.Strings(out)
	return out
}

func (m Model) Delivery() string {
	switch {
	case m.Local && m.Hosted:
		return "download or hosted"
	case m.Local:
		return "download"
	}
	return "hosted"
}

func TrialLeft(t Tier, first, now time.Time) (int, bool) {
	days := t.TrialDays()
	if days == 0 {
		return -1, true
	}
	end := first.Add(time.Duration(days) * 24 * time.Hour)
	if !now.Before(end) {
		return 0, false
	}
	left := int(end.Sub(now).Hours()/24) + 1
	if left > days {
		left = days
	}
	return left, true
}

func Table() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-22s %-11s %-10s %-14s %s\n", "MODEL", "KIND", "STATUS", "ACCESS", "WHAT IT DOES")
	for _, m := range Catalog {
		access := m.Tier.Label()
		fmt.Fprintf(&b, "%-22s %-11s %-10s %-14s %s\n", m.ID, m.Kind, m.Status(), access, m.Summary)
	}
	return b.String()
}
