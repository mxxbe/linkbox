package monitoring

import (
	"time"

	"app/models"
)

const PublicWindow = 7 * 24 * time.Hour

// PublicLink is what a status page shows about one link. It leaves out the URL,
// error texts and server details on purpose: the page is open to anyone with the token.
type PublicLink struct {
	Name     string   `json:"name"`
	Up       *bool    `json:"up"`
	Uptime24 *float64 `json:"uptime_24h"`
	Uptime7d *float64 `json:"uptime_7d"`
	AvgMs    *int64   `json:"avg_ms"`
	Strip    []Point  `json:"strip"`
}

const (
	Operational = "operational"
	Partial     = "partial"
	Outage      = "outage"
	Unknown     = "unknown"
)

// BuildPublic expects checks of the last seven days for these links.
func BuildPublic(links []models.Link, checks []models.Check, now time.Time) []PublicLink {
	byLink := map[int64][]models.Check{}
	for _, check := range checks {
		byLink[check.LinkID] = append(byLink[check.LinkID], check)
	}

	week := Range{"7d", PublicWindow, time.Hour}
	rows := make([]PublicLink, 0, len(links))

	for _, link := range links {
		all := byLink[link.ID]
		day := within(all, now.Add(-Window))
		dayStats := Summarize(day)
		weekStats := Summarize(all)

		rows = append(rows, PublicLink{
			Name:     link.Name,
			Up:       weekStats.Up,
			Uptime24: dayStats.UptimePct,
			Uptime7d: weekStats.UptimePct,
			AvgMs:    dayStats.AvgMs,
			Strip:    stripOnly(Bucketize(all, week, now)),
		})
	}

	return rows
}

// Overall sums up the page for its banner.
func Overall(rows []PublicLink) string {
	known, down := 0, 0

	for _, row := range rows {
		if row.Up == nil {
			continue
		}

		known++
		if !*row.Up {
			down++
		}
	}

	switch {
	case known == 0:
		return Unknown
	case down == 0:
		return Operational
	case down == known:
		return Outage
	default:
		return Partial
	}
}

func within(checks []models.Check, since time.Time) []models.Check {
	var kept []models.Check

	for _, check := range checks {
		if !check.CreatedAt.Before(since) {
			kept = append(kept, check)
		}
	}

	return kept
}

// stripOnly drops the timing values, which a public page does not need.
func stripOnly(points []Point) []Point {
	for i := range points {
		points[i].Avg, points[i].P99, points[i].Max = nil, nil, nil
	}

	return points
}
