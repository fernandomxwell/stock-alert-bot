package main

import (
	"fmt"
	"math"
	"time"
)

// StockAnalysis menyimpan semua data dan hasil analisis teknikal sebuah saham.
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

// MaxScore adalah total poin maksimum yang mungkin dicapai.
const MaxScore = 15

// analyzeStock mengambil data dari Yahoo Finance dan menghitung semua indikator.
func analyzeStock(ticker string) (*StockAnalysis, error) {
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

	period52w := min(252, n)
	high52w := calcRollingMax(data.Close, period52w)
	low52w := calcRollingMin(data.Close, period52w)

	a := &StockAnalysis{
		Ticker:    ticker,
		Price:     data.Close[n-1],
		PrevClose: data.Close[n-2],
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

	a.Score, a.Signals = scoreStock(a)
	a.Level, a.Advice = signalLevel(a.Score)

	return a, nil
}

// scoreStock menghitung skor konfluensi dari semua indikator teknikal.
// Semakin tinggi skor = semakin banyak indikator yang menunjukkan kondisi oversold.
func scoreStock(a *StockAnalysis) (int, []string) {
	score := 0
	var signals []string

	// --- RSI: 0-3 poin ---
	// RSI mengukur kecepatan perubahan harga. < 30 = pasar terlalu banyak jual.
	if !math.IsNaN(a.RSI) {
		switch {
		case a.RSI < 20:
			score += 3
			signals = append(signals, fmt.Sprintf("🔴 RSI %.1f — sangat oversold", a.RSI))
		case a.RSI < 30:
			score += 2
			signals = append(signals, fmt.Sprintf("🟠 RSI %.1f — oversold", a.RSI))
		case a.RSI < 40:
			score += 1
			signals = append(signals, fmt.Sprintf("🟡 RSI %.1f — mendekati oversold", a.RSI))
		}
	}

	// --- Bollinger Bands: 0-2 poin ---
	// Harga di luar ±2σ dari MA20 = kondisi abnormal secara statistik.
	if !math.IsNaN(a.BBLower) && !math.IsNaN(a.BBUpper) {
		bbRange := a.BBUpper - a.BBLower
		if bbRange > 0 {
			bbPct := (a.Price - a.BBLower) / bbRange
			switch {
			case a.Price < a.BBLower:
				score += 2
				signals = append(signals, "🔴 Harga di bawah BB Lower — oversold ekstrem")
			case bbPct < 0.1:
				score += 1
				signals = append(signals, fmt.Sprintf("🟡 Mendekati BB Lower (%.0f%%B)", bbPct*100))
			}
		}
	}

	// --- MA50 Distance: 0-3 poin ---
	// Jarak harga dari Moving Average 50 hari = diskon dari tren jangka menengah.
	if !math.IsNaN(a.MA50) && a.MA50 > 0 {
		dist := (a.Price - a.MA50) / a.MA50 * 100
		switch {
		case dist < -20:
			score += 3
			signals = append(signals, fmt.Sprintf("🔴 %.1f%% di bawah MA50 — diskon besar", dist))
		case dist < -10:
			score += 2
			signals = append(signals, fmt.Sprintf("🟠 %.1f%% di bawah MA50", dist))
		case dist < -5:
			score += 1
			signals = append(signals, fmt.Sprintf("🟡 %.1f%% di bawah MA50", dist))
		}
	}

	// --- MA200 Distance: 0-2 poin ---
	// Jarak dari MA200 = diskon dari tren jangka panjang (benchmark institusi).
	if !math.IsNaN(a.MA200) && a.MA200 > 0 {
		dist := (a.Price - a.MA200) / a.MA200 * 100
		switch {
		case dist < -20:
			score += 2
			signals = append(signals, fmt.Sprintf("🔴 %.1f%% di bawah MA200", dist))
		case dist < -10:
			score += 1
			signals = append(signals, fmt.Sprintf("🟠 %.1f%% di bawah MA200", dist))
		}
	}

	// --- Stochastic: 0-2 poin ---
	// Posisi harga relatif terhadap range 14 hari. < 20 = oversold zone.
	if !math.IsNaN(a.StochK) {
		switch {
		case a.StochK < 20:
			score += 2
			signals = append(signals, fmt.Sprintf("🔴 Stochastic %%K %.1f — oversold", a.StochK))
		case a.StochK < 30:
			score += 1
			signals = append(signals, fmt.Sprintf("🟡 Stochastic %%K %.1f", a.StochK))
		}
	}

	// --- Volume Surge: 0-2 poin ---
	// Volume abnormal saat harga turun = capitulation (jual panik massal = potensi bottom).
	if !math.IsNaN(a.VolMA20) && a.VolMA20 > 0 {
		ratio := a.Volume / a.VolMA20
		switch {
		case ratio > 2.5:
			score += 2
			signals = append(signals, fmt.Sprintf("📊 Volume %.1fx rata-rata — capitulation", ratio))
		case ratio > 1.5:
			score += 1
			signals = append(signals, fmt.Sprintf("📊 Volume %.1fx rata-rata", ratio))
		}
	}

	// --- 52-Week Low Proximity: 0-1 poin ---
	// Mendekati titik terendah setahun = area support psikologis dan historis yang kuat.
	if !math.IsNaN(a.Low52W) && a.Low52W > 0 {
		dist := (a.Price - a.Low52W) / a.Low52W * 100
		if dist < 10 {
			score += 1
			signals = append(signals, fmt.Sprintf("📉 %.1f%% di atas 52-week low", dist))
		}
	}

	return score, signals
}

// signalLevel menerjemahkan skor numerik ke level sinyal dan saran tindakan.
func signalLevel(score int) (string, string) {
	switch {
	case score >= 10:
		return "🚨 VERY STRONG", "Sinyal sangat kuat! Pertimbangkan alokasi penuh dari RDPU."
	case score >= 7:
		return "🔴 STRONG", "Sinyal kuat — waktu yang baik untuk entry."
	case score >= 5:
		return "🟠 MODERATE", "Sinyal cukup — pertimbangkan cicil bertahap (DCA)."
	case score >= 3:
		return "🟡 WATCH", "Sinyal lemah — pantau lebih lanjut, belum perlu aksi."
	default:
		return "⚪ NORMAL", "Belum ada sinyal signifikan."
	}
}
