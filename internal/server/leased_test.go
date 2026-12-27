package server

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/amareshhebbar/rungated/internal/detect"
)

type always struct{ closed bool }

func (a *always) Name() string { return "always" }
func (a *always) Close()       { a.closed = true }
func (a *always) Classify(_ context.Context, t []string) ([]float64, error) {
	if a.closed {
		return nil, errors.New("used after close")
	}
	p := make([]float64, len(t))
	for i := range p {
		p[i] = 1
	}
	return p, nil
}

func TestTheModelStopsWhenTheLicenceEnds(t *testing.T) {
	now := time.Now()
	var mu sync.Mutex
	at := now
	m := &always{}
	l := &lease{until: now.Add(time.Hour), close: m.Close, now: func() time.Time { mu.Lock(); defer mu.Unlock(); return at }}
	var c detect.Classifier = &leasedClassifier{Classifier: m, l: l}
	if p, err := c.Classify(context.Background(), []string{"x"}); err != nil || p[0] != 1 {
		t.Fatal(p, err)
	}
	mu.Lock()
	at = now.Add(2 * time.Hour)
	mu.Unlock()
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if p, err := c.Classify(context.Background(), []string{"x", "y"}); err != nil || len(p) != 2 || p[0] != 0 {
				t.Error(p, err)
			}
		}()
	}
	wg.Wait()
	if !m.closed {
		t.Fatal("the model is still in memory")
	}
}

func TestTheModelStopsWhenTheClockGoesBack(t *testing.T) {
	m := &always{}
	l := &lease{close: m.Close, now: time.Now, check: func(time.Time) error { return errors.New("clock") }}
	l.watch(context.Background(), time.Millisecond)
	if _, ok := l.use(); ok || !m.closed {
		t.Fatal("still on")
	}
}
