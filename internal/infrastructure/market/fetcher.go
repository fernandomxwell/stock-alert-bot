package market

import (
	"net/http"
	"net/http/cookiejar"
	"time"
)

const (
	minBarsRequired = 50
	maxTradingDays  = 252
	httpTimeout     = 15 * time.Second
	userAgent       = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

// fetchOHLCV adalah active data source yang digunakan seluruh aplikasi.
//
// Untuk switching data source, cukup ganti baris di bawah:
//
//	fetchOHLCVStooq  → Stooq.com (recommended untuk VPS/server)
//	fetchOHLCVYahoo  → Yahoo Finance (hanya untuk local/residential IP)
var fetchOHLCV = fetchOHLCVYahoo

func init() {
	jar, _ := cookiejar.New(nil)
	httpClient = &http.Client{
		Timeout: httpTimeout,
		Jar:     jar,
	}
}
