package monitoring

import (
	"fmt"
	"slices"
	"time"

	"app/models"
)

type Range struct {
	Key      string
	Duration time.Duration
	Step     time.Duration
}

var Ranges = []Range{
	{"1h", time.Hour, time.Minute},
	{"6h", 6 * time.Hour, 5 * time.Minute},
	{"24h", Window, 15 * time.Minute},
	{"7d", 7 * 24 * time.Hour, time.Hour},
}

// RangeFor falls back to 24 hours for an unknown key.
func RangeFor(key string) Range {
	for _, r := range Ranges {
		if r.Key == key {
			return r
		}
	}

	return Ranges[2]
}

func RangeKeys() []string {
	keys := make([]string, len(Ranges))
	for i, r := range Ranges {
		keys[i] = r.Key
	}

	return keys
}

type Point struct {
	T      time.Time `json:"t"`
	Checks int       `json:"checks"`
	Failed int       `json:"failed"`
	Avg    *int64    `json:"avg"`
	P99    *int64    `json:"p99"`
	Max    *int64    `json:"max"`
}

// Bucketize cuts the range that ends at `end` into equal steps. Empty steps stay in the
// list with no values, so a chart shows a gap instead of joining across it.
func Bucketize(checks []models.Check, r Range, end time.Time) []Point {
	start := end.Add(-r.Duration)
	count := int(r.Duration / r.Step)

	times := make([][]int64, count)
	points := make([]Point, count)
	for i := range points {
		points[i].T = start.Add(time.Duration(i) * r.Step)
	}

	for _, check := range checks {
		i := int(check.CreatedAt.Sub(start) / r.Step)
		if check.CreatedAt.Before(start) || i >= count {
			continue
		}

		points[i].Checks++
		if !check.OK {
			points[i].Failed++
		}
		if check.ResponseMs != nil {
			times[i] = append(times[i], *check.ResponseMs)
		}
	}

	for i, values := range times {
		if len(values) == 0 {
			continue
		}

		avg, p99, highest := average(values), percentile(values, 99), slices.Max(values)
		points[i].Avg, points[i].P99, points[i].Max = &avg, &p99, &highest
	}

	return points
}

// Sparkline is the average per quarter hour over the last 24 hours, for the overview table.
func Sparkline(checks []models.Check, end time.Time) []*int64 {
	points := Bucketize(checks, Range{"24h", Window, 15 * time.Minute}, end)
	values := make([]*int64, len(points))
	for i, point := range points {
		values[i] = point.Avg
	}

	return values
}

type Bin struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

var binEdges = []int64{50, 100, 200, 300, 500, 750, 1000, 2000}

// binLabels are short on purpose: they sit under narrow columns.
// Each bin runs from the previous edge up to its own, so "<100" means 50 up to 99.
var binLabels = []string{"<50", "<100", "<200", "<300", "<500", "<750", "<1k", "<2k", "2k+"}

// Histogram counts response times into fixed bins, to show how they spread.
func Histogram(checks []models.Check) []Bin {
	bins := make([]Bin, len(binLabels))
	for i, label := range binLabels {
		bins[i].Label = label
	}

	for _, check := range checks {
		if check.ResponseMs == nil {
			continue
		}

		i, _ := slices.BinarySearch(binEdges, *check.ResponseMs+1)
		bins[i].Count++
	}

	return bins
}

// Phases is the average time spent in each step of a request, in milliseconds.
type Phases struct {
	DNS      int64 `json:"dns"`
	Connect  int64 `json:"connect"`
	TLS      int64 `json:"tls"`
	Wait     int64 `json:"wait"`
	Download int64 `json:"download"`
	Samples  int   `json:"samples"`
}

func AveragePhases(checks []models.Check) Phases {
	var sum Phases

	for _, c := range checks {
		if c.TTFBMs == nil || c.ResponseMs == nil {
			continue
		}

		dns, connect, handshake := value(c.DNSMs), value(c.ConnectMs), value(c.TLSMs)
		sum.DNS += dns
		sum.Connect += connect
		sum.TLS += handshake
		sum.Wait += max(*c.TTFBMs-dns-connect-handshake, 0)
		sum.Download += max(*c.ResponseMs-*c.TTFBMs, 0)
		sum.Samples++
	}

	if sum.Samples == 0 {
		return sum
	}

	n := int64(sum.Samples)
	sum.DNS, sum.Connect, sum.TLS, sum.Wait, sum.Download = sum.DNS/n, sum.Connect/n, sum.TLS/n, sum.Wait/n, sum.Download/n

	return sum
}

func value(v *int64) int64 {
	if v == nil {
		return 0
	}

	return *v
}

type Incident struct {
	Start   time.Time  `json:"start"`
	End     *time.Time `json:"end"`
	Seconds int64      `json:"seconds"`
	Checks  int        `json:"checks"`
	Reason  string     `json:"reason"`
}

// Incidents groups runs of failed checks. A run ends with the first check that works again;
// a run still open at the end is ongoing. The newest incident comes first.
func Incidents(checks []models.Check, now time.Time) []Incident {
	sorted := slices.Clone(checks)
	slices.SortFunc(sorted, func(a, b models.Check) int { return a.CreatedAt.Compare(b.CreatedAt) })

	var incidents []Incident
	var open *Incident

	for _, check := range sorted {
		switch {
		case !check.OK && open == nil:
			open = &Incident{Start: check.CreatedAt, Checks: 1, Reason: reason(check)}
		case !check.OK:
			open.Checks++
		case open != nil:
			end := check.CreatedAt
			open.End = &end
			open.Seconds = int64(end.Sub(open.Start).Seconds())
			incidents = append(incidents, *open)
			open = nil
		}
	}

	if open != nil {
		open.Seconds = int64(now.Sub(open.Start).Seconds())
		incidents = append(incidents, *open)
	}

	slices.Reverse(incidents)

	return incidents
}

func reason(check models.Check) string {
	if check.StatusCode != nil {
		return fmt.Sprintf("HTTP %d", *check.StatusCode)
	}
	if check.Error != nil {
		return *check.Error
	}

	return "unknown"
}
