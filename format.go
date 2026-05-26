package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// fmtPrice memformat harga dengan pemisah ribuan (format Indonesia: 9.500).
func fmtPrice(p float64) string {
	if math.IsNaN(p) || p == 0 {
		return "N/A"
	}
	s := strconv.FormatInt(int64(math.Round(p)), 10)
	n := len(s)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

func fmtPct(p float64) string {
	if p >= 0 {
		return fmt.Sprintf("+%.2f%%", p)
	}
	return fmt.Sprintf("%.2f%%", p)
}

func changeEmoji(pct float64) string {
	if pct < 0 {
		return "📉"
	}
	return "📈"
}

func scoreIcon(score int) string {
	switch {
	case score >= 10:
		return "🚨"
	case score >= 7:
		return "🔴"
	case score >= 5:
		return "🟠"
	case score >= 3:
		return "🟡"
	default:
		return "⚪"
	}
}

// formatAlertMessage memformat pesan alert ringkas untuk dikirim saat sinyal muncul.
func formatAlertMessage(a *StockAnalysis) string {
	name := strings.TrimSuffix(a.Ticker, ".JK")
	var sb strings.Builder

	sb.WriteString("🔔 *SINYAL BUY ON WEAKNESS*\n\n")
	sb.WriteString(fmt.Sprintf("📊 *%s*\n", name))
	sb.WriteString(fmt.Sprintf("💰 Harga: Rp %s (%s %s)\n", fmtPrice(a.Price), changeEmoji(a.PriceChangePct), fmtPct(a.PriceChangePct)))
	sb.WriteString("\n📈 *Indikator Aktif:*\n")

	for _, sig := range a.Signals {
		sb.WriteString("  " + sig + "\n")
	}

	sb.WriteString(fmt.Sprintf("\n⚡ *Skor: %d/%d* — %s\n", a.Score, MaxScore, a.Level))
	sb.WriteString(fmt.Sprintf("\n💡 _%s_\n", a.Advice))
	sb.WriteString("💼 _Deploy amunisi RDPU dengan bijak._")

	return sb.String()
}

// formatDetailMessage memformat analisis lengkap untuk perintah /status.
func formatDetailMessage(a *StockAnalysis) string {
	name := strings.TrimSuffix(a.Ticker, ".JK")
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("📊 *Analisis Detail: %s*\n\n", name))
	sb.WriteString(fmt.Sprintf("💰 Harga: Rp %s (%s)\n", fmtPrice(a.Price), fmtPct(a.PriceChangePct)))

	sb.WriteString("\n*Nilai Indikator:*\n")

	rsiStr := "N/A"
	if !math.IsNaN(a.RSI) {
		rsiStr = fmt.Sprintf("%.1f", a.RSI)
	}
	sb.WriteString(fmt.Sprintf("• RSI (14): `%s`\n", rsiStr))

	if !math.IsNaN(a.StochK) {
		sb.WriteString(fmt.Sprintf("• Stochastic %%K: `%.1f`\n", a.StochK))
	}
	if !math.IsNaN(a.MA50) && a.MA50 > 0 {
		dist := (a.Price - a.MA50) / a.MA50 * 100
		sb.WriteString(fmt.Sprintf("• MA50: `Rp %s` (%s)\n", fmtPrice(a.MA50), fmtPct(dist)))
	}
	if !math.IsNaN(a.MA200) && a.MA200 > 0 {
		dist := (a.Price - a.MA200) / a.MA200 * 100
		sb.WriteString(fmt.Sprintf("• MA200: `Rp %s` (%s)\n", fmtPrice(a.MA200), fmtPct(dist)))
	}
	if !math.IsNaN(a.BBLower) {
		sb.WriteString(fmt.Sprintf("• BB Lower: `Rp %s`\n", fmtPrice(a.BBLower)))
		sb.WriteString(fmt.Sprintf("• BB Upper: `Rp %s`\n", fmtPrice(a.BBUpper)))
	}
	if !math.IsNaN(a.VolMA20) && a.VolMA20 > 0 {
		sb.WriteString(fmt.Sprintf("• Vol / VolMA20: `%.2fx`\n", a.Volume/a.VolMA20))
	}
	if !math.IsNaN(a.Low52W) && a.Low52W > 0 {
		distLow := (a.Price - a.Low52W) / a.Low52W * 100
		sb.WriteString(fmt.Sprintf("• 52W Low: `Rp %s` (+%.1f%%)\n", fmtPrice(a.Low52W), distLow))
		sb.WriteString(fmt.Sprintf("• 52W High: `Rp %s`\n", fmtPrice(a.High52W)))
	}

	sb.WriteString("\n*Sinyal Aktif:*\n")
	if len(a.Signals) == 0 {
		sb.WriteString("  _(tidak ada sinyal saat ini)_\n")
	} else {
		for _, sig := range a.Signals {
			sb.WriteString("  " + sig + "\n")
		}
	}

	sb.WriteString(fmt.Sprintf("\n⚡ *Skor: %d/%d* — %s\n", a.Score, MaxScore, a.Level))
	sb.WriteString(fmt.Sprintf("💡 _%s_", a.Advice))

	return sb.String()
}
