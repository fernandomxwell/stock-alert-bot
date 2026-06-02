package market

import (
	"fmt"
	"math"
	"time"

	"github.com/fernandomaxwell/stock-alert-bot/internal/config"
	"github.com/fernandomaxwell/stock-alert-bot/internal/domain"
	"github.com/fernandomaxwell/stock-alert-bot/internal/ports"
)

// Indicator thresholds used by the scoring algorithm.
const (
	rsiVeryOversold = 20.0
	rsiOversold     = 30.0
	rsiNearOversold = 40.0

	bbNearLowerPct = 0.1

	maSmallDiscount  = -5.0
	maMediumDiscount = -10.0
	maLargeDiscount  = -20.0

	stochOversold     = 20.0
	stochNearOversold = 30.0

	volElevated     = 1.5
	volCapitulation = 2.5

	near52WLow = 10.0
)

type marketService struct {
	stooqAPIKey string
}

// NewMarketService creates a new MarketService. If cfg.StooqAPIKey is set,
// Stooq is used as the data source; otherwise Yahoo Finance is used.
func NewMarketService(cfg *config.Config) ports.MarketService {
	svc := &marketService{stooqAPIKey: cfg.StooqAPIKey}
	if cfg.StooqAPIKey != "" {
		fetchOHLCV = newStooqFetcher(cfg.StooqAPIKey)
	}
	return svc
}

// Analyze fetches OHLCV data and computes all technical indicators and scores.
func (s *marketService) Analyze(ticker string) (*domain.StockAnalysis, error) {
	data, err := fetchOHLCV(ticker)
	if err != nil {
		return nil, err
	}

	n := len(data.Close)

	rsi := calcRSI(data.Close, 14)
	bb := calcBollinger(data.Close, 20, 2.0)
	stoch := calcStochastic(data.High, data.Low, data.Close, 14, 3)
	ma50 := calcSMA(data.Close, 50)
	ma200 := calcSMA(data.Close, 200)
	volMA20 := calcSMA(data.Volume, 20)

	period52w := min(maxTradingDays, n)
	high52w := calcRollingMax(data.Close, period52w)
	low52w := calcRollingMin(data.Close, period52w)

	prevClose := data.PrevClose
	if prevClose == 0 {
		prevClose = data.Close[n-2]
	}

	a := &domain.StockAnalysis{
		Ticker:    ticker,
		Price:     data.Close[n-1],
		PrevClose: prevClose,
		RSI:       last(rsi),
		BBUpper:   last(bb.Upper),
		BBMid:     last(bb.Mid),
		BBLower:   last(bb.Lower),
		StochK:    last(stoch.K),
		StochD:    last(stoch.D),
		MA50:      last(ma50),
		MA200:     last(ma200),
		Volume:    data.Volume[n-1],
		VolMA20:   last(volMA20),
		High52W:   last(high52w),
		Low52W:    last(low52w),
		FetchedAt: time.Now(),
	}

	if a.PrevClose > 0 {
		a.PriceChangePct = (a.Price - a.PrevClose) / a.PrevClose * 100
	}

	a.Score, a.Signals = score(a)
	a.Level, a.Advice = level(a.Score)

	return a, nil
}

