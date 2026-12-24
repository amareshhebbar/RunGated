package telemetry

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var (
	DefaultURL = ""
	DefaultKey = ""
)

type Ping struct {
	InstallID string `json:"install_id"`
	Version   string `json:"version"`
	Edition   string `json:"edition"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Decisions string `json:"decisions"`
	Agents    string `json:"agents"`
	Models    bool   `json:"models"`
}

type Client struct {
	URL      string
	Key      string
	DataDir  string
	Version  string
	Edition  string
	Models   bool
	Count    func() (decisions uint64, agents int)
	HTTP     *http.Client
	Interval time.Duration
}

func Bucket(n uint64) string {
	for _, b := range []struct {
		max  uint64
		name string
	}{{0, "0"}, {9, "1 to 9"}, {99, "10 to 99"}, {999, "100 to 999"}, {9999, "1000 to 9999"}, {99999, "10000 to 99999"}} {
		if n <= b.max {
			return b.name
		}
	}
	return "100000 or more"
}

func InstallID(dir string) (string, error) {
	path := filepath.Join(dir, "install_id")
	if raw, err := os.ReadFile(path); err == nil {
		if id := strings.TrimSpace(string(raw)); len(id) == 32 {
			return id, nil
		}
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	return id, os.WriteFile(path, []byte(id+"\n"), 0o600)
}

func (c *Client) Ping() (Ping, error) {
	id, err := InstallID(c.DataDir)
	if err != nil {
		return Ping{}, err
	}
	d, a := c.Count()
	return Ping{InstallID: id, Version: c.Version, Edition: c.Edition, OS: runtime.GOOS, Arch: runtime.GOARCH, Decisions: Bucket(d), Agents: Bucket(uint64(a)), Models: c.Models}, nil
}

func (c *Client) Send(ctx context.Context) error {
	p, err := c.Ping()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=minimal")
	if c.Key != "" {
		req.Header.Set("apikey", c.Key)
		req.Header.Set("Authorization", "Bearer "+c.Key)
	}
	h := c.HTTP
	if h == nil {
		h = http.DefaultClient
	}
	resp, err := h.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("telemetry endpoint answered %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) Run(ctx context.Context) {
	every := c.Interval
	if every <= 0 {
		every = 24 * time.Hour
	}
	first := min(every, 10*time.Minute)
	t := time.NewTimer(first)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if d, _ := c.Count(); d == 0 {
				t.Reset(first)
				continue
			}
			if err := c.Send(ctx); err != nil {
				slog.Debug("telemetry ping failed", "err", err)
			}
			t.Reset(every)
		}
	}
}
