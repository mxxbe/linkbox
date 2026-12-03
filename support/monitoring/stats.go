package monitoring

import (
	"math"
	"slices"
	"time"

	"app/models"
)

const Window = 24 * time.Hour

type Stats struct {
	Checks    int        `json:"checks"`
	Up        *bool      `json:"up"`
	LastMs    *int64     `json:"last_ms"`
	AvgBytes  *int64     `json:"avg_bytes"`
	AvgMs     *int64     `json:"avg_ms"`
	P99Ms     *int64     `json:"p99_ms"`
	UptimePct *float64   `json:"uptime_pct"`
	LastCheck *time.Time `json:"last_check"`
}

// Summarize reduces the checks of one link, in any order, to the numbers the UI shows.
func Summarize(checks []models.Check) Stats {
	stats := Stats{Checks: len(checks)}
	if len(checks) == 0 {
		return stats
	}

	latest := checks[0]
	okCount := 0
	var times, sizes []int64

	for _, check := range checks {
		if check.CreatedAt.After(latest.CreatedAt) || (check.CreatedAt.Equal(latest.CreatedAt) && check.ID > latest.ID) {
			latest = check
		}
		if check.OK {
			okCount++
		}
		if check.ResponseMs != nil {
			times = append(times, *check.ResponseMs)
		}
		if check.SizeBytes != nil {
			sizes = append(sizes, *check.SizeBytes)
		}
	}

	up := latest.OK
	pct := math.Round(float64(okCount)/float64(len(checks))*1000) / 10
	stats.Up = &up
	stats.UptimePct = &pct
	stats.LastMs = latest.ResponseMs
	stats.LastCheck = &latest.CreatedAt

	if len(sizes) > 0 {
		avg := average(sizes)
		stats.AvgBytes = &avg
	}

	if len(times) > 0 {
		avg := average(times)
		p99 := percentile(times, 99)
		stats.AvgMs = &avg
		stats.P99Ms = &p99
	}

	return stats
}

func average(values []int64) int64 {
	var sum int64
	for _, v := range values {
		sum += v
	}

	return int64(math.Round(float64(sum) / float64(len(values))))
}

// percentile uses the nearest-rank method on a sorted copy.
func percentile(values []int64, p float64) int64 {
	sorted := slices.Clone(values)
	slices.Sort(sorted)

	rank := int(math.Ceil(p / 100 * float64(len(sorted))))

	return sorted[max(rank, 1)-1]
}
