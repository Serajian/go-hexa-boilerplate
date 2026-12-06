package bootstrap

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"sync"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/collector"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/limiter"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/logging"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/publisher"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/repository"
	tracingadapter "github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/tracing"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/jobs"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/metrics"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/scheduler"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/health"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/monitoring"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/ratelimit"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/tracing"
)

// App encapsulates the application's core services.
type App struct {
	sync.WaitGroup
	log         *logger.Logger
	metrics     *metrics.Registry
	repo        *driven.Repository
	publisher   *driven.Publisher
	collector   *driven.MetricCollector
	limiter     *driven.RateLimiter
	driving     *driving.Container
	db          *registry.DBRegistry
	cache       *registry.CacheRegistry
	httpServer  *registry.HTTPServerRegistry
	rateLimiter *registry.RateLimiterRegistry
	messaging   *registry.MessagingRegistry
	scheduler   *scheduler.Scheduler
}

// Initialize sets up the application's core services.
func Initialize(ctx context.Context, log *logger.Logger) (*App, error) {
	var err error

	app := &App{log: log}

	// 0) initialize metrics
	app.metrics = metrics.New()

	// 1) initialize databases
	dbRegistry, err := registry.NewDBRegistry(ctx, log)
	if err != nil {
		return nil, err
	}
	app.db = dbRegistry

	// 2) initialize cache
	cacheRegistry, err := registry.NewCacheRegistry(ctx, dbRegistry.GetRedisClient(), log)
	if err != nil {
		return nil, err
	}
	app.cache = cacheRegistry

	// 3) initialize rate limiter
	app.rateLimiter = registry.NewRateLimiterRegistry(ctx, dbRegistry.GetRedisClient(), log)

	// 4) initialize message queue
	handler := messageconsumer.NewHandler()
	mRegistry, err := registry.NewMessagingRegistry(ctx, handler, log)
	if err != nil {
		return nil, err
	}
	app.messaging = mRegistry

	// 5) initialize driven repository adapters
	repo := app.initDrivenRepositoryAdapters(ctx)
	app.repo = repo

	// 6) initialize driven publisher adapters
	pub := app.initDrivenPublisherAdapters(ctx)
	app.publisher = pub

	// 7) initialize driven metric collector adapters
	coll := app.initDrivenMetricCollectorAdapters(ctx)
	app.collector = coll

	// 8) initialize driven rate limiter adapters
	app.limiter = app.initDrivenRateLimiterAdapters(ctx)

	// 9) initialize domain services and the use cases built on them
	app.driving = app.initUseCases(ctx)
	handler.SetTracer(app.driving.Tracing) // before Start begins consuming

	// 10) initialize httpserver server
	handlerHTTP, err := http.NewGinAdapter(app.driving)
	if err != nil {
		return nil, err
	}
	httpRegistry := registry.NewHTTPServerRegistry(handlerHTTP.Engine, config.HTTPServer(), log)
	app.httpServer = httpRegistry

	// 11) initialize the scheduler and register the jobs on it
	sched, err := scheduler.New(log)
	if err != nil {
		return nil, err
	}
	if err = jobs.New(app.driving.Health, app.driving.Tracing).Register(sched); err != nil {
		return nil, err
	}
	app.scheduler = sched

	app.log.Info(ctx, "finish initializing app")

	return app, err
}

func (app *App) initDrivenRepositoryAdapters(ctx context.Context) *driven.Repository {
	boilerplateAdapter := repository.NewBoilerplateRepository(app.db)
	gameAdapter := repository.NewGameRepository(app.db, app.cache)

	app.log.Info(ctx, "driven repository adapters initialized")

	return &driven.Repository{
		Boilerplate: boilerplateAdapter,
		Game:        gameAdapter,
	}
}

func (app *App) initDrivenPublisherAdapters(ctx context.Context) *driven.Publisher {
	boilerplateAdapter := publisher.NewBoilerplateAdapter(app.messaging.GetKafkaProducer())
	gameAdapter := publisher.NewAdapter(app.messaging)

	app.log.Info(ctx, "driven publisher adapters initialized")

	return &driven.Publisher{
		Boilerplate: boilerplateAdapter,
		Game:        gameAdapter,
	}
}

