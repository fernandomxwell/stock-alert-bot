package domain

import "time"

const (
	MaxScore    = 15
	ScoreVeryStrong = 10
	ScoreStrong     = 7
	ScoreModerate   = 5
	ScoreWatch      = 3

	DefaultMinScore = 4

	TickerSuffixIDX = ".JK"
)

// StockAnalysis holds all data and technical analysis results for a stock.
type StockAnalysis struct {
	Ticker         string
	Price          float64
	PrevClose      float64
	PriceChangePct float64
	RSI            float64
	BBUpper        float64
	BBMid          float64
	BBLower        float64
	StochK         float64
	StochD         float64
	MA50           float64
	MA200          float64
	Volume         float64
	VolMA20        float64
	High52W        float64
	Low52W         float64
	Score          int
	Signals        []string
	Level          string
	Advice         string
	FetchedAt      time.Time
}
