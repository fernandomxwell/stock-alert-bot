package repository

import (
	"database/sql"
	"time"

	"github.com/fernandomaxwell/stock-alert-bot/internal/domain"
	"github.com/fernandomaxwell/stock-alert-bot/internal/infrastructure/database"
	"github.com/fernandomaxwell/stock-alert-bot/internal/ports"
)

type alertRepository struct {
	db *sql.DB
}

// NewAlertRepository creates a new AlertRepository backed by SQLite.
func NewAlertRepository() ports.AlertRepository {
	return &alertRepository{db: database.Connection()}
}

func (r *alertRepository) GetSettings(userID int64) domain.UserSettings {
	var minScore, enabled int
	err := r.db.QueryRow(
		"SELECT min_score, alerts_enabled FROM user_settings WHERE user_id = ?",
		userID,
	).Scan(&minScore, &enabled)
	if err != nil {
		return domain.UserSettings{UserID: userID, MinScore: domain.DefaultMinScore, AlertsEnabled: true}
	}
	return domain.UserSettings{UserID: userID, MinScore: minScore, AlertsEnabled: enabled == 1}
}

func (r *alertRepository) SetMinScore(userID int64, score int) error {
	_, err := r.db.Exec(`
		INSERT INTO user_settings (user_id, min_score, alerts_enabled) VALUES (?, ?, 1)
		ON CONFLICT(user_id) DO UPDATE SET min_score = excluded.min_score`,
		userID, score,
	)
	return err
}

func (r *alertRepository) SetAlertsEnabled(userID int64, enabled bool) error {
	val := 0
	if enabled {
		val = 1
	}
	_, err := r.db.Exec(`
		INSERT INTO user_settings (user_id, min_score, alerts_enabled) VALUES (?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET alerts_enabled = excluded.alerts_enabled`,
		userID, domain.DefaultMinScore, val,
	)
	return err
}

func (r *alertRepository) CanSend(userID int64, ticker string, cooldownHours int) bool {
	var sentAt time.Time
	err := r.db.QueryRow(
		"SELECT sent_at FROM alert_history WHERE user_id = ? AND ticker = ?",
		userID, ticker,
	).Scan(&sentAt)
	if err != nil {
		return true
	}
	return time.Since(sentAt) > time.Duration(cooldownHours)*time.Hour
}

func (r *alertRepository) Record(userID int64, ticker string, score int) error {
	_, err := r.db.Exec(`
		INSERT INTO alert_history (user_id, ticker, score, sent_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(user_id, ticker) DO UPDATE SET score = excluded.score, sent_at = excluded.sent_at`,
		userID, ticker, score,
	)
	return err
}
