// Package models defines domain entities used throughout the application.
package models

import "time"

// Rate represents a single exchange rate entry.
type Rate struct {
	ID        int64
	Ask       float64
	Bid       float64
	Timestamp time.Time
	CreatedAt time.Time
}
