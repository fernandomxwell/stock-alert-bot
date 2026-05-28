package app

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/fernandomaxwell/stock-alert-bot/internal/config"
	"github.com/fernandomaxwell/stock-alert-bot/internal/infrastructure/market"
	"github.com/fernandomaxwell/stock-alert-bot/internal/infrastructure/repository"
	"github.com/fernandomaxwell/stock-alert-bot/internal/modules/stock"
	"github.com/fernandomaxwell/stock-alert-bot/internal/ports"
)

// Container holds all wired application dependencies.
type Container struct {
	WatchlistRepo  ports.WatchlistRepository
	AlertRepo      ports.AlertRepository
	IndicatorRepo  ports.IndicatorRepository
	MarketService  ports.MarketService
	StockUsecase   *stock.Usecase
	StockHandler   *stock.Handler
	StockScheduler *stock.Scheduler
}

// Build wires all dependencies and returns a Container instance.
func Build(bot *tgbotapi.BotAPI, cfg *config.Config) *Container {
	watchlistRepo := repository.NewWatchlistRepository()
	alertRepo := repository.NewAlertRepository()
	indicatorRepo := repository.NewIndicatorRepository()
	marketSvc := market.NewMarketService(cfg)

	stockUsecase := stock.NewUsecase(watchlistRepo, alertRepo, marketSvc, cfg)
	stockHandler := stock.NewHandler(stockUsecase, bot, cfg, indicatorRepo)
	stockScheduler := stock.NewScheduler(stockUsecase, bot)

	return &Container{
		WatchlistRepo:  watchlistRepo,
		AlertRepo:      alertRepo,
		IndicatorRepo:  indicatorRepo,
		MarketService:  marketSvc,
		StockUsecase:   stockUsecase,
		StockHandler:   stockHandler,
		StockScheduler: stockScheduler,
	}
}
