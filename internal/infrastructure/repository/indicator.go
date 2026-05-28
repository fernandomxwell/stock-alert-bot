package repository

import (
	"database/sql"
	"fmt"

	"github.com/fernandomaxwell/stock-alert-bot/internal/domain"
	"github.com/fernandomaxwell/stock-alert-bot/internal/infrastructure/database"
	"github.com/fernandomaxwell/stock-alert-bot/internal/ports"
)

type indicatorRepository struct {
	db *sql.DB
}

// NewIndicatorRepository creates a new IndicatorRepository backed by SQLite.
func NewIndicatorRepository() ports.IndicatorRepository {
	return &indicatorRepository{db: database.Connection()}
}

func (r *indicatorRepository) All() ([]domain.IndicatorDoc, error) {
	rows, err := r.db.Query(
		"SELECT key, label, text, sort_order FROM indicator_docs ORDER BY sort_order",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []domain.IndicatorDoc
	for rows.Next() {
		var d domain.IndicatorDoc
		if err := rows.Scan(&d.Key, &d.Label, &d.Text, &d.SortOrder); err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

func (r *indicatorRepository) Get(key string) (domain.IndicatorDoc, error) {
	var d domain.IndicatorDoc
	err := r.db.QueryRow(
		"SELECT key, label, text, sort_order FROM indicator_docs WHERE key = ?", key,
	).Scan(&d.Key, &d.Label, &d.Text, &d.SortOrder)
	if err == sql.ErrNoRows {
		return d, fmt.Errorf("indikator %q tidak ditemukan", key)
	}
	return d, err
}
