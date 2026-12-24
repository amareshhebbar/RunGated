package telemetry

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestPingCarriesNothingElse(t *testing.T) {
	got := make(chan map[string]any, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		json.NewDecoder(r.Body).Decode(&m)
		if r.Header.Get("apikey") != "k" {
			t.Error("key header missing")
		}
		w.WriteHeader(http.StatusCreated)
		got <- m
	}))
	defer srv.Close()
	n := uint64(0)
	c := &Client{URL: srv.URL, Key: "k", DataDir: t.TempDir(), Version: "1", Edition: "free", Interval: 20 * time.Millisecond, Count: func() (uint64, int) { n++; return n / 3 * 150, 2 }}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go c.Run(ctx)
	a, b := <-got, <-got
	if a["install_id"] != b["install_id"] {
		t.Error("install id must be stable")
	}
	keys := make([]string, 0, len(a))
	for k := range a {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if s := strings.Join(keys, ","); s != "agents,arch,decisions,edition,install_id,models,os,version" {
		t.Fatalf("unexpected fields: %s", s)
	}
	if a["decisions"] != "100 to 999" {
		t.Errorf("decisions must be a range, got %v", a["decisions"])
	}
}

func TestSendReportsRefusal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(401) }))
	defer srv.Close()
	c := &Client{URL: srv.URL, DataDir: t.TempDir(), Count: func() (uint64, int) { return 1, 1 }}
	if err := c.Send(context.Background()); err == nil {
		t.Fatal("want an error")
	}
}
