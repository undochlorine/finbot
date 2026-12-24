package inactivity

import (
	"context"
	"testing"
	"time"
)

func TestConfigDefaultTTL(t *testing.T) {
	cfg := Config{TTL: "2880h", Interval: "168h"}
	if err := cfg.ValidateWithContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := cfg.Parsed()
	if err != nil {
		t.Fatal(err)
	}
	if got != 2880*time.Hour {
		t.Fatalf("ttl %s, want 2880h", got)
	}
}

func TestConfigDefaultInterval(t *testing.T) {
	cfg := Config{TTL: "2880h", Interval: "168h"}
	if err := cfg.ValidateWithContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := cfg.ParsedInterval()
	if err != nil {
		t.Fatal(err)
	}
	if got != 168*time.Hour {
		t.Fatalf("interval %s, want 168h", got)
	}
}

func TestConfigRejectsNonPositiveTTL(t *testing.T) {
	for _, raw := range []string{"0", "-1h", "month"} {
		cfg := Config{TTL: raw, Interval: "168h"}
		if err := cfg.ValidateWithContext(context.Background()); err == nil {
			t.Fatalf("TTL %q: expected error", raw)
		}
	}
}

func TestConfigRejectsNonPositiveInterval(t *testing.T) {
	for _, raw := range []string{"0", "-1h", "week"} {
		cfg := Config{TTL: "2880h", Interval: raw}
		if err := cfg.ValidateWithContext(context.Background()); err == nil {
			t.Fatalf("Interval %q: expected error", raw)
		}
	}
}
