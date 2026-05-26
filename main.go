package main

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
)

func main() {
	cfg := loadConfig()

	initDB(cfg.DBPath)
	defer db.Close()

	initBot(cfg.TelegramToken)

	scheduler := startScheduler(cfg)
	defer scheduler.Stop()

	app := fiber.New(fiber.Config{
		AppName:       "Stock Alert Bot",
		StrictRouting: true,
	})
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} ${method} ${path}\n",
	}))

	// Health check — berguna untuk monitoring atau uptime checker
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"bot":    "@" + botAPI.Self.UserName,
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// Endpoint webhook Telegram — path mengandung token agar tidak bisa diakses sembarangan
	webhookPath := "/webhook/" + cfg.TelegramToken
	app.Post(webhookPath, func(c *fiber.Ctx) error {
		var update tgbotapi.Update
		if err := json.Unmarshal(c.Body(), &update); err != nil {
			return c.SendStatus(fiber.StatusBadRequest)
		}
		go handleUpdate(update, cfg)
		return c.SendStatus(fiber.StatusOK)
	})

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	if cfg.WebhookURL != "" {
		runWebhookMode(cfg, app, webhookPath, quit)
	} else {
		runPollingMode(cfg, app, quit)
	}
}

// runWebhookMode menjalankan bot dengan Telegram webhook via Fiber.
// Membutuhkan URL publik (domain/IP dengan HTTPS) yang terdaftar ke Telegram.
func runWebhookMode(cfg *Config, app *fiber.App, webhookPath string, quit <-chan os.Signal) {
	fullURL := cfg.WebhookURL + webhookPath
	wh, err := tgbotapi.NewWebhook(fullURL)
	if err != nil {
		log.Fatalf("Gagal buat webhook config: %v", err)
	}
	if _, err := botAPI.Request(wh); err != nil {
		log.Fatalf("Gagal set webhook ke Telegram: %v", err)
	}
	log.Printf("Webhook aktif: %s", fullURL)

	go func() {
		log.Printf("Fiber listening :%s", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatal(err)
		}
	}()

	<-quit
	log.Println("Shutting down...")
	app.ShutdownWithTimeout(5 * time.Second)
}

// runPollingMode menjalankan bot dengan long polling — cocok untuk local dev atau VPS tanpa domain.
// Fiber tetap berjalan untuk endpoint /health.
func runPollingMode(cfg *Config, app *fiber.App, quit <-chan os.Signal) {
	// Hapus webhook lama jika ada
	if _, err := botAPI.Request(tgbotapi.DeleteWebhookConfig{}); err != nil {
		log.Printf("Gagal hapus webhook: %v", err)
	}

	go func() {
		log.Printf("Fiber listening :%s (health check aktif)", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Printf("Fiber error: %v", err)
		}
	}()

	log.Println("Bot berjalan dalam mode polling...")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := botAPI.GetUpdatesChan(u)

	for {
		select {
		case <-quit:
			log.Println("Shutting down...")
			botAPI.StopReceivingUpdates()
			app.ShutdownWithTimeout(5 * time.Second)
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			go handleUpdate(update, cfg)
		}
	}
}
