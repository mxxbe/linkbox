package services

import (
	"testing"
	"time"
)

func TestParseProbeTimeout(t *testing.T) {
	valid := map[string]time.Duration{
		"10s":    10 * time.Second,
		"2500ms": 2500 * time.Millisecond,
		"1m":     time.Minute,
		"100ms":  100 * time.Millisecond,
	}
	for text, want := range valid {
		got, err := parseProbeTimeout(text)
		if err != nil || got != want {
			t.Errorf("%q: got %v, %v; want %v", text, got, err, want)
		}
	}

	for _, text := range []string{"soon", "", "10", "50ms", "5m", "-3s"} {
		if _, err := parseProbeTimeout(text); err == nil {
			t.Errorf("%q should be refused", text)
		}
	}
}
