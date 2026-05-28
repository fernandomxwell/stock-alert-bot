package dto

import (
	"fmt"
	"math"
	"strings"

	"github.com/fernandomaxwell/stock-alert-bot/internal/domain"
	"github.com/fernandomaxwell/stock-alert-bot/pkg/numfmt"
)

// AlertMessage formats a concise alert message to send when a signal appears.
func AlertMessage(a *domain.StockAnalysis) string {
	name := strings.TrimSuffix(a.Ticker, domain.TickerSuffixIDX)
	var sb strings.Builder

	sb.WriteString("🔔 *SINYAL BUY ON WEAKNESS*\n\n")
	sb.WriteString(fmt.Sprintf("📊 *%s*\n", name))
	sb.WriteString(fmt.Sprintf("💰 Harga: Rp %s (%s %s)\n", numfmt.Price(a.Price), numfmt.ChangeEmoji(a.PriceChangePct), numfmt.Pct(a.PriceChangePct)))
	sb.WriteString("\n📈 *Indikator Aktif:*\n")

	for _, sig := range a.Signals {
		sb.WriteString("  " + sig + "\n")
	}

	sb.WriteString(fmt.Sprintf("\n⚡ *Skor: %d/%d* — %s\n", a.Score, domain.MaxScore, a.Level))
	sb.WriteString(fmt.Sprintf("\n💡 _%s_\n", a.Advice))
	sb.WriteString("💼 _Deploy amunisi RDPU dengan bijak._")

	return sb.String()
}

// DetailMessage formats a full analysis for the /status command.
func DetailMessage(a *domain.StockAnalysis) string {
	name := strings.TrimSuffix(a.Ticker, domain.TickerSuffixIDX)
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("📊 *Analisis Detail: %s*\n\n", name))
	sb.WriteString(fmt.Sprintf("💰 Harga: Rp %s (%s)\n", numfmt.Price(a.Price), numfmt.Pct(a.PriceChangePct)))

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
		sb.WriteString(fmt.Sprintf("• MA50: `Rp %s` (%s)\n", numfmt.Price(a.MA50), numfmt.Pct(dist)))
	}
	if !math.IsNaN(a.MA200) && a.MA200 > 0 {
		dist := (a.Price - a.MA200) / a.MA200 * 100
		sb.WriteString(fmt.Sprintf("• MA200: `Rp %s` (%s)\n", numfmt.Price(a.MA200), numfmt.Pct(dist)))
	}
	if !math.IsNaN(a.BBLower) {
		sb.WriteString(fmt.Sprintf("• BB Lower: `Rp %s`\n", numfmt.Price(a.BBLower)))
		sb.WriteString(fmt.Sprintf("• BB Upper: `Rp %s`\n", numfmt.Price(a.BBUpper)))
	}
	if !math.IsNaN(a.VolMA20) && a.VolMA20 > 0 {
		sb.WriteString(fmt.Sprintf("• Vol / VolMA20: `%.2fx`\n", a.Volume/a.VolMA20))
	}
	if !math.IsNaN(a.Low52W) && a.Low52W > 0 {
		distLow := (a.Price - a.Low52W) / a.Low52W * 100
		sb.WriteString(fmt.Sprintf("• 52W Low: `Rp %s` (+%.1f%%)\n", numfmt.Price(a.Low52W), distLow))
		sb.WriteString(fmt.Sprintf("• 52W High: `Rp %s`\n", numfmt.Price(a.High52W)))
	}

	sb.WriteString("\n*Sinyal Aktif:*\n")
	if len(a.Signals) == 0 {
		sb.WriteString("  _(tidak ada sinyal saat ini)_\n")
	} else {
		for _, sig := range a.Signals {
			sb.WriteString("  " + sig + "\n")
		}
	}

	sb.WriteString(fmt.Sprintf("\n⚡ *Skor: %d/%d* — %s\n", a.Score, domain.MaxScore, a.Level))
	sb.WriteString(fmt.Sprintf("💡 _%s_", a.Advice))

	return sb.String()
}
