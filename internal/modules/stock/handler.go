package stock

import (
	"fmt"
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/fernandomaxwell/stock-alert-bot/internal/config"
	"github.com/fernandomaxwell/stock-alert-bot/internal/modules/stock/dto"
	"github.com/fernandomaxwell/stock-alert-bot/pkg/numfmt"
)

// Handler processes incoming Telegram updates.
type Handler struct {
	usecase *Usecase
	bot     *tgbotapi.BotAPI
	cfg     *config.Config
}

// NewHandler creates a new Handler.
func NewHandler(usecase *Usecase, bot *tgbotapi.BotAPI, cfg *config.Config) *Handler {
	return &Handler{usecase: usecase, bot: bot, cfg: cfg}
}

// HandleUpdate processes a single Telegram update.
func (h *Handler) HandleUpdate(update tgbotapi.Update) {
	msg := update.Message
	if msg == nil || !msg.IsCommand() {
		return
	}
	if !h.cfg.IsAllowed(msg.From.ID) {
		return
	}

	args := strings.Fields(msg.CommandArguments())

	switch msg.Command() {
	case "start", "help":
		h.sendHelp(msg.Chat.ID)
	case "watch":
		h.handleWatch(msg.Chat.ID, msg.From.ID, args)
	case "unwatch":
		h.handleUnwatch(msg.Chat.ID, msg.From.ID, args)
	case "list":
		h.handleList(msg.Chat.ID, msg.From.ID)
	case "scan":
		h.handleScan(msg.Chat.ID, msg.From.ID)
	case "status":
		h.handleStatus(msg.Chat.ID, args)
	case "threshold":
		h.handleThreshold(msg.Chat.ID, msg.From.ID, args)
	case "alerts":
		h.handleAlerts(msg.Chat.ID, msg.From.ID, args)
	}
}

func (h *Handler) send(chatID int64, text string) {
	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = "Markdown"
	if _, err := h.bot.Send(m); err != nil {
		log.Printf("Gagal kirim ke %d: %v", chatID, err)
	}
}

func (h *Handler) sendHelp(chatID int64) {
	text := "🤖 *Stock Alert Bot*\n" +
		"Deteksi anomali harga saham IDX untuk strategi _buy on weakness_.\n\n" +
		"*Perintah:*\n" +
		"• `/watch BBCA TLKM BMRI` — tambah ke watchlist\n" +
		"• `/unwatch BBCA` — hapus dari watchlist\n" +
		"• `/list` — tampilkan watchlist & skor sinyal\n" +
		"• `/scan` — scan manual sekarang\n" +
		"• `/status BBCA` — analisis detail satu saham\n" +
		"• `/threshold 5` — set skor minimum alert \\(1\\-15, default 4\\)\n" +
		"• `/alerts on|off` — aktifkan/matikan alert otomatis\n" +
		"• `/help` — bantuan ini\n\n" +
		"*Indikator \\(skor 0\\-15\\):*\n" +
		"RSI · Bollinger Bands · MA50/200 · Stochastic · Volume · 52W Low\n\n" +
		"*Level sinyal:*\n" +
		"⚪ Normal \\(<3\\) · 🟡 Watch \\(3\\-4\\) · 🟠 Moderate \\(5\\-6\\)\n" +
		"🔴 Strong \\(7\\-9\\) · 🚨 Very Strong \\(10\\+\\)\n\n" +
		"🎯 _Gunakan dana di RDPU sebagai war chest — deploy saat sinyal kuat muncul._"
	h.send(chatID, text)
}

func (h *Handler) handleWatch(chatID, userID int64, args []string) {
	if len(args) == 0 {
		h.send(chatID, "Contoh: `/watch BBCA TLKM BMRI`")
		return
	}

	h.send(chatID, "⏳ Memvalidasi ticker...")

	var added, failed []string
	for _, raw := range args {
		ticker := NormalizeTicker(raw)
		name := strings.TrimSuffix(ticker, ".JK")
		if err := h.usecase.AddWatch(userID, ticker); err != nil {
			log.Printf("Validasi %s gagal: %v", ticker, err)
			failed = append(failed, name)
		} else {
			added = append(added, name)
		}
	}

	var lines []string
	if len(added) > 0 {
		lines = append(lines, "✅ Ditambahkan: "+strings.Join(added, ", "))
	}
	if len(failed) > 0 {
		lines = append(lines, "❌ Tidak ditemukan: "+strings.Join(failed, ", "))
	}
	h.send(chatID, strings.Join(lines, "\n"))
}

