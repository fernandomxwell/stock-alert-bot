package database

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var conn *sql.DB

// Init opens the SQLite database and runs schema migrations.
func Init(path string) {
	var err error
	conn, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatal(err)
	}
	conn.SetMaxOpenConns(1) // SQLite tidak support concurrent writes

	_, err = conn.Exec(`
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

// Connection returns the active database connection.
func Connection() *sql.DB {
	return conn
}
