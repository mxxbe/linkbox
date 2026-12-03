package monitoring

import (
	"regexp"
	"testing"
	"time"

	"app/models"
)

func TestOverallSumsUpTheLinks(t *testing.T) {
	up, down := true, false
	cases := map[string][]PublicLink{
		Unknown:     {{Up: nil}},
		Operational: {{Up: &up}, {Up: &up}},
		Partial:     {{Up: &up}, {Up: &down}},
		Outage:      {{Up: &down}, {Up: &down}},
	}

	for want, rows := range cases {
		if got := Overall(rows); got != want {
			t.Errorf("want %s, got %s for %+v", want, got, rows)
		}
	}

	if Overall(nil) != Unknown {
		t.Error("an empty page is unknown")
	}
}

func TestBuildPublicLeavesOutPrivateDetails(t *testing.T) {
	links := []models.Link{{ID: 1, Name: "Shop", URL: "https://secret.test"}}
	checks := []models.Check{
		{ID: 1, LinkID: 1, OK: true, ResponseMs: ptr(int64(100)), CreatedAt: noon.Add(-2 * time.Hour)},
		{ID: 2, LinkID: 1, OK: false, Error: ptr("boom"), CreatedAt: noon.Add(-time.Hour)},
		{ID: 3, LinkID: 1, OK: true, ResponseMs: ptr(int64(300)), CreatedAt: noon.Add(-30 * time.Minute)},
		{ID: 4, LinkID: 1, OK: true, ResponseMs: ptr(int64(900)), CreatedAt: noon.Add(-3 * 24 * time.Hour)},
	}

	rows := BuildPublic(links, checks, noon)

	if len(rows) != 1 || rows[0].Name != "Shop" || !*rows[0].Up {
		t.Fatalf("unexpected rows %+v", rows)
	}
	if *rows[0].Uptime24 != 66.7 || *rows[0].Uptime7d != 75 {
		t.Errorf("uptime 24h %v, 7d %v", *rows[0].Uptime24, *rows[0].Uptime7d)
	}
	if *rows[0].AvgMs != 200 {
		t.Errorf("avg over 24h should leave out the older check, got %d", *rows[0].AvgMs)
	}
	if len(rows[0].Strip) != 168 {
		t.Errorf("strip has %d cells", len(rows[0].Strip))
	}
	for _, cell := range rows[0].Strip {
		if cell.Avg != nil || cell.P99 != nil || cell.Max != nil {
			t.Fatal("timings must not reach a public page")
		}
	}
}

func TestDueFollowsNextCheckAt(t *testing.T) {
	past, future := noon.Add(-time.Second), noon.Add(time.Second)
	links := []models.Link{
		{ID: 1},
		{ID: 2, NextCheckAt: &past},
		{ID: 3, NextCheckAt: &future},
		{ID: 4, NextCheckAt: &noon},
	}

	var ids []int64
	for _, link := range Due(links, noon) {
		ids = append(ids, link.ID)
	}

	if len(ids) != 3 || ids[0] != 1 || ids[1] != 2 || ids[2] != 4 {
		t.Errorf("due links %v", ids)
	}
}

func TestNextCheckLeavesRoomForTickJitter(t *testing.T) {
	if got := NextCheck(noon, 300).Sub(noon); got != 280*time.Second {
		t.Errorf("got %v", got)
	}
	if got := NextCheck(noon, 60).Sub(noon); got != 40*time.Second {
		t.Errorf("got %v", got)
	}
}

func TestShareTokensAreRandomVersion4UUIDs(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}

	for range 200 {
		token := NewShareToken()
		if !pattern.MatchString(token) {
			t.Fatalf("not a v4 uuid: %s", token)
		}
		if seen[token] {
			t.Fatalf("duplicate token %s", token)
		}
		seen[token] = true
	}
}
