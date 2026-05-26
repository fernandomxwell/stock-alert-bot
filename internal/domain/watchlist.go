package domain

import "time"

// WatchlistEntry represents a single ticker in a user's watchlist.
type WatchlistEntry struct {
	UserID  int64
	Ticker  string
	AddedAt time.Time
}

// AlertHistory records the last alert sent to a user for a ticker.
type AlertHistory struct {
	UserID int64
	Ticker string
	Score  int
	SentAt time.Time
}

// UserSettings holds per-user alert preferences.
type UserSettings struct {
	UserID        int64
	MinScore      int
	AlertsEnabled bool
}
