package server

import (
	"testing"

	"github.com/amareshhebbar/rungated/internal/config"
)

func TestTelemetryIsOffUnlessAsked(t *testing.T) {
	t.Setenv("RUNGATED_TELEMETRY", "")
	if c := newEnv(t, func(c *config.Config) { c.Telemetry.URL = "http://127.0.0.1:1" }).app.telemetry(); c != nil {
		t.Fatal("telemetry must be off by default")
	}
	if c := newEnv(t, func(c *config.Config) { c.Telemetry.URL, c.Telemetry.Enabled = "http://127.0.0.1:1", true }).app.telemetry(); c == nil {
		t.Fatal("telemetry should start when enabled")
	}
	cfg := config.Default()
	t.Setenv("RUNGATED_TELEMETRY", "on")
	cfg.ApplyEnv()
	if !cfg.Telemetry.Enabled {
		t.Fatal("RUNGATED_TELEMETRY=on must enable it")
	}
}
