package monitoring

import (
	"testing"
	"time"

	"app/models"
)

func ptr[T any](v T) *T { return &v }

func TestSummarizeWithoutChecks(t *testing.T) {
	stats := Summarize(nil)

	if stats.Checks != 0 || stats.Up != nil || stats.AvgMs != nil || stats.P99Ms != nil {
		t.Fatalf("expected empty stats, got %+v", stats)
	}
}

func TestSummarizeComputesAverageAndP99(t *testing.T) {
	start := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	var checks []models.Check

	for i := 1; i <= 100; i++ {
		checks = append(checks, models.Check{
			ID:         int64(i),
			OK:         true,
			ResponseMs: ptr(int64(i)),
			CreatedAt:  start.Add(time.Duration(i) * time.Minute),
		})
	}

	stats := Summarize(checks)

	if *stats.AvgMs != 51 { // 50.5 rounds up
		t.Errorf("avg = %d", *stats.AvgMs)
	}
	if *stats.P99Ms != 99 {
		t.Errorf("p99 = %d", *stats.P99Ms)
	}
	if *stats.LastMs != 100 {
		t.Errorf("last = %d", *stats.LastMs)
	}
	if *stats.UptimePct != 100 {
		t.Errorf("uptime = %v", *stats.UptimePct)
	}
}

func TestSummarizeIgnoresFailedConnectionsForTimesButNotForUptime(t *testing.T) {
	start := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	checks := []models.Check{
		{ID: 2, OK: false, CreatedAt: start.Add(time.Minute)},
		{ID: 1, OK: true, ResponseMs: ptr(int64(120)), CreatedAt: start},
	}

	stats := Summarize(checks)

	if *stats.Up || stats.LastMs != nil {
		t.Errorf("latest check failed, got up=%v last=%v", *stats.Up, stats.LastMs)
	}
	if *stats.AvgMs != 120 || *stats.P99Ms != 120 {
		t.Errorf("times should only use answered checks: %+v", stats)
	}
	if *stats.UptimePct != 50 {
		t.Errorf("uptime = %v", *stats.UptimePct)
	}
}

func TestValidateTarget(t *testing.T) {
	good := []string{"https://example.com", "http://example.com:8080/x?y=1", "https://8.8.8.8"}
	bad := []string{"", "example.com", "ftp://example.com", "http://localhost", "http://foo.localhost", "http://127.0.0.1", "http://[::1]", "http://10.1.2.3", "http://192.168.0.1", "http://172.16.0.1", "http://169.254.169.254", "http://0.0.0.0", "http://db.internal"}

	for _, address := range good {
		if err := ValidateTarget(address); err != nil {
			t.Errorf("%q should be allowed: %v", address, err)
		}
	}
	for _, address := range bad {
		if err := ValidateTarget(address); err == nil {
			t.Errorf("%q should be rejected", address)
		}
	}
}
