package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/bootstrap"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/traceid"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
)

// @title BOILER API
// @version 1.0
// @description BOILER API documentation
// @BasePath /api
func main() {
	// Pin process clock to UTC so times round-trip cleanly through no-tz TIMESTAMP columns.
	time.Local = time.UTC

	ctxRoot := context.Background()

	// Generate Main TraceID for APP
	traceID := traceid.Generate()

	// Bootstrap the application context
	ctxWithValue := traceid.Set(ctxRoot, traceID)

	ctx, cancel := context.WithCancel(ctxWithValue)
	defer cancel()

	appCfg := config.App()

	logger.Init(logger.Config{
		Level:            appCfg.LogLevel,
		CallerSkipFrames: config.App().LogCallerSkip,
		TraceIDGetter:    func(ctx context.Context) string { return traceid.Get(ctx) },
		Local:            appCfg.Stage.IsLocal(),
	})

	logger.From(ctxRoot).Info(
		"init logger",
		"log_level", appCfg.LogLevel,
		"log_caller_skip", appCfg.LogCallerSkip,
	)

	logger.From(ctx).Info(
		appCfg.Name+"_main",
		"name", appCfg.Name,
		"is_master", appCfg.IsMaster,
		"debug", appCfg.Debug,
		"stage", appCfg.Stage,
	)

	// Initialize the bootstrap struct
	appInstance, err := bootstrap.Initialize(ctx)
	if err != nil {
		logger.From(ctx).Fatal("bootstrap initialize", "error", err.Error())
		os.Exit(1)
	}

	// Setup signal handling
	signals := make(chan os.Signal, 1)
	done := make(chan bool, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	// Handle graceful shutdown
	go appInstance.GracefulShutdown(ctx, signals, done)

	// Start application
	appInstance.Start(ctx)

	// Wait until GracefulShutdown tells us we're done
	<-done

	// Cleanup context
	cancel()

	// Wait for background routines to finish
	appInstance.Wait()
}
