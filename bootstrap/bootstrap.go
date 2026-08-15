package bootstrap

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"sync"

	"github.com/Serajian/go-hexa-boilerplate/config"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure/registry"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/collector"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/publisher"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/repository"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/receiver"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/diagnostics"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/Serajian/go-hexa-boilerplate/pkg/scheduler"
)

// App encapsulates the application's core services.
type App struct {
	sync.WaitGroup
	metric      *registry.MetricsRegistry
	repo        *driven.Repository
	publisher   *driven.Publisher
	collector   *driven.MetricCollector
	driving     *driving.Container
	db          *registry.DBRegistry
	cache       *registry.CacheRegistry
	httpServer  *registry.HTTPServerRegistry
	rateLimiter *registry.RateLimiterRegistry
	messaging   *registry.MessagingRegistry
	scheduler   *scheduler.Scheduler
}

// Initialize sets up the application's core services.
func Initialize(ctx context.Context) (*App, error) {
	var err error

	app := &App{}

	// 0) initialize metrics
	met := registry.NewMetricsRegistry(ctx)
	app.metric = met

	// 1) initialize databases
	dbRegistry, err := registry.NewDBRegistry(ctx)
	if err != nil {
		return nil, err
	}
	app.db = dbRegistry

	// 2) initialize cache
	cacheRegistry, err := registry.NewCacheRegistry(ctx, dbRegistry.GetRedisClient())
	if err != nil {
		return nil, err
	}
	app.cache = cacheRegistry

	// 3) initialize message queue
	handler := receiver.NewConsumerHandler()
	mRegistry, err := registry.NewMessagingRegistry(ctx, handler)
	if err != nil {
		return nil, err
	}
	app.messaging = mRegistry

	// 4) initialize driven repository adapters
	repo := app.initDrivenRepositoryAdapters(ctx)
	app.repo = repo

	// 5) initialize driven publisher adapters
	pub := app.initDrivenPublisherAdapters(ctx)
	app.publisher = pub

	// 6) initialize driven metric collector adapters
	coll := app.initDrivenMetricCollectorAdapters(ctx)
	app.collector = coll

	// 7) initialize ports
	srvContainer := app.initPorts(ctx)
	app.driving = srvContainer

	// 8) initialize rate limiter
	rl := registry.NewRateLimiterRegistry(ctx, app.db.GetRedisClient())
	app.rateLimiter = rl

	// 9) initialize httpserver server
	handlerHTTP := http.NewGinAdapter(app.driving, app.rateLimiter.Local)
	httpRegistry := registry.NewHTTPServerRegistry(handlerHTTP.Engine, config.HTTPServer())
	app.httpServer = httpRegistry

	// 10) initialize scheduler
	app.scheduler = scheduler.NewScheduler(ctx)

	logger.From(ctx).Info("finish initializing app")

	return app, err
}

func (app *App) initDrivenRepositoryAdapters(ctx context.Context) *driven.Repository {
	diagnosticsAdapter := repository.NewHcAdapter(app.db)
	gameAdapter := repository.NewGameRepository(app.db, app.cache)

	logger.From(ctx).Info("driven repository adapters initialized")

	return &driven.Repository{
		Diagnostics: diagnosticsAdapter,
		Game:        gameAdapter,
	}
}

func (app *App) initDrivenPublisherAdapters(ctx context.Context) *driven.Publisher {
	diagnosticsAdapter := publisher.NewHcAdapter(app.messaging.GetKafkaProducer())
	gameAdapter := publisher.NewAdapter(app.messaging)

	logger.From(ctx).Info("driven publisher adapters initialized")

	return &driven.Publisher{
		Diagnostics: diagnosticsAdapter,
		Game:        gameAdapter,
	}
}

func (app *App) initDrivenMetricCollectorAdapters(ctx context.Context) *driven.MetricCollector {
	diagMC := collector.NewDiagnosticsMetricCollector(app.metric)

	logger.From(ctx).Info("driven metric collector adapters initialized")
	return &driven.MetricCollector{
		Diagnostics: diagMC,
	}
}

func (app *App) initPorts(ctx context.Context) *driving.Container {
	diagnosticsService := diagnostics.NewService(
		app.repo.Diagnostics,
		app.publisher.Diagnostics,
		app.collector.Diagnostics,
	)

	gameService := game.NewService(app.repo.Game)

	logger.From(ctx).Info("ports initialized")

	return &driving.Container{
		DiagnosticsSRV: diagnosticsService,
		GameSRV:        gameService,
	}
}

// Start begins the application's core services.
func (app *App) Start(ctx context.Context) {
	logger.From(ctx).Info("starting application")

	app.Add(3)
	go app.safeRun(ctx, "httpserver", func() {
		if err := app.httpServer.Start(ctx); err != nil {
			logger.From(ctx).Error("failed http server", "error", err.Error())
		}
	})
	go app.safeRun(ctx, "scheduler", func() { app.scheduler.Start(ctx) })
	go app.safeRun(ctx, "Kafka consumer", func() {
		if err := app.messaging.GetKafkaConsumer().Consume(ctx); err != nil {
			logger.From(ctx).Error("failed Kafka consumer", "error", err.Error())
		}
	})
}

// Stop gracefully shuts down the application's core services.
func (app *App) Stop(ctx context.Context) {
	logger.From(ctx).Warn("stopping application")

	if app.db != nil {
		if err := app.db.CloseAll(ctx); err != nil {
			logger.From(ctx).Error("close databases", "error", err.Error())
		}
	}

	if app.cache != nil {
		app.cache.Close(ctx)
	}

	if app.messaging != nil {
		if err := app.messaging.Close(); err != nil {
			logger.From(ctx).Error("close messaging", "error", err.Error())
		}
	}

	if app.scheduler != nil {
		app.scheduler.Stop(ctx)
	}

	if app.httpServer != nil {
		if err := app.httpServer.Stop(ctx); err != nil {
			logger.From(ctx).Error("stop http server", "error", err.Error())
		}
	}
}

// GracefulShutdown handles the graceful shutdown of the application.
// It waits for an OS signal, stops the application services, and signals completion.
func (app *App) GracefulShutdown(
	ctx context.Context,
	quitSignal <-chan os.Signal,
	done chan<- bool,
) {
	// wait for os signals
	<-quitSignal

	logger.From(ctx).Warn("start graceful shutdown")

	app.Stop(ctx)

	logger.From(ctx).Info("finish graceful shutdown")

	close(done)
}

// safeRun wraps a function to recover from panic and log it
func (app *App) safeRun(ctx context.Context, component string, fn func()) {
	msg := fmt.Sprintf("%s panic recovered", component)
	defer app.Done()
	defer func() {
		if r := recover(); r != nil {
			logger.From(ctx).Error(
				"Panic recovered",
				"message", msg,
				"recover", r,
				"stack", string(debug.Stack()))
		}
	}()
	fn()
}