func (app *App) initDrivenMetricCollectorAdapters(ctx context.Context) *driven.MetricCollector {
	boilerplateMC := collector.NewBoilerplateMetricCollector(app.metrics)

	app.log.Info(ctx, "driven metric collector adapters initialized")
	return &driven.MetricCollector{
		Boilerplate: boilerplateMC,
	}
}

func (app *App) initDrivenRateLimiterAdapters(ctx context.Context) *driven.RateLimiter {
	boilerplateRL := limiter.NewBoilerplateRateLimiter(app.rateLimiter)

	app.log.Info(ctx, "driven rate limiter adapters initialized")
	return &driven.RateLimiter{
		Boilerplate: boilerplateRL,
	}
}

// initUseCases builds the domain services and the use cases over them; driving
// adapters only ever receive use cases.
func (app *App) initUseCases(ctx context.Context) *driving.Container {
	boilerplateService := boilerplate.NewService(
		app.repo.Boilerplate,
		app.publisher.Boilerplate,
		app.collector.Boilerplate,
		app.limiter.Boilerplate,
		logging.New(app.log),
		tracingadapter.Tracer{},
	)
	gameService := game.NewService(app.repo.Game, logging.New(app.log))

	app.log.Info(ctx, "use cases initialized")

	return &driving.Container{
		Health:     health.New(boilerplateService),
		Monitoring: monitoring.New(boilerplateService),
		GameAdmin:  gameadmin.New(gameService),
		RateLimit:  ratelimit.New(boilerplateService),
		Tracing:    tracing.New(boilerplateService),
	}
}

// Start begins the application's core services.
func (app *App) Start(ctx context.Context) {
	app.log.Info(ctx, "starting application")

	app.Add(4)
	go app.safeRun(ctx, "httpserver", func() {
		if err := app.httpServer.Start(ctx); err != nil {
			app.log.Error(ctx, "failed http server", "error", err.Error())
		}
	})
	go app.safeRun(ctx, "scheduler", func() { app.scheduler.Start(ctx) })
	go app.safeRun(ctx, "cache invalidation", func() {
		if err := app.cache.Listen(ctx); err != nil {
			app.log.Error(ctx, "cache invalidation listener", "error", err.Error())
		}
	})
	go app.safeRun(ctx, "Kafka consumer", func() {
		if err := app.messaging.GetKafkaConsumer().Consume(ctx); err != nil {
			app.log.Error(ctx, "failed Kafka consumer", "error", err.Error())
		}
	})
}

// Stop gracefully shuts down the application's core services.
func (app *App) Stop(ctx context.Context) {
	app.log.Warn(ctx, "stopping application")

	// jobs may still use the stores closed below
	if app.scheduler != nil {
		if err := app.scheduler.Stop(); err != nil {
			app.log.Error(ctx, "stop scheduler", "error", err.Error())
		}
	}

	if app.db != nil {
		if err := app.db.CloseAll(ctx); err != nil {
			app.log.Error(ctx, "close databases", "error", err.Error())
		}
	}

	if app.cache != nil {
		app.cache.Close()
	}

	if app.messaging != nil {
		if err := app.messaging.Close(); err != nil {
			app.log.Error(ctx, "close messaging", "error", err.Error())
		}
	}

	if app.httpServer != nil {
		if err := app.httpServer.Stop(ctx); err != nil {
			app.log.Error(ctx, "stop http server", "error", err.Error())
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

	app.log.Warn(ctx, "start graceful shutdown")

	app.Stop(ctx)

	app.log.Info(ctx, "finish graceful shutdown")

	close(done)
}

// safeRun wraps a function to recover from panic and log it
func (app *App) safeRun(ctx context.Context, component string, fn func()) {
	msg := fmt.Sprintf("%s panic recovered", component)
	defer app.Done()
	defer func() {
		if r := recover(); r != nil {
			app.log.Error(ctx,
				"Panic recovered",
				"message", msg,
				"recover", r,
				"stack", string(debug.Stack()))
		}
	}()
	fn()
}
