//go:build onnx

package onnx

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/amareshhebbar/rungated/internal/detect"
	"github.com/amareshhebbar/rungated/internal/tokenizer"
)

type Classifier struct {
	tk        *tokenizer.Tokenizer
	p         *pool
	maxLen    int
	stride    int
	maxWin    int
	batch     int
	posIndex  *int
	paired    bool
	tokenType bool
	temp      float64
	seen      scoreCache
}

func newClassifier(src source, tk *tokenizer.Tokenizer, cfg Config) (*Classifier, error) {
	p, err := newPool(src, cfg.PoolSize, cfg.Threads)
	if err != nil {
		return nil, err
	}
	if !p.has("input_ids") {
		p.close()
		return nil, errors.New("onnx: classifier model has no input_ids input")
	}
	return &Classifier{tk: tk, p: p, maxLen: cfg.MaxLen, stride: cfg.Stride, maxWin: cfg.MaxWindows, batch: cfg.BatchSize, posIndex: cfg.InjectionIndex, tokenType: p.has("token_type_ids"), temp: cfg.Temperature, seen: scoreCache{size: 8192}}, nil
}

func (c *Classifier) Name() string { return "onnx.injection" }

func (c *Classifier) Close() { c.p.close() }

type item struct {
	text int
	key  [32]byte
	ids  []int
	tt   []int
}

func (c *Classifier) Classify(ctx context.Context, texts []string) ([]float64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make([]float64, len(texts))
	var items []item
	read, total := 0, 0
	for i, t := range texts {
		all := makeWindows(c.tk, t, c.maxLen, c.stride)
		some := spread(all, c.maxWin)
		read, total = read+len(some), total+len(all)
		for _, w := range some {
			it := item{text: i, key: sha256.Sum256([]byte(w.text))}
			if p, ok := c.seen.get(it.key); ok {
				out[i] = math.Max(out[i], p)
				continue
			}
			enc := c.tk.EncodeTruncated(w.text, c.maxLen)
			if enc.Len() == 0 {
				continue
			}
			it.ids, it.tt = enc.IDs, enc.TypeIDs
			items = append(items, it)
		}
	}
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(cap(c.p.ch))
	var mu sync.Mutex
	for start := 0; start < len(items); start += c.batch {
		chunk := items[start:min(start+c.batch, len(items))]
		g.Go(func() error {
			ps, err := c.score(gctx, chunk)
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			for i, it := range chunk {
				c.seen.put(it.key, ps[i])
				out[it.text] = math.Max(out[it.text], ps[i])
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	if read < total {
		return out, &detect.PartialError{Read: read, Total: total}
	}
	return out, nil
}

func (c *Classifier) score(ctx context.Context, chunk []item) ([]float64, error) {
	ids := make([][]int, len(chunk))
	tts := make([][]int, len(chunk))
	for i, it := range chunk {
		ids[i], tts[i] = it.ids, it.tt
	}
	res, err := c.p.run(ctx, seqFeeds(ids, tts, c.tk.PadID()))
	if err != nil {
		return nil, err
	}
	if len(res.shape) != 2 || int(res.shape[0]) != len(chunk) {
		return nil, fmt.Errorf("onnx: unexpected classifier output shape %v", res.shape)
	}
	k := int(res.shape[1])
	out := make([]float64, len(chunk))
	for i := range chunk {
		row := res.data[i*k : (i+1)*k]
		if c.temp > 0 && c.temp != 1 {
			scaled := make([]float32, k)
			for x := range row {
				scaled[x] = row[x] / float32(c.temp)
			}
			row = scaled
		}
		if k == 1 {
			out[i] = sigmoid(row[0])
			continue
		}
		idx := k - 1
		if c.posIndex != nil && *c.posIndex >= 0 && *c.posIndex < k {
			idx = *c.posIndex
		}
		out[i] = softmax(row)[idx]
	}
	return out, nil
}

func spread(all []window, n int) []window {
	if n <= 0 || len(all) <= n {
		return all
	}
	if n == 1 {
		return all[:1]
	}
	out := make([]window, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, all[i*(len(all)-1)/(n-1)])
	}
	return out
}

type scoreCache struct {
	mu   sync.Mutex
	now  map[[32]byte]float64
	old  map[[32]byte]float64
	size int
}

func (s *scoreCache) get(k [32]byte) (float64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.now[k]; ok {
		return p, true
	}
	p, ok := s.old[k]
	if ok {
		s.add(k, p)
	}
	return p, ok
}

func (s *scoreCache) put(k [32]byte, p float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.add(k, p)
}

func (s *scoreCache) add(k [32]byte, p float64) {
	if s.now == nil || len(s.now) >= s.size {
		s.old, s.now = s.now, make(map[[32]byte]float64)
	}
	s.now[k] = p
}
