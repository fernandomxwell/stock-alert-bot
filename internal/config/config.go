package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// App is the package-level config instance set by Load().
var App *Config

// Config holds all application configuration.
type Config struct {
	TelegramToken string
	AllowedUsers  map[int64]bool
	WebhookURL    string
	Port          string
	MinScore      int
	CooldownHours int
	DBPath        string
	StooqAPIKey   string
}

// Load reads configuration from environment and sets App.
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file, reading from environment")
	}

	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_TOKEN wajib diisi")
	}

	allowedUsers := make(map[int64]bool)
	if raw := os.Getenv("ALLOWED_USERS"); raw != "" {
		for _, s := range strings.Split(raw, ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
				allowedUsers[id] = true
			}
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "stock_alert.db"
	}

	App = &Config{
		TelegramToken: token,
		AllowedUsers:  allowedUsers,
		WebhookURL:    os.Getenv("WEBHOOK_URL"),
		Port:          port,
		MinScore:      envInt("MIN_SCORE", 4),
		CooldownHours: envInt("COOLDOWN_HOURS", 4),
		DBPath:        dbPath,
		StooqAPIKey:   os.Getenv("STOOQ_API_KEY"),
	}
	return App
}

// IsAllowed checks whether a user is allowed to use the bot.
func (c *Config) IsAllowed(userID int64) bool {
	if len(c.AllowedUsers) == 0 {
		return true
	}
	return c.AllowedUsers[userID]
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