// score calculates the confluence score from all technical indicators.
// Higher score = more indicators pointing to oversold conditions.
func score(a *domain.StockAnalysis) (int, []string) {
	sc := 0
	var signals []string

	// --- RSI: 0-3 points ---
	if !math.IsNaN(a.RSI) {
		switch {
		case a.RSI < rsiVeryOversold:
			sc += 3
			signals = append(signals, fmt.Sprintf("🔴 RSI %.1f — sangat oversold", a.RSI))
		case a.RSI < rsiOversold:
			sc += 2
			signals = append(signals, fmt.Sprintf("🟠 RSI %.1f — oversold", a.RSI))
		case a.RSI < rsiNearOversold:
			sc += 1
			signals = append(signals, fmt.Sprintf("🟡 RSI %.1f — mendekati oversold", a.RSI))
		}
	}

	// --- Bollinger Bands: 0-2 points ---
	if !math.IsNaN(a.BBLower) && !math.IsNaN(a.BBUpper) {
		bbRange := a.BBUpper - a.BBLower
		if bbRange > 0 {
			bbPct := (a.Price - a.BBLower) / bbRange
			switch {
			case a.Price < a.BBLower:
				sc += 2
				signals = append(signals, "🔴 Harga di bawah BB Lower — oversold ekstrem")
			case bbPct < bbNearLowerPct:
				sc += 1
				signals = append(signals, fmt.Sprintf("🟡 Mendekati BB Lower (%.0f%%B)", bbPct*100))
			}
		}
	}

	// --- MA50 Distance: 0-3 points ---
	if !math.IsNaN(a.MA50) && a.MA50 > 0 {
		dist := (a.Price - a.MA50) / a.MA50 * 100
		switch {
		case dist < maLargeDiscount:
			sc += 3
			signals = append(signals, fmt.Sprintf("🔴 %.1f%% di bawah MA50 — diskon besar", dist))
		case dist < maMediumDiscount:
			sc += 2
			signals = append(signals, fmt.Sprintf("🟠 %.1f%% di bawah MA50", dist))
		case dist < maSmallDiscount:
			sc += 1
			signals = append(signals, fmt.Sprintf("🟡 %.1f%% di bawah MA50", dist))
		}
	}

	// --- MA200 Distance: 0-2 points ---
	if !math.IsNaN(a.MA200) && a.MA200 > 0 {
		dist := (a.Price - a.MA200) / a.MA200 * 100
		switch {
		case dist < maLargeDiscount:
			sc += 2
			signals = append(signals, fmt.Sprintf("🔴 %.1f%% di bawah MA200", dist))
		case dist < maMediumDiscount:
			sc += 1
			signals = append(signals, fmt.Sprintf("🟠 %.1f%% di bawah MA200", dist))
		}
	}

	// --- Stochastic: 0-2 points ---
	if !math.IsNaN(a.StochK) {
		switch {
		case a.StochK < stochOversold:
			sc += 2
			signals = append(signals, fmt.Sprintf("🔴 Stochastic %%K %.1f — oversold", a.StochK))
		case a.StochK < stochNearOversold:
			sc += 1
			signals = append(signals, fmt.Sprintf("🟡 Stochastic %%K %.1f", a.StochK))
		}
	}

	// --- Volume Surge: 0-2 points ---
	if !math.IsNaN(a.VolMA20) && a.VolMA20 > 0 {
		ratio := a.Volume / a.VolMA20
		switch {
		case ratio > volCapitulation:
			sc += 2
			signals = append(signals, fmt.Sprintf("📊 Volume %.1fx rata-rata — capitulation", ratio))
		case ratio > volElevated:
			sc += 1
			signals = append(signals, fmt.Sprintf("📊 Volume %.1fx rata-rata", ratio))
		}
	}

	// --- 52-Week Low Proximity: 0-1 point ---
	if !math.IsNaN(a.Low52W) && a.Low52W > 0 {
		dist := (a.Price - a.Low52W) / a.Low52W * 100
		if dist < near52WLow {
			sc += 1
			signals = append(signals, fmt.Sprintf("📉 %.1f%% di atas 52-week low", dist))
		}
	}

	return sc, signals
}

// level translates a numeric score to a signal level and action advice.
func level(sc int) (string, string) {
	switch {
	case sc >= domain.ScoreVeryStrong:
		return "🚨 VERY STRONG", "Sinyal sangat kuat! Pertimbangkan alokasi penuh dari RDPU."
	case sc >= domain.ScoreStrong:
		return "🔴 STRONG", "Sinyal kuat — waktu yang baik untuk entry."
	case sc >= domain.ScoreModerate:
		return "🟠 MODERATE", "Sinyal cukup — pertimbangkan cicil bertahap (DCA)."
	case sc >= domain.ScoreWatch:
		return "🟡 WATCH", "Sinyal lemah — pantau lebih lanjut, belum perlu aksi."
	default:
		return "⚪ NORMAL", "Belum ada sinyal signifikan."
	}
}
