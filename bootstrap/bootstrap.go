package bootstrap

import (
	"boilerplate/config"
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"sync"

	"boilerplate/infrastructure/registry"
	"boilerplate/internal/adapters/driven"
	"boilerplate/internal/adapters/driven/db"
	"boilerplate/internal/adapters/driven/mq_driven"
	"boilerplate/internal/adapters/driving/http"
	"boilerplate/internal/adapters/driving/mq_driving"
	"boilerplate/internal/usecase"
	"boilerplate/pkg/logger"
	"boilerplate/pkg/scheduler"
)

// App encapsulates the application's core services.
type App struct {
	sync.WaitGroup
	driven     *driven.Driven
	uc         *usecase.Container
	db         *registry.DBRegistry
	httpServer *registry.HTTPServerRegistry
	mq         *registry.MQRegistry
	scheduler  *scheduler.Scheduler
}

// Initialize sets up the application's core services.
func Initialize(ctx context.Context) (*App, error) {
	var err error

	app := &App{}

	// 1) initialize databases
	dbRegistry, err := registry.NewDBRegistry(ctx)
	if err != nil {
		return nil, err
	}
	app.db = dbRegistry

	// 2) initialize message queue
	handler := mq_driving.NewConsumerHandler()
	mqRegistry, err := registry.NewMQRegistry(ctx, handler)
	if err != nil {
		return nil, err
	}
	app.mq = mqRegistry

	// 3) initialize adapters
	adapters := app.initDrivenAdapters(ctx)
	app.driven = adapters

	// 4) initialize use cases
	useCases := app.initUseCases(ctx)
	app.uc = useCases

	// 5) initialize httpserver server
	handlerHTTP := http.NewGinAdapter(app.uc)
	httpRegistry := registry.NewHTTPServerRegistry(handlerHTTP.Engin, config.HTTPServer())
	app.httpServer = httpRegistry

	// 6) initialize scheduler
	app.scheduler = scheduler.NewScheduler(ctx)

	logger.From(ctx).Info("finish initializing app")

	return app, err
}

func (app *App) initDrivenAdapters(ctx context.Context) *driven.Driven {
	kafkaProducerHC := mq_driven.NewKafkaProducerHealth(app.mq.GetKafkaProducer())
	postgresHC := db.NewPostgresHealth(app.db)
	redisHC := db.NewRedisHealth(app.db)
	kafka := mq_driven.NewKafkaProducer(app.mq)
	postgresGame := db.NewPostgresGame(app.db)

	logger.From(ctx).Info("driven adapters initialized")

	return &driven.Driven{
		KafkaProducerHC: kafkaProducerHC,
		PostgresHC:      postgresHC,
		RedisHC:         redisHC,
		Kafka:           kafka,
		PostgresGame:    postgresGame,
	}
}

func (app *App) initUseCases(ctx context.Context) *usecase.Container {
	ucHC := usecase.NewCheckHealth(
		app.driven.PostgresHC,
		app.driven.RedisHC,
		app.driven.KafkaProducerHC,
	)
	ucGame := usecase.NewGameAdmin(app.driven.PostgresGame)

	logger.From(ctx).Info("use cases initialized")

	return &usecase.Container{
		HC:   ucHC,
		Game: ucGame,
	}
}

// Start begins the application's core services.
func (app *App) Start(ctx context.Context) {
	logger.From(ctx).Info("starting application")

	app.Add(3)
	go app.safeRun(ctx, "httpserver", func() {
		if err := app.httpServer.Start(ctx); err != nil {
			logger.From(ctx).Error("start http server", "error", err.Error())
		}
	})
	go app.safeRun(ctx, "scheduler", func() { app.scheduler.Start(ctx) })
	go app.safeRun(ctx, "Kafka consumer", func() {
		if err := app.mq.GetKafkaConsumer().Consume(ctx); err != nil {
			logger.From(ctx).Fatal("start Kafka consumer", "error", err.Error())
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

	if app.mq != nil {
		if err := app.mq.Close(); err != nil {
			logger.From(ctx).Error("close mq", "error", err.Error())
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
