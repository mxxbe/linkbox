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

type Check struct {
	ID         int64     `json:"id"`
	LinkID     int64     `json:"link_id"`
	OK         bool      `json:"ok"`
	StatusCode *int      `json:"status_code"`
	ResponseMs *int64    `json:"response_ms"`
	Error      *string   `json:"error"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Check) TableName() string {
	return "link_checks"
}
