package ports

import "github.com/fernandomaxwell/stock-alert-bot/internal/domain"

// IndicatorRepository defines read/write access to indicator documentation.
type IndicatorRepository interface {
	All() ([]domain.IndicatorDoc, error)
	Get(key string) (domain.IndicatorDoc, error)
}
