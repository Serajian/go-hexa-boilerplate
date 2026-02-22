package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"boilerplate/bootstrap"
	"boilerplate/config"
	"boilerplate/pkg/logger"
	"boilerplate/pkg/traceid"
)

func main() {
	ctxRaw := context.Background()

	traceID := traceid.Generate()

	ctxWithValue := traceid.Set(ctxRaw, traceID)

	ctx, cancel := context.WithCancel(ctxWithValue)
	defer cancel()

	logger.Init(logger.Config{
		Level:            config.Get().App.LogLevel(),
		CallerSkipFrames: config.Get().App.LogCallerSkip(),
		TraceIDGetter:    func(ctx context.Context) string { return traceid.Get(ctx) },
	})
	logger.From(ctx).Info("init logger")

	logger.From(ctx).Info("main")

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
