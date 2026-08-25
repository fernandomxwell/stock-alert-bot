package repository

import (
	"database/sql"
	"time"

	"github.com/fernandomaxwell/stock-alert-bot/internal/domain"
	"github.com/fernandomaxwell/stock-alert-bot/internal/infrastructure/database"
	"github.com/fernandomaxwell/stock-alert-bot/internal/ports"
)

type portfolioRepository struct {
	db *sql.DB
}

// NewPortfolioRepository creates a new PortfolioRepository backed by SQLite.
func NewPortfolioRepository() ports.PortfolioRepository {
	return &portfolioRepository{db: database.Connection()}
}

func (r *portfolioRepository) Set(userID int64, ticker string, avgPrice float64, lots int, dcaThreshold float64) error {
	_, err := r.db.Exec(`
		INSERT INTO portfolio (user_id, ticker, avg_price, lots, dca_threshold, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, ticker) DO UPDATE SET
			avg_price     = excluded.avg_price,
			lots          = excluded.lots,
			dca_threshold = excluded.dca_threshold,
			updated_at    = excluded.updated_at
	`, userID, ticker, avgPrice, lots, dcaThreshold, time.Now())
	return err
}

func (r *portfolioRepository) Get(userID int64, ticker string) (*domain.Portfolio, error) {
	row := r.db.QueryRow(
		"SELECT user_id, ticker, avg_price, lots, dca_threshold, updated_at FROM portfolio WHERE user_id = ? AND ticker = ?",
		userID, ticker,
	)
	p := &domain.Portfolio{}
	if err := row.Scan(&p.UserID, &p.Ticker, &p.AvgPrice, &p.Lots, &p.DCAThreshold, &p.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (r *portfolioRepository) List(userID int64) ([]*domain.Portfolio, error) {
	rows, err := r.db.Query(
		"SELECT user_id, ticker, avg_price, lots, dca_threshold, updated_at FROM portfolio WHERE user_id = ? ORDER BY ticker",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*domain.Portfolio
	for rows.Next() {
		p := &domain.Portfolio{}
		if err := rows.Scan(&p.UserID, &p.Ticker, &p.AvgPrice, &p.Lots, &p.DCAThreshold, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (r *portfolioRepository) Delete(userID int64, ticker string) error {
	_, err := r.db.Exec(
		"DELETE FROM portfolio WHERE user_id = ? AND ticker = ?",
		userID, ticker,
	)
	return err
}
