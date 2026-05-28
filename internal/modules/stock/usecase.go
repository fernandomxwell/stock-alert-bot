package stock

import (
	"log"
	"strings"
	"time"

	"github.com/fernandomaxwell/stock-alert-bot/internal/config"
	"github.com/fernandomaxwell/stock-alert-bot/internal/domain"
	"github.com/fernandomaxwell/stock-alert-bot/internal/ports"
)

// rateLimitDelay prevents hammering external market data APIs.
const rateLimitDelay = 600 * time.Millisecond

// Usecase handles all stock-related business logic.
type Usecase struct {
	watchlistRepo ports.WatchlistRepository
	alertRepo     ports.AlertRepository
	marketSvc     ports.MarketService
	cfg           *config.Config
}

// NewUsecase creates a new stock Usecase.
func NewUsecase(
	watchlistRepo ports.WatchlistRepository,
	alertRepo ports.AlertRepository,
	marketSvc ports.MarketService,
	cfg *config.Config,
) *Usecase {
	return &Usecase{
		watchlistRepo: watchlistRepo,
		alertRepo:     alertRepo,
		marketSvc:     marketSvc,
		cfg:           cfg,
	}
}

// NormalizeTicker converts "BBCA" → "BBCA.JK", keeps "AAPL.US" as-is.
func NormalizeTicker(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !strings.Contains(s, ".") {
		s += domain.TickerSuffixIDX
	}
	return s
}

// analyzeAll fetches analysis for each ticker, calling fn for every successful result.
// A rate-limit delay is applied between each request regardless of success.
func (u *Usecase) analyzeAll(tickers []string, fn func(*domain.StockAnalysis)) {
	for _, ticker := range tickers {
		a, err := u.marketSvc.Analyze(ticker)
		if err != nil {
			log.Printf("analyze %s: %v", ticker, err)
		} else {
			fn(a)
		}
		time.Sleep(rateLimitDelay)
	}
}

// Analyze fetches and returns a full technical analysis for the given ticker.
func (u *Usecase) Analyze(ticker string) (*domain.StockAnalysis, error) {
	return u.marketSvc.Analyze(ticker)
}

// AddWatch validates a ticker by calling Analyze, then adds it to the user's watchlist.
func (u *Usecase) AddWatch(userID int64, ticker string) error {
	if _, err := u.marketSvc.Analyze(ticker); err != nil {
		return err
	}
	return u.watchlistRepo.Add(userID, ticker)
}

// RemoveWatch removes a ticker from the user's watchlist.
func (u *Usecase) RemoveWatch(userID int64, ticker string) error {
	return u.watchlistRepo.Remove(userID, ticker)
}

// GetWatchlist returns the list of tickers in the user's watchlist.
func (u *Usecase) GetWatchlist(userID int64) ([]string, error) {
	return u.watchlistRepo.GetByUser(userID)
}

// GetSettings returns the alert settings for a user.
func (u *Usecase) GetSettings(userID int64) domain.UserSettings {
	return u.alertRepo.GetSettings(userID)
}

// SetMinScore updates the minimum alert score for a user.
func (u *Usecase) SetMinScore(userID int64, score int) error {
	return u.alertRepo.SetMinScore(userID, score)
}

// SetAlertsEnabled enables or disables automatic alerts for a user.
func (u *Usecase) SetAlertsEnabled(userID int64, enabled bool) error {
	return u.alertRepo.SetAlertsEnabled(userID, enabled)
}

// ScanForUser returns all analyses for the user's watchlist where score >= minScore.
func (u *Usecase) ScanForUser(userID int64, minScore int) ([]*domain.StockAnalysis, error) {
	tickers, err := u.watchlistRepo.GetByUser(userID)
	if err != nil {
		return nil, err
	}
	var results []*domain.StockAnalysis
	u.analyzeAll(tickers, func(a *domain.StockAnalysis) {
		if a.Score >= minScore {
			results = append(results, a)
		}
	})
	return results, nil
}

// ListWatchlist returns all analyses for the user's watchlist regardless of score.
func (u *Usecase) ListWatchlist(userID int64) ([]*domain.StockAnalysis, error) {
	tickers, err := u.watchlistRepo.GetByUser(userID)
	if err != nil {
		return nil, err
	}
	var results []*domain.StockAnalysis
	u.analyzeAll(tickers, func(a *domain.StockAnalysis) {
		results = append(results, a)
	})
	return results, nil
}

// ProcessAlerts scans all users, checks settings and cooldown, records alerts,
// and returns a map of userID → analyses ready to send.
func (u *Usecase) ProcessAlerts() map[int64][]*domain.StockAnalysis {
	all, err := u.watchlistRepo.GetAllUsers()
	if err != nil {
		log.Printf("ProcessAlerts: GetAllUsers error: %v", err)
		return nil
	}

	result := make(map[int64][]*domain.StockAnalysis)
	for userID, tickers := range all {
		settings := u.alertRepo.GetSettings(userID)
		if !settings.AlertsEnabled {
			continue
		}
		u.analyzeAll(tickers, func(a *domain.StockAnalysis) {
			if a.Score >= settings.MinScore && u.alertRepo.CanSend(userID, a.Ticker, u.cfg.CooldownHours) {
				if err := u.alertRepo.Record(userID, a.Ticker, a.Score); err != nil {
					log.Printf("ProcessAlerts: Record error: %v", err)
				}
				result[userID] = append(result[userID], a)
			}
		})
	}
	return result
}

// CollectBriefings gathers all analyses for morning briefing (respects AlertsEnabled).
func (u *Usecase) CollectBriefings() map[int64][]*domain.StockAnalysis {
	all, err := u.watchlistRepo.GetAllUsers()
	if err != nil {
		log.Printf("CollectBriefings: GetAllUsers error: %v", err)
		return nil
	}

	result := make(map[int64][]*domain.StockAnalysis)
	for userID, tickers := range all {
		settings := u.alertRepo.GetSettings(userID)
		if !settings.AlertsEnabled || len(tickers) == 0 {
			continue
		}
		u.analyzeAll(tickers, func(a *domain.StockAnalysis) {
			result[userID] = append(result[userID], a)
		})
	}
	return result
}
