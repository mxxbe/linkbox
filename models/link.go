package models

import "time"

type Link struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Check is one probe of a link. Timings are milliseconds since the probe began, except
// DNSMs, ConnectMs and TLSMs, which are the time spent in each phase. They stay empty
// when the request failed or the phase did not happen (no TLS on http, for example).
type Check struct {
	ID           int64      `json:"id"`
	LinkID       int64      `json:"link_id"`
	OK           bool       `json:"ok"`
	StatusCode   *int       `json:"status_code"`
	ResponseMs   *int64     `json:"response_ms"`
	DNSMs        *int64     `json:"dns_ms"`
	ConnectMs    *int64     `json:"connect_ms"`
	TLSMs        *int64     `json:"tls_ms"`
	TTFBMs       *int64     `json:"ttfb_ms"`
	SizeBytes    *int64     `json:"size_bytes"`
	Redirects    int        `json:"redirects"`
	Protocol     *string    `json:"protocol"`
	Server       *string    `json:"server"`
	TLSExpiresAt *time.Time `json:"tls_expires_at"`
	Error        *string    `json:"error"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (Check) TableName() string {
	return "link_checks"
}
