package app

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/fernandomaxwell/stock-alert-bot/internal/config"
	"github.com/fernandomaxwell/stock-alert-bot/internal/infrastructure/database"
)

// Server encapsulates the HTTP server, bot, container, and config.
type Server struct {
	fiber     *fiber.App
	bot       *tgbotapi.BotAPI
	container *Container
	cfg       *config.Config
}

func registerCommands(bot *tgbotapi.BotAPI) error {
	cmd := tgbotapi.NewSetMyCommands(
		tgbotapi.BotCommand{Command: "watch", Description: "Tambah saham ke watchlist (contoh: /watch BBCA TLKM)"},
		tgbotapi.BotCommand{Command: "unwatch", Description: "Hapus saham dari watchlist"},
		tgbotapi.BotCommand{Command: "list", Description: "Tampilkan watchlist & skor sinyal saat ini"},
		tgbotapi.BotCommand{Command: "scan", Description: "Scan manual watchlist sekarang"},
		tgbotapi.BotCommand{Command: "status", Description: "Analisis detail satu saham (contoh: /status BBCA)"},
		tgbotapi.BotCommand{Command: "threshold", Description: "Set skor minimum alert (1-15, contoh: /threshold 5)"},
		tgbotapi.BotCommand{Command: "alerts", Description: "Aktifkan/matikan alert otomatis (/alerts on|off)"},
		tgbotapi.BotCommand{Command: "explain", Description: "Penjelasan setiap indikator teknikal & alasan threshold"},
		tgbotapi.BotCommand{Command: "help", Description: "Tampilkan bantuan dan daftar perintah"},
	)
	_, err := bot.Request(cmd)
	return err
}

// Bootstrap loads config, initialises the database and bot, wires dependencies,
// and returns a ready-to-start Server.
func Bootstrap() *Server {
	cfg := config.Load()

	database.Init(cfg.DBPath)

	bot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		log.Fatalf("Gagal inisialisasi bot: %v", err)
	}
	log.Printf("Bot aktif sebagai @%s", bot.Self.UserName)

	if err := registerCommands(bot); err != nil {
		log.Printf("Gagal register commands: %v", err)
	}

	container := Build(bot, cfg)
	container.StockScheduler.Start()

	app := fiber.New(fiber.Config{
		AppName:       "Stock Alert Bot",
		StrictRouting: true,
	})
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} ${method} ${path}\n",
	}))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"bot":    "@" + bot.Self.UserName,
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// Telegram webhook endpoint — token in path prevents unauthorised access
	webhookPath := "/webhook/" + cfg.TelegramToken
	app.Post(webhookPath, func(c *fiber.Ctx) error {
		var update tgbotapi.Update
		if err := json.Unmarshal(c.Body(), &update); err != nil {
			return c.SendStatus(fiber.StatusBadRequest)
		}
		go container.StockHandler.HandleUpdate(update)
		return c.SendStatus(fiber.StatusOK)
	})

	return &Server{
		fiber:     app,
		bot:       bot,
		container: container,
		cfg:       cfg,
	}
}

// Start runs the server in webhook or polling mode and blocks until shutdown.
func (s *Server) Start() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	webhookPath := "/webhook/" + s.cfg.TelegramToken

	if s.cfg.WebhookURL != "" {
		s.runWebhookMode(webhookPath, quit)
	} else {
		s.runPollingMode(quit)
	}
}

// runWebhookMode registers a Telegram webhook and serves via Fiber.
func (s *Server) runWebhookMode(webhookPath string, quit <-chan os.Signal) {
	fullURL := s.cfg.WebhookURL + webhookPath
	wh, err := tgbotapi.NewWebhook(fullURL)
	if err != nil {
		log.Fatalf("Gagal buat webhook config: %v", err)
	}
	if _, err := s.bot.Request(wh); err != nil {
		log.Fatalf("Gagal set webhook ke Telegram: %v", err)
	}
	log.Printf("Webhook aktif: %s", fullURL)

	go func() {
		log.Printf("Fiber listening :%s", s.cfg.Port)
		if err := s.fiber.Listen(":" + s.cfg.Port); err != nil {
			log.Fatal(err)
		}
	}()

	<-quit
	log.Println("Shutting down...")
	s.container.StockScheduler.Stop()
	s.fiber.ShutdownWithTimeout(5 * time.Second)
}

// runPollingMode uses long-polling and also starts Fiber for health checks.
func (s *Server) runPollingMode(quit <-chan os.Signal) {
	// Remove old webhook if set
	if _, err := s.bot.Request(tgbotapi.DeleteWebhookConfig{}); err != nil {
		log.Printf("Gagal hapus webhook: %v", err)
	}

	go func() {
		log.Printf("Fiber listening :%s (health check aktif)", s.cfg.Port)
		if err := s.fiber.Listen(":" + s.cfg.Port); err != nil {
			log.Printf("Fiber error: %v", err)
		}
	}()

	log.Println("Bot berjalan dalam mode polling...")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := s.bot.GetUpdatesChan(u)

	for {
		select {
		case <-quit:
			log.Println("Shutting down...")
			s.bot.StopReceivingUpdates()
			s.container.StockScheduler.Stop()
			s.fiber.ShutdownWithTimeout(5 * time.Second)
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			go s.container.StockHandler.HandleUpdate(update)
		}
	}
}
