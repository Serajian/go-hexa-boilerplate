package bootstrap

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// start is how every program in cmd begins: it reads the config, builds the
// logger and calls run, whose ctx ends when the process is told to stop. It
// returns the exit code for main to end the process with; nothing else ends
// it, so every deferred cleanup runs first.
func start(
	program string,
	run func(ctx context.Context, cfg *config.Config, log *logger.Logger) error,
) int {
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
		appCfg.Name+"_"+program,
		"name", appCfg.Name,
		"is_master", appCfg.IsMaster,
		"stage", appCfg.Stage,
	)

	if err := run(ctx, cfg, log); err != nil {
		log.Error(ctx, program+" stopped with errors", "error", err.Error())
		return 1
	}
	return 0
}
