package bootstrap

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"sync"

	"boilerplate/internal/adapters/driven/mq_driven"
	"boilerplate/internal/adapters/driving/mq_driving"

	"boilerplate/internal/adapters/driven"
	"boilerplate/internal/adapters/driven/db"
	"boilerplate/internal/usecase"

	"boilerplate/internal/adapters/driving/http"

	"boilerplate/config"
	"boilerplate/infrastructure/registry"
	"boilerplate/pkg/logger"
	"boilerplate/pkg/scheduler"
	"boilerplate/pkg/workerpool"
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
	workerPool *workerpool.WorkerPool
}

// Initialize sets up the application's core services.
func Initialize(ctx context.Context) (*App, error) {
	var err error
	traceID := config.GetTraceID(ctx)
	log := logger.New()

	app := &App{}

	// 1) initialize databases
	dbRegistry, err := registry.NewDBRegistry(ctx)
	if err != nil {
		return nil, err
	}
	log.Info(&logger.Log{
		Event:   "initialize database",
		TraceID: traceID,
	})
	app.db = dbRegistry

	// 2) initialize message queue
	handler := mq_driving.NewConsumerHandler()
	mqRegistry, err := registry.NewMQRegistry(ctx, handler)
	if err != nil {
		return nil, err
	}
	log.Info(&logger.Log{
		Event:   "initialize mq",
		TraceID: traceID,
	})
	app.mq = mqRegistry

	// 3) initialize adapters
	adapters := app.initAdapters()
	app.driven = adapters
	log.Info(&logger.Log{
		Event:   "initialize adapters",
		TraceID: traceID,
	})

	// 4) initialize use cases
	useCases := app.initUseCases()
	app.uc = useCases
	log.Info(&logger.Log{
		Event:   "initialize use cases",
		TraceID: traceID,
	})

	// 5) initialize httpserver server
	handlerHTTP := http.NewGinAdapter(app.uc)
	httpRegistry := registry.NewHTTPServerRegistry(handlerHTTP.Engin)
	app.httpServer = httpRegistry
	log.Info(&logger.Log{
		Event:   "initialize http server",
		TraceID: traceID,
	})

	// 6) initialize scheduler
	app.scheduler = scheduler.NewScheduler(ctx)
	log.Info(&logger.Log{
		Event:   "initialize scheduler",
		TraceID: traceID,
	})

	// 7) initialize worker pool
	app.workerPool = workerpool.NewWorkerPool(config.Get().WorkerPoolConfig)
	log.Info(&logger.Log{
		Event:   "initialize worker pool",
		TraceID: traceID,
	})

	log.Info(&logger.Log{
		Event:   "finish initializing app",
		TraceID: traceID,
	})

	return app, err
}

func (app *App) initAdapters() *driven.Driven {
	kafkaProducerHC := mq_driven.NewKafkaProducerHealth(app.mq.GetKafkaProducer())
	postgresHC := db.NewPostgresHealth(app.db)
	redisHC := db.NewRedisHealth(app.db)
	kafka := mq_driven.NewKafkaProducer(app.mq)
	postgresGame := db.NewPostgresGame(app.db)

	return &driven.Driven{
		KafkaProducerHC: kafkaProducerHC,
		PostgresHC:      postgresHC,
		RedisHC:         redisHC,
		Kafka:           kafka,
		PostgresGame:    postgresGame,
	}
}

func (app *App) initUseCases() *usecase.Container {
	ucHC := usecase.NewCheckHealth(
		app.driven.PostgresHC,
		app.driven.RedisHC,
		app.driven.KafkaProducerHC,
	)
	ucGame := usecase.NewGameAdmin(app.driven.PostgresGame)
	return &usecase.Container{
		HC:   ucHC,
		Game: ucGame,
	}
}

// Start begins the application's core services.
func (app *App) Start(ctx context.Context) {
	traceID := config.GetTraceID(ctx)
	logger.GetLogger().Info(&logger.Log{
		Event:   "start app",
		TraceID: traceID,
	})

	app.Add(4)
	go app.safeRun("httpserver server", traceID, func() {
		if err := app.httpServer.Start(ctx); err != nil {
			logger.GetLogger().Error(&logger.Log{
				Event:      "start app",
				Error:      err,
				TraceID:    traceID,
				Additional: map[string]interface{}{"msg": "failed to start httpserver server"},
			})
		}
	})
	go app.safeRun("scheduler", traceID, func() { app.scheduler.Start(ctx) })
	go app.safeRun("worker pool", traceID, func() { app.workerPool.Start(ctx) })
	go app.safeRun("kafka consumer", traceID, func() {
		if err := app.mq.GetKafkaConsumer().Consume(ctx); err != nil {
			logger.GetLogger().Error(&logger.Log{
				Event:      "start kafka consumer",
				Error:      err,
				TraceID:    traceID,
				Additional: map[string]interface{}{"msg": "failed to start kafka consumer"},
			})
		}
	})
}

// Stop gracefully shuts down the application's core services.
func (app *App) Stop(ctx context.Context) {
	traceID := config.GetTraceID(ctx)
	logger.GetLogger().Warn(&logger.Log{
		Event:      "stop app",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})

	if app.db != nil {
		if err := app.db.CloseAll(ctx); err != nil {
			logger.GetLogger().Error(&logger.Log{
				Event:      "stop app",
				Error:      err,
				TraceID:    traceID,
				Additional: map[string]interface{}{"msg": "failed to close database"},
			})
		}
	}

	if app.httpServer != nil {
		if err := app.httpServer.Stop(ctx); err != nil {
			logger.GetLogger().Error(&logger.Log{
				Event:      "stop app",
				Error:      err,
				TraceID:    traceID,
				Additional: map[string]interface{}{"msg": "failed to stop httpserver server"},
			})
		}
	}

	if app.mq != nil {
		if err := app.mq.Close(); err != nil {
			logger.GetLogger().Error(&logger.Log{
				Event:      "stop app",
				Error:      err,
				TraceID:    traceID,
				Additional: map[string]interface{}{"msg": "failed to close mq"},
			})
		}
	}

	if app.scheduler != nil {
		app.scheduler.Stop()
	}
	if app.workerPool != nil {
		app.workerPool.Stop(ctx)
	}
}

// GracefulShutdown handles the graceful shutdown of the application.
// It waits for an OS signal, stops the application services, and signals completion.
func (app *App) GracefulShutdown(
	ctx context.Context,
	quitSignal <-chan os.Signal,
	done chan<- bool,
) {
	traceID := config.GetTraceID(ctx)

	// wait for os signals
	<-quitSignal

	logger.GetLogger().Warn(&logger.Log{
		Event:      "start graceful shutdown",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})

	app.Stop(ctx)

	logger.GetLogger().Info(&logger.Log{
		Event:      "end graceful shutdown",
		Error:      nil,
		TraceID:    traceID,
		Additional: map[string]interface{}{"msg": "gracefully shutdown complete"},
	})

	close(done)
}

// safeRun wraps a function to recover from panic and log it
func (app *App) safeRun(component, traceID string, fn func()) {
	msg := fmt.Sprintf("%s panic recovered", component)
	defer app.Done()
	defer func() {
		if r := recover(); r != nil {
			logger.GetLogger().Error(&logger.Log{
				Event:   "start app",
				Error:   fmt.Errorf("%v", r),
				TraceID: traceID,
				Additional: map[string]interface{}{
					"stack": string(debug.Stack()),
					"msg":   msg,
				},
			})
		}
	}()
	fn()
}
