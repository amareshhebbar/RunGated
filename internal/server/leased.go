package server

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/amareshhebbar/rungated/internal/detect"
)

type opened struct {
	Files map[string][]byte
	Until time.Time
	Check func(now time.Time) error
}

type lease struct {
	mu    sync.RWMutex
	ended bool
	until time.Time
	check func(now time.Time) error
	now   func() time.Time
	close func()
}

func (l *lease) use() (func(), bool) {
	l.mu.RLock()
	if l.ended {
		l.mu.RUnlock()
		return nil, false
	}
	if l.until.IsZero() || l.now().Before(l.until) {
		return l.mu.RUnlock, true
	}
	l.mu.RUnlock()
	l.end("the licence has ended")
	return nil, false
}

func (l *lease) end(why string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ended {
		return
	}
	l.ended = true
	if l.close != nil {
		l.close()
	}
	slog.Error("Rungated models are turned off, the rules and the rulebook still work", "reason", why)
}

func (l *lease) watch(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := l.now()
			if !l.until.IsZero() && !now.Before(l.until) {
				l.end("the licence has ended")
				return
			}
			if l.check != nil {
				if err := l.check(now); err != nil {
					l.end(err.Error())
					return
				}
			}
			if left := l.until.Sub(now); !l.until.IsZero() && left < 7*24*time.Hour {
				slog.Warn("the Rungated licence ends soon", "ends", l.until.Format("2 January 2006"))
			}
		}
	}
}

type leasedClassifier struct {
	detect.Classifier
	l *lease
}

func (c *leasedClassifier) Classify(ctx context.Context, texts []string) ([]float64, error) {
	done, ok := c.l.use()
	if !ok {
		return make([]float64, len(texts)), nil
	}
	defer done()
	return c.Classifier.Classify(ctx, texts)
}

type leasedNER struct {
	detect.NER
	l *lease
}

func (n *leasedNER) Extract(ctx context.Context, text string) ([]detect.Entity, error) {
	done, ok := n.l.use()
	if !ok {
		return nil, nil
	}
	defer done()
	return n.NER.Extract(ctx, text)
}
