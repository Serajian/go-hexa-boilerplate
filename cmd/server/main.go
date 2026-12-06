package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/bootstrap"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// @title BOILER API
// @version 1.0
// @description BOILER API documentation
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description "Bearer", a space, and the token that logging in gave
func main() {
	os.Exit(run())
}

// run returns the process exit code; it is the only place that decides the
// process ends, so every deferred cleanup runs first.
func run() int {
	// Pin process clock to UTC so times round-trip cleanly through no-tz TIMESTAMP columns.
	time.Local = time.UTC

	ctx, stop := signal.NotifyContext(
		traceid.Set(context.Background(), traceid.Generate()),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer stop()
	// after the first signal, a second one kills the process at once
	context.AfterFunc(ctx, stop)

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	appCfg := cfg.App

	log, err := logger.New(logger.Config{
		Level: appCfg.LogLevel,
		Local: appCfg.Stage.IsLocal(),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "init logger:", err)
		return 1
	}

	log.Info(ctx,
		appCfg.Name+"_main",
		"name", appCfg.Name,
		"is_master", appCfg.IsMaster,
		"stage", appCfg.Stage,
	)

	app, err := bootstrap.Initialize(ctx, cfg, log)
	if err != nil {
		log.Error(ctx, "bootstrap initialize", "error", err.Error())
		return 1
	}

	if err := app.Run(ctx); err != nil {
		log.Error(ctx, "application stopped with errors", "error", err.Error())
		return 1
	}
	return 0
}
