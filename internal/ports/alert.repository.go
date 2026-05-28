package ports

import "github.com/fernandomaxwell/stock-alert-bot/internal/domain"

// AlertRepository defines persistence operations for alert history and user settings.
type AlertRepository interface {
	GetSettings(userID int64) domain.UserSettings
	SetMinScore(userID int64, score int) error
	SetAlertsEnabled(userID int64, enabled bool) error
	CanSend(userID int64, ticker string, cooldownHours int) bool
	Record(userID int64, ticker string, score int) error
}
