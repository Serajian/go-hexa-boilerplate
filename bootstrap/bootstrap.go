package bootstrap

import (
	"boilerplate/config"
	"boilerplate/infrastructure/registry"
	"boilerplate/pkg/logger"
	"boilerplate/pkg/scheduler"
	"context"
	"net/http"
	"os"
	"sync"
)

// App encapsulates the application's core services.
type App struct {
	sync.WaitGroup
	db          *registry.DBRegistry
	HTTPHandler *http.Handler
	scheduler   *scheduler.Scheduler
}

func Initialize(ctx context.Context) (*App, error) {
	var err error
	traceID := config.GetTraceID(ctx)
	log := logger.New()

	app := &App{}

	dbRegistry, err := registry.NewDBRegistry(ctx)
	if err != nil {
		return nil, err
	}
	log.Info(&logger.Log{
		Event:      "db registry",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})

	app.db = dbRegistry
	// initialize scheduler
	app.scheduler = scheduler.NewScheduler(ctx)

	log.Info(&logger.Log{
		Event:      "initialize app",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})
	return app, err
}

func (app *App) Start(ctx context.Context) {}

func (app *App) Stop(ctx context.Context) {}

func (app *App) GracefulShutdown(ctx context.Context, quitSignal <-chan os.Signal, done chan<- bool) {
}
