package repository

import (
	"database/sql"

	"github.com/fernandomaxwell/stock-alert-bot/internal/infrastructure/database"
	"github.com/fernandomaxwell/stock-alert-bot/internal/ports"
)

type watchlistRepository struct {
	db *sql.DB
}

// NewWatchlistRepository creates a new WatchlistRepository backed by SQLite.
func NewWatchlistRepository() ports.WatchlistRepository {
	return &watchlistRepository{db: database.Connection()}
}

func (r *watchlistRepository) Add(userID int64, ticker string) error {
	_, err := r.db.Exec(
		"INSERT OR IGNORE INTO watchlist (user_id, ticker) VALUES (?, ?)",
		userID, ticker,
	)
	return err
}

func (r *watchlistRepository) Remove(userID int64, ticker string) error {
	_, err := r.db.Exec(
		"DELETE FROM watchlist WHERE user_id = ? AND ticker = ?",
		userID, ticker,
	)
	return err
}

func (r *watchlistRepository) GetByUser(userID int64) ([]string, error) {
	rows, err := r.db.Query(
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

func (r *watchlistRepository) GetAllUsers() (map[int64][]string, error) {
	rows, err := r.db.Query("SELECT user_id, ticker FROM watchlist ORDER BY user_id, ticker")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int64][]string)
	for rows.Next() {
		var uid int64
		var ticker string
		if err := rows.Scan(&uid, &ticker); err != nil {
			return nil, err
		}
		result[uid] = append(result[uid], ticker)
	}
	return result, rows.Err()
}
