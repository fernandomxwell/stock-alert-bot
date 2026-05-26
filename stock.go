package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"
)

// OHLCV menyimpan data harga historis (Open, High, Low, Close, Volume).
type OHLCV struct {
	Open   []float64
	High   []float64
	Low    []float64
	Close  []float64
	Volume []float64
}

type yahooChartResponse struct {
	Chart struct {
		Result []struct {
			Timestamps []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open   []*float64 `json:"open"`
					High   []*float64 `json:"high"`
					Low    []*float64 `json:"low"`
					Close  []*float64 `json:"close"`
					Volume []*float64 `json:"volume"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

// fetchOHLCV mengambil data historis 12 bulan dari Yahoo Finance.
func fetchOHLCV(ticker string) (*OHLCV, error) {
	end := time.Now().Unix()
	start := time.Now().AddDate(-1, 0, 0).Unix()

	url := fmt.Sprintf(
		"https://query1.finance.yahoo.com/v8/finance/chart/%s?period1=%d&period2=%d&interval=1d",
		ticker, start, end,
	)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request gagal: %w", err)
	}
	defer resp.Body.Close()

	var yr yahooChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&yr); err != nil {
		return nil, fmt.Errorf("decode gagal: %w", err)
	}

	if yr.Chart.Error != nil {
		return nil, fmt.Errorf("yahoo error: %s", yr.Chart.Error.Description)
	}
	if len(yr.Chart.Result) == 0 || len(yr.Chart.Result[0].Indicators.Quote) == 0 {
		return nil, fmt.Errorf("tidak ada data untuk %s", ticker)
	}

	q := yr.Chart.Result[0].Indicators.Quote[0]
	if len(q.Close) < 50 {
		return nil, fmt.Errorf("data tidak cukup: %d bar", len(q.Close))
	}

	return &OHLCV{
		Open:   derefSlice(q.Open),
		High:   derefSlice(q.High),
		Low:    derefSlice(q.Low),
		Close:  derefSlice(q.Close),
		Volume: derefSlice(q.Volume),
	}, nil
}

// derefSlice mengkonversi []*float64 (bisa nil) ke []float64 (NaN untuk nil).
func derefSlice(in []*float64) []float64 {
	out := make([]float64, len(in))
	for i, v := range in {
		if v == nil {
			out[i] = math.NaN()
		} else {
			out[i] = *v
		}
	}
	return out
}