func (h *Handler) handleUnwatch(chatID, userID int64, args []string) {
	if len(args) == 0 {
		h.send(chatID, "Contoh: `/unwatch BBCA`")
		return
	}
	var removed []string
	for _, raw := range args {
		ticker := NormalizeTicker(raw)
		h.usecase.RemoveWatch(userID, ticker)
		removed = append(removed, strings.TrimSuffix(ticker, ".JK"))
	}
	h.send(chatID, "🗑️ Dihapus: "+strings.Join(removed, ", "))
}

func (h *Handler) handleList(chatID, userID int64) {
	tickers, err := h.usecase.GetWatchlist(userID)
	if err != nil || len(tickers) == 0 {
		h.send(chatID, "Watchlist kosong. Gunakan `/watch BBCA TLKM` untuk menambahkan saham.")
		return
	}

	settings := h.usecase.GetSettings(userID)
	h.send(chatID, fmt.Sprintf("⏳ Mengambil data %d saham...", len(tickers)))

	analyses, _ := h.usecase.ListWatchlist(userID)

	var lines []string
	lines = append(lines, "📋 *Watchlist & Status Sinyal*\n")

	for _, a := range analyses {
		name := strings.TrimSuffix(a.Ticker, ".JK")
		lines = append(lines, fmt.Sprintf(
			"%s *%s* — Skor %d | Rp %s (%s)",
			numfmt.ScoreIcon(a.Score), name, a.Score, numfmt.Price(a.Price), numfmt.Pct(a.PriceChangePct),
		))
	}

	lines = append(lines, fmt.Sprintf("\n_Threshold alert: skor ≥ %d_", settings.MinScore))
	h.send(chatID, strings.Join(lines, "\n"))
}

func (h *Handler) handleScan(chatID, userID int64) {
	tickers, err := h.usecase.GetWatchlist(userID)
	if err != nil || len(tickers) == 0 {
		h.send(chatID, "Watchlist kosong.")
		return
	}

	settings := h.usecase.GetSettings(userID)
	h.send(chatID, fmt.Sprintf("🔍 Scanning %d saham (threshold: %d)...", len(tickers), settings.MinScore))

	results, _ := h.usecase.ScanForUser(userID, settings.MinScore)
	for _, a := range results {
		h.send(chatID, dto.AlertMessage(a))
	}

	h.send(chatID, fmt.Sprintf("✅ Scan selesai. *%d sinyal* ditemukan dari %d saham.", len(results), len(tickers)))
}

func (h *Handler) handleStatus(chatID int64, args []string) {
	if len(args) == 0 {
		h.send(chatID, "Contoh: `/status BBCA`")
		return
	}
	ticker := NormalizeTicker(args[0])
	name := strings.TrimSuffix(ticker, ".JK")

	h.send(chatID, fmt.Sprintf("⏳ Menganalisis *%s*...", name))

	a, err := h.usecase.Analyze(ticker)
	if err != nil {
		h.send(chatID, fmt.Sprintf("❌ Gagal mengambil data %s: %v", name, err))
		return
	}
	h.send(chatID, dto.DetailMessage(a))
}

func (h *Handler) handleThreshold(chatID, userID int64, args []string) {
	if len(args) == 0 {
		h.send(chatID, "Contoh: `/threshold 5` (angka 1-15)")
		return
	}
	var val int
	if _, err := fmt.Sscan(args[0], &val); err != nil || val < 1 || val > 15 {
		h.send(chatID, "❌ Threshold harus angka antara 1-15.")
		return
	}
	h.usecase.SetMinScore(userID, val)
	h.send(chatID, fmt.Sprintf("✅ Threshold diset ke *%d*. Alert aktif jika skor ≥ %d.", val, val))
}

func (h *Handler) handleAlerts(chatID, userID int64, args []string) {
	if len(args) == 0 || (args[0] != "on" && args[0] != "off") {
		h.send(chatID, "Gunakan `/alerts on` atau `/alerts off`")
		return
	}
	if args[0] == "on" {
		h.usecase.SetAlertsEnabled(userID, true)
		h.send(chatID, "✅ Alert otomatis diaktifkan.")
	} else {
		h.usecase.SetAlertsEnabled(userID, false)
		h.send(chatID, "🔕 Alert otomatis dimatikan.")
	}
}
