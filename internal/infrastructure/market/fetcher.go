package market

// fetchOHLCV adalah active data source yang digunakan seluruh aplikasi.
//
// Untuk switching data source, cukup ganti baris di bawah:
//
//	fetchOHLCVStooq  → Stooq.com (recommended untuk VPS/server)
//	fetchOHLCVYahoo  → Yahoo Finance (hanya untuk local/residential IP)
var fetchOHLCV = fetchOHLCVYahoo
