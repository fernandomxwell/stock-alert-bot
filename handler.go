package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var botAPI *tgbotapi.BotAPI

func initBot(token string) {
	var err error
	botAPI, err = tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("Gagal inisialisasi bot: %v", err)
	}
	log.Printf("Bot aktif sebagai @%s", botAPI.Self.UserName)
}

func handleUpdate(update tgbotapi.Update, cfg *Config) {
	msg := update.Message
	if msg == nil || !msg.IsCommand() {
		return
	}
	if !cfg.IsAllowed(msg.From.ID) {
		return
	}

	args := strings.Fields(msg.CommandArguments())

	switch msg.Command() {
	case "start", "help":
		sendHelp(msg.Chat.ID)
	case "watch":
		handleWatch(msg.Chat.ID, msg.From.ID, args)
	case "unwatch":
		handleUnwatch(msg.Chat.ID, msg.From.ID, args)
	case "list":
		handleList(msg.Chat.ID, msg.From.ID, cfg)
	case "scan":
		handleScan(msg.Chat.ID, msg.From.ID, cfg)
	case "status":
		handleStatus(msg.Chat.ID, args)
	case "threshold":
		handleThreshold(msg.Chat.ID, msg.From.ID, args)
	case "alerts":
		handleAlerts(msg.Chat.ID, msg.From.ID, args)
	}
}

func send(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	if _, err := botAPI.Send(msg); err != nil {
		log.Printf("Gagal kirim ke %d: %v", chatID, err)
	}
}

func sendHelp(chatID int64) {
	// Backtick tidak bisa dipakai dalam raw string Go, jadi pakai double-quoted string.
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
	send(chatID, text)
}

// normalizeTicker menambahkan suffix .JK untuk saham IDX jika belum ada.
func normalizeTicker(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !strings.Contains(s, ".") {
		s += ".JK"
	}
	return s
}

func handleWatch(chatID, userID int64, args []string) {
	if len(args) == 0 {
		send(chatID, "Contoh: `/watch BBCA TLKM BMRI`")
		return
	}

	send(chatID, "⏳ Memvalidasi ticker...")

	var added, failed []string
	for _, raw := range args {
		ticker := normalizeTicker(raw)
		name := strings.TrimSuffix(ticker, ".JK")
		if _, err := analyzeStock(ticker); err != nil {
			log.Printf("Validasi %s gagal: %v", ticker, err)
			failed = append(failed, name)
		} else {
			if err := addToWatchlist(userID, ticker); err != nil {
				log.Printf("DB error: %v", err)
			}
			added = append(added, name)
		}
		time.Sleep(600 * time.Millisecond) // hindari rate limit Yahoo Finance
	}

	var lines []string
	if len(added) > 0 {
		lines = append(lines, "✅ Ditambahkan: "+strings.Join(added, ", "))
	}
	if len(failed) > 0 {
		lines = append(lines, "❌ Tidak ditemukan: "+strings.Join(failed, ", "))
	}
	send(chatID, strings.Join(lines, "\n"))
}

func handleUnwatch(chatID, userID int64, args []string) {
	if len(args) == 0 {
		send(chatID, "Contoh: `/unwatch BBCA`")
		return
	}
	var removed []string
	for _, raw := range args {
		ticker := normalizeTicker(raw)
		removeFromWatchlist(userID, ticker)
		removed = append(removed, strings.TrimSuffix(ticker, ".JK"))
	}
	send(chatID, "🗑️ Dihapus: "+strings.Join(removed, ", "))
}

func handleList(chatID, userID int64, cfg *Config) {
	tickers, err := getWatchlist(userID)
	if err != nil || len(tickers) == 0 {
		send(chatID, "Watchlist kosong. Gunakan `/watch BBCA TLKM` untuk menambahkan saham.")
		return
	}

	settings := getUserSettings(userID)
	send(chatID, fmt.Sprintf("⏳ Mengambil data %d saham...", len(tickers)))

	var lines []string
	lines = append(lines, "📋 *Watchlist & Status Sinyal*\n")

	for _, ticker := range tickers {
		name := strings.TrimSuffix(ticker, ".JK")
		a, err := analyzeStock(ticker)
		if err != nil {
			lines = append(lines, fmt.Sprintf("❓ *%s* — gagal ambil data", name))
			time.Sleep(600 * time.Millisecond)
			continue
		}
		lines = append(lines, fmt.Sprintf(
			"%s *%s* — Skor %d | Rp %s (%s)",
			scoreIcon(a.Score), name, a.Score, fmtPrice(a.Price), fmtPct(a.PriceChangePct),
		))
		time.Sleep(600 * time.Millisecond)
	}

	lines = append(lines, fmt.Sprintf("\n_Threshold alert: skor ≥ %d_", settings.MinScore))
	send(chatID, strings.Join(lines, "\n"))
}

func handleScan(chatID, userID int64, cfg *Config) {
	tickers, err := getWatchlist(userID)
	if err != nil || len(tickers) == 0 {
		send(chatID, "Watchlist kosong.")
		return
	}

	settings := getUserSettings(userID)
	send(chatID, fmt.Sprintf("🔍 Scanning %d saham (threshold: %d)...", len(tickers), settings.MinScore))

	found := 0
	for _, ticker := range tickers {
		a, err := analyzeStock(ticker)
		if err != nil {
			time.Sleep(600 * time.Millisecond)
			continue
		}
		if a.Score >= settings.MinScore {
			found++
			send(chatID, formatAlertMessage(a))
		}
		time.Sleep(600 * time.Millisecond)
	}

	send(chatID, fmt.Sprintf("✅ Scan selesai. *%d sinyal* ditemukan dari %d saham.", found, len(tickers)))
}

func handleStatus(chatID int64, args []string) {
	if len(args) == 0 {
		send(chatID, "Contoh: `/status BBCA`")
		return
	}
	ticker := normalizeTicker(args[0])
	name := strings.TrimSuffix(ticker, ".JK")

	send(chatID, fmt.Sprintf("⏳ Menganalisis *%s*...", name))

	a, err := analyzeStock(ticker)
	if err != nil {
		send(chatID, fmt.Sprintf("❌ Gagal mengambil data %s: %v", name, err))
		return
	}
	send(chatID, formatDetailMessage(a))
}

func handleThreshold(chatID, userID int64, args []string) {
	if len(args) == 0 {
		send(chatID, "Contoh: `/threshold 5` (angka 1-15)")
		return
	}
	var val int
	if _, err := fmt.Sscan(args[0], &val); err != nil || val < 1 || val > 15 {
		send(chatID, "❌ Threshold harus angka antara 1-15.")
		return
	}
	setMinScore(userID, val)
	send(chatID, fmt.Sprintf("✅ Threshold diset ke *%d*. Alert aktif jika skor ≥ %d.", val, val))
}

func handleAlerts(chatID, userID int64, args []string) {
	if len(args) == 0 || (args[0] != "on" && args[0] != "off") {
		send(chatID, "Gunakan `/alerts on` atau `/alerts off`")
		return
	}
	if args[0] == "on" {
		setAlertsEnabled(userID, 1)
		send(chatID, "✅ Alert otomatis diaktifkan.")
	} else {
		setAlertsEnabled(userID, 0)
		send(chatID, "🔕 Alert otomatis dimatikan.")
	}
}
