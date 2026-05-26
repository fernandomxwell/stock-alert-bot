package main

import (
	"database/sql"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB(path string) {
	var err error
	db, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(1) // SQLite tidak support concurrent writes

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS watchlist (
			user_id  INTEGER,
			ticker   TEXT,
			added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (user_id, ticker)
		);
		CREATE TABLE IF NOT EXISTS alert_history (
			user_id INTEGER,
			ticker  TEXT,
			score   INTEGER,
			sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (user_id, ticker)
		);
		CREATE TABLE IF NOT EXISTS user_settings (
			user_id        INTEGER PRIMARY KEY,
			min_score      INTEGER NOT NULL DEFAULT 4,
			alerts_enabled INTEGER NOT NULL DEFAULT 1
		);
	`)
	if err != nil {
		log.Fatal(err)
	}
}

func addToWatchlist(userID int64, ticker string) error {
	_, err := db.Exec(
		"INSERT OR IGNORE INTO watchlist (user_id, ticker) VALUES (?, ?)",
		userID, ticker,
	)
	return err
}

func removeFromWatchlist(userID int64, ticker string) error {
	_, err := db.Exec(
		"DELETE FROM watchlist WHERE user_id = ? AND ticker = ?",
		userID, ticker,
	)
	return err
}

func getWatchlist(userID int64) ([]string, error) {
	rows, err := db.Query(
		"SELECT ticker FROM watchlist WHERE user_id = ? ORDER BY ticker",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickers []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tickers = append(tickers, t)
	}
	return tickers, nil
}

func getAllWatchlists() (map[int64][]string, error) {
	rows, err := db.Query("SELECT DISTINCT user_id FROM watchlist")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var userIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, id)
	}

	result := make(map[int64][]string)
	for _, uid := range userIDs {
		tickers, err := getWatchlist(uid)
		if err == nil {
			result[uid] = tickers
		}
	}
	return result, nil
}

type UserSettings struct {
	MinScore      int
	AlertsEnabled bool
}

func getUserSettings(userID int64) UserSettings {
	var minScore, enabled int
	err := db.QueryRow(
		"SELECT min_score, alerts_enabled FROM user_settings WHERE user_id = ?",
		userID,
	).Scan(&minScore, &enabled)
	if err != nil {
		return UserSettings{MinScore: 4, AlertsEnabled: true}
	}
	return UserSettings{MinScore: minScore, AlertsEnabled: enabled == 1}
}

func setMinScore(userID int64, score int) error {
	_, err := db.Exec(`
		INSERT INTO user_settings (user_id, min_score, alerts_enabled) VALUES (?, ?, 1)
		ON CONFLICT(user_id) DO UPDATE SET min_score = excluded.min_score`,
		userID, score,
	)
	return err
}

func setAlertsEnabled(userID int64, enabled int) error {
	_, err := db.Exec(`
		INSERT INTO user_settings (user_id, min_score, alerts_enabled) VALUES (?, 4, ?)
		ON CONFLICT(user_id) DO UPDATE SET alerts_enabled = excluded.alerts_enabled`,
		userID, enabled,
	)
	return err
}

func canSendAlert(userID int64, ticker string, cooldownHours int) bool {
	var sentAt time.Time
	err := db.QueryRow(
		"SELECT sent_at FROM alert_history WHERE user_id = ? AND ticker = ?",
		userID, ticker,
	).Scan(&sentAt)
	if err != nil {
		return true
	}
	return time.Since(sentAt) > time.Duration(cooldownHours)*time.Hour
}

func recordAlert(userID int64, ticker string, score int) error {
	_, err := db.Exec(`
		INSERT INTO alert_history (user_id, ticker, score, sent_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(user_id, ticker) DO UPDATE SET score = excluded.score, sent_at = excluded.sent_at`,
		userID, ticker, score,
	)
	return err
}
