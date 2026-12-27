package detect

import (
	"fmt"
	"time"
)

const maxTier1Budget = 15 * time.Second

type PartialError struct {
	Read  int
	Total int
}

func (e *PartialError) Error() string {
	return fmt.Sprintf("text is too long, the model read %d of %d parts", e.Read, e.Total)
}

func (e *Engine) tier1Budget(texts []string) time.Duration {
	n := 0
	for _, t := range texts {
		n += len(t)
	}
	d := e.Tier1Timeout + time.Duration(n/1024)*e.Tier1PerKB
	if d > maxTier1Budget && e.Tier1Timeout < maxTier1Budget {
		return maxTier1Budget
	}
	return d
}
