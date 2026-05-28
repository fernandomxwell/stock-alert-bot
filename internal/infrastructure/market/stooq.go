package market

// Stooq.com digunakan sebagai alternatif Yahoo Finance.
// Memerlukan API key gratis — daftar di: https://stooq.com/q/d/?s=bbca.id&get_apikey
// Set environment variable: STOOQ_API_KEY=<key_anda>
// Data source: https://stooq.com (end-of-day, delayed ~15 menit)
//
// Format ticker: BBCA.JK (Yahoo) → bbca.id (Stooq)

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// toStooqTicker mengkonversi format ticker Yahoo Finance ke format Stooq.
// "BBCA.JK" → "bbca.id"
func toStooqTicker(ticker string) string {
	s := strings.ToLower(ticker)
	s = strings.TrimSuffix(s, ".jk")
	return s + ".id"
}

// newStooqFetcher mengembalikan fungsi fetcher yang menggunakan apiKey yang diberikan.
func newStooqFetcher(apiKey string) func(string) (*OHLCV, error) {
	return func(ticker string) (*OHLCV, error) {
		return fetchOHLCVStooq(ticker, apiKey)
	}
}

// fetchOHLCVStooq mengambil data historis dari Stooq.com via CSV.
func fetchOHLCVStooq(ticker, apiKey string) (*OHLCV, error) {
	stTicker := toStooqTicker(ticker)
	url := fmt.Sprintf("https://stooq.com/q/d/l/?s=%s&i=d&k=%s", stTicker, apiKey)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request gagal: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("baca response gagal: %w", err)
	}

	bodyStr := strings.TrimSpace(string(body))
	if strings.HasPrefix(bodyStr, "<") {
		preview := bodyStr
		if len(preview) > 120 {
			preview = preview[:120]
		}
		return nil, fmt.Errorf("Stooq mengembalikan HTML untuk %s (ticker tidak valid atau IP diblokir): %.120s", ticker, preview)
	}

	csvReader := csv.NewReader(strings.NewReader(bodyStr))
	csvReader.FieldsPerRecord = -1
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse CSV gagal: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("tidak ada data untuk %s", ticker)
	}

	if len(records[0]) == 0 || !strings.EqualFold(strings.TrimSpace(records[0][0]), "Date") {
		preview := bodyStr
		if len(preview) > 120 {
			preview = preview[:120]
		}
		return nil, fmt.Errorf("format CSV Stooq tidak dikenali untuk %s, header[0]=%q, preview: %.120s", ticker, records[0][0], preview)
	}

	type bar struct {
		date                            time.Time
		open, high, low, close_, volume float64
	}

	var bars []bar
	for _, r := range records[1:] {
		if len(r) < 6 {
			continue
		}
		date, err := time.Parse("2006-01-02", strings.TrimSpace(r[0]))
		if err != nil {
			continue
		}
		open, _ := strconv.ParseFloat(r[1], 64)
		high, _ := strconv.ParseFloat(r[2], 64)
		low, _ := strconv.ParseFloat(r[3], 64)
		cls, _ := strconv.ParseFloat(r[4], 64)
		vol, _ := strconv.ParseFloat(r[5], 64)

		if cls == 0 {
			continue
		}
		bars = append(bars, bar{date, open, high, low, cls, vol})
	}

	if len(bars) < minBarsRequired {
		return nil, fmt.Errorf("data tidak cukup untuk %s: hanya %d bar", ticker, len(bars))
	}

	// Stooq mengembalikan data terbaru di atas — urutkan ascending by date
	sort.Slice(bars, func(i, j int) bool {
		return bars[i].date.Before(bars[j].date)
	})

	// Batasi ke maxTradingDays bar terbaru (~1 tahun trading) setelah diurutkan
	if len(bars) > maxTradingDays {
		bars = bars[len(bars)-maxTradingDays:]
	}

	ohlcv := &OHLCV{
		Open:   make([]float64, len(bars)),
		High:   make([]float64, len(bars)),
		Low:    make([]float64, len(bars)),
		Close:  make([]float64, len(bars)),
		Volume: make([]float64, len(bars)),
	}
	for i, b := range bars {
		ohlcv.Open[i] = b.open
		ohlcv.High[i] = b.high
		ohlcv.Low[i] = b.low
		ohlcv.Close[i] = b.close_
		ohlcv.Volume[i] = b.volume
	}

	return ohlcv, nil
}
