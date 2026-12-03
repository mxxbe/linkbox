package monitoring

import (
	"crypto/rand"
	"fmt"
	"time"

	"app/models"
)

// Intervals are the allowed gaps between two probes of a link, in seconds.
// The scheduler ticks once a minute, so one minute is the shortest.
var Intervals = []int{60, 300, 900, 1800, 3600}

const DefaultInterval = 60

// tolerance lets a probe that was due "a bit early" run on this tick, so a
// 5 minute link runs on every fifth tick rather than every sixth.
const tolerance = 20 * time.Second

func NextCheck(now time.Time, intervalSeconds int) time.Time {
	return now.Add(time.Duration(intervalSeconds)*time.Second - tolerance)
}

func Due(links []models.Link, now time.Time) []models.Link {
	var due []models.Link

	for _, link := range links {
		if link.NextCheckAt == nil || !link.NextCheckAt.After(now) {
			due = append(due, link)
		}
	}

	return due
}

// NewShareToken is a random version 4 UUID. It is the only secret of a public status page.
func NewShareToken() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}

	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
