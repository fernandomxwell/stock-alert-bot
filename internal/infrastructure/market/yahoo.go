package market

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"sync"
	"time"
)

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

var (
	httpClient *http.Client
	crumb      string
	crumbMu    sync.Mutex
)

func init() {
	jar, _ := cookiejar.New(nil)
	httpClient = &http.Client{
		Timeout: 15 * time.Second,
		Jar:     jar,
	}
}

// fetchCrumb mengambil session cookie dari finance.yahoo.com lalu mengambil crumb.
// Yahoo Finance mengharuskan keduanya ada di setiap API call sejak 2024.
func fetchCrumb() (string, error) {
	// Step 1: kunjungi finance.yahoo.com agar server menanam cookie di jar
	req, _ := http.NewRequest("GET", "https://finance.yahoo.com/", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("gagal fetch cookie: %w", err)
	}
	resp.Body.Close()

	// Step 2: ambil crumb menggunakan cookie yang sudah ada di jar
	req2, _ := http.NewRequest("GET", "https://query1.finance.yahoo.com/v1/test/getcrumb", nil)
	req2.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	resp2, err := httpClient.Do(req2)
	if err != nil {
		return "", fmt.Errorf("gagal fetch crumb: %w", err)
	}
	defer resp2.Body.Close()

	body, err := io.ReadAll(resp2.Body)
	if err != nil {
		return "", err
	}

	c := strings.TrimSpace(string(body))
	if c == "" || strings.HasPrefix(c, "<") {
		return "", fmt.Errorf("crumb tidak valid (kemungkinan rate-limited)")
	}
	return c, nil
}

// getCrumb mengembalikan crumb yang tersimpan, atau mengambil yang baru jika belum ada.
func getCrumb() (string, error) {
	crumbMu.Lock()
	defer crumbMu.Unlock()

	if crumb != "" {
		return crumb, nil
	}

	c, err := fetchCrumb()
	if err != nil {
		return "", err
	}
	crumb = c
	return crumb, nil
}

// invalidateCrumb mereset crumb agar di-fetch ulang pada request berikutnya.
func invalidateCrumb() {
	crumbMu.Lock()
	crumb = ""
	crumbMu.Unlock()
}

// fetchOHLCVYahoo mengambil data historis 12 bulan dari Yahoo Finance Chart API.
// Catatan: Yahoo Finance memblokir datacenter/VPS IP — gunakan fetchOHLCVStooq untuk server.
func fetchOHLCVYahoo(ticker string) (*OHLCV, error) {
	c, err := getCrumb()
	if err != nil {
		return nil, err
	}

	data, err := doFetch(ticker, c)
	if err != nil {
		// Crumb mungkin kadaluarsa — invalidate dan coba sekali lagi
		invalidateCrumb()
		c2, err2 := getCrumb()
		if err2 != nil {
			return nil, err
		}
		data, err = doFetch(ticker, c2)
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func doFetch(ticker, c string) (*OHLCV, error) {
	end := time.Now().Unix()
	start := time.Now().AddDate(-1, 0, 0).Unix()

	url := fmt.Sprintf(
		"https://query1.finance.yahoo.com/v8/finance/chart/%s?period1=%d&period2=%d&interval=1d&crumb=%s",
		ticker, start, end, c,
	)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json,text/plain,*/*")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request gagal: %w", err)
	}
	defer resp.Body.Close()

	var yr yahooChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&yr); err != nil {
		return nil, fmt.Errorf("decode gagal (crumb mungkin kadaluarsa): %w", err)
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
