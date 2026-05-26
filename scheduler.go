package main

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var jakartaTZ *time.Location

func init() {
	var err error
	jakartaTZ, err = time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Fatal("Gagal load timezone Asia/Jakarta:", err)
	}
}

func startScheduler(cfg *Config) *cron.Cron {
	c := cron.New(cron.WithLocation(jakartaTZ))

	// Scan setiap jam saat sesi perdagangan IDX buka (Senin-Jumat)
	// Sesi 1: 09:00-11:30 WIB | Sesi 2: 13:30-15:49 WIB
	c.AddFunc("5 9,10,11,13,14,15 * * 1-5", func() {
		log.Println("Scheduler: mulai scan berkala...")
		scheduledScan(cfg)
	})

	// Scan ringkasan setelah pasar tutup (16:30 WIB)
	c.AddFunc("30 16 * * 1-5", func() {
		log.Println("Scheduler: scan penutupan...")
		scheduledScan(cfg)
	})

	// Morning briefing sebelum pasar buka (08:30 WIB)
	c.AddFunc("30 8 * * 1-5", func() {
		log.Println("Scheduler: morning briefing...")
		morningBriefing(cfg)
	})

	c.Start()
	log.Println("Scheduler aktif (Asia/Jakarta)")
	return c
}

// scheduledScan mengecek semua watchlist dan mengirim alert jika ada sinyal.
func scheduledScan(cfg *Config) {
	all, err := getAllWatchlists()
	if err != nil {
		log.Printf("scheduledScan: getAllWatchlists error: %v", err)
		return
	}

	for userID, tickers := range all {
		settings := getUserSettings(userID)
		if !settings.AlertsEnabled {
			continue
		}

		for _, ticker := range tickers {
			a, err := analyzeStock(ticker)
			if err != nil {
				log.Printf("scheduledScan: %s error: %v", ticker, err)
				time.Sleep(time.Second)
				continue
			}

			if a.Score >= settings.MinScore && canSendAlert(userID, ticker, cfg.CooldownHours) {
				if err := recordAlert(userID, ticker, a.Score); err != nil {
					log.Printf("recordAlert error: %v", err)
				}
				sendAlert(userID, formatAlertMessage(a))
			}

			time.Sleep(700 * time.Millisecond)
		}
	}
}

// morningBriefing mengirim rangkuman status watchlist sebelum pasar buka.
func morningBriefing(cfg *Config) {
	all, err := getAllWatchlists()
	if err != nil {
		return
	}

	for userID, tickers := range all {
		settings := getUserSettings(userID)
		if !settings.AlertsEnabled || len(tickers) == 0 {
			continue
		}

		type entry struct {
			name  string
			score int
			price float64
			chg   float64
		}

		var entries []entry
		for _, ticker := range tickers {
			a, err := analyzeStock(ticker)
			if err == nil {
				entries = append(entries, entry{
					name:  strings.TrimSuffix(ticker, ".JK"),
					score: a.Score,
					price: a.Price,
					chg:   a.PriceChangePct,
				})
			}
			time.Sleep(700 * time.Millisecond)
		}

		// Urutkan dari skor tertinggi ke terendah
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].score > entries[j].score
		})

		now := time.Now().In(jakartaTZ)
		var lines []string
		lines = append(lines, fmt.Sprintf("☀️ *Morning Briefing — %s*\n", now.Format("02 Jan 2006")))
		lines = append(lines, "Status watchlist kamu:\n")

		for _, e := range entries {
			lines = append(lines, fmt.Sprintf(
				"%s *%s* — Skor %d | Rp %s (%s)",
				scoreIcon(e.score), e.name, e.score, fmtPrice(e.price), fmtPct(e.chg),
			))
		}

		lines = append(lines, "\n💼 _RDPU siap deploy saat sinyal 🔴 atau 🚨 muncul!_")
		sendAlert(userID, strings.Join(lines, "\n"))
	}
}

func sendAlert(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	if _, err := botAPI.Send(msg); err != nil {
		log.Printf("sendAlert ke %d gagal: %v", chatID, err)
	}
}
