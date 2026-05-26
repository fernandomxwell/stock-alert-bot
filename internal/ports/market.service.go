package ports

import "github.com/fernandomaxwell/stock-alert-bot/internal/domain"

// MarketService defines the interface for fetching and analyzing market data.
type MarketService interface {
	Analyze(ticker string) (*domain.StockAnalysis, error)
}
