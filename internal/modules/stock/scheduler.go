package stock

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/robfig/cron/v3"

	"github.com/fernandomaxwell/stock-alert-bot/internal/domain"
	"github.com/fernandomaxwell/stock-alert-bot/internal/modules/stock/dto"
	"github.com/fernandomaxwell/stock-alert-bot/pkg/numfmt"
)

var jakartaTZ *time.Location

func init() {
	var err error
	jakartaTZ, err = time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Fatal("Gagal load timezone Asia/Jakarta:", err)
	}
}

// Scheduler manages cron-based stock scanning and morning briefings.
type Scheduler struct {
	usecase *Usecase
	bot     *tgbotapi.BotAPI
	cron    *cron.Cron
}

// NewScheduler creates a new Scheduler.
func NewScheduler(usecase *Usecase, bot *tgbotapi.BotAPI) *Scheduler {
	return &Scheduler{
		usecase: usecase,
		bot:     bot,
	}
}

// Start initializes and starts the cron scheduler.
func (s *Scheduler) Start() {
	s.cron = cron.New(cron.WithLocation(jakartaTZ))

	// Scan every hour during IDX trading sessions (Mon-Fri)
	// Session 1: 09:00-11:30 WIB | Session 2: 13:30-15:49 WIB
	s.cron.AddFunc("5 9,10,11,13,14,15 * * 1-5", func() {
		log.Println("Scheduler: mulai scan berkala...")
		s.runScan()
	})

	// Closing scan after market close (16:30 WIB)
	s.cron.AddFunc("30 16 * * 1-5", func() {
		log.Println("Scheduler: scan penutupan...")
		s.runScan()
	})

	// Morning briefing before market open (08:30 WIB)
	s.cron.AddFunc("30 8 * * 1-5", func() {
		log.Println("Scheduler: morning briefing...")
		s.runMorningBriefing()
	})

	s.cron.Start()
	log.Println("Scheduler aktif (Asia/Jakarta)")
}

// Stop gracefully stops the cron scheduler.
func (s *Scheduler) Stop() {
	if s.cron != nil {
		s.cron.Stop()
	}
}

func (s *Scheduler) sendAlert(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = tgbotapi.ModeMarkdown
	if _, err := s.bot.Send(msg); err != nil {
		log.Printf("sendAlert ke %d gagal: %v", chatID, err)
	}
}

// runScan processes alerts for all users and sends signals that meet threshold+cooldown.
func (s *Scheduler) runScan() {
	results := s.usecase.ProcessAlerts()
	for userID, analyses := range results {
		for _, a := range analyses {
			s.sendAlert(userID, dto.AlertMessage(a))
		}
	}
}

// runMorningBriefing sends a watchlist summary to all users before market opens.
func (s *Scheduler) runMorningBriefing() {
	allBriefings := s.usecase.CollectBriefings()

	for userID, analyses := range allBriefings {
		if len(analyses) == 0 {
			continue
		}

		// Sort by score descending
		sort.Slice(analyses, func(i, j int) bool {
			return analyses[i].Score > analyses[j].Score
		})

		now := time.Now().In(jakartaTZ)
		var lines []string
		lines = append(lines, fmt.Sprintf("☀️ *Morning Briefing — %s*\n", now.Format("02 Jan 2006")))
		lines = append(lines, "Status watchlist kamu:\n")

		for _, a := range analyses {
			name := strings.TrimSuffix(a.Ticker, domain.TickerSuffixIDX)
			lines = append(lines, fmt.Sprintf(
				"%s *%s* — Skor %d | Rp %s (%s)",
				numfmt.ScoreIcon(a.Score), name, a.Score, numfmt.Price(a.Price), numfmt.Pct(a.PriceChangePct),
			))
		}

		lines = append(lines, "\n💼 _RDPU siap deploy saat sinyal 🔴 atau 🚨 muncul!_")
		s.sendAlert(userID, strings.Join(lines, "\n"))
	}
}
