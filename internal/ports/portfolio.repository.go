package ports

import "github.com/fernandomaxwell/stock-alert-bot/internal/domain"

// PortfolioRepository defines persistence operations for user portfolio (avg price + lots).
type PortfolioRepository interface {
	Set(userID int64, ticker string, avgPrice float64, lots int, dcaThreshold float64) error
	Get(userID int64, ticker string) (*domain.Portfolio, error)
	List(userID int64) ([]*domain.Portfolio, error)
	Delete(userID int64, ticker string) error
}
