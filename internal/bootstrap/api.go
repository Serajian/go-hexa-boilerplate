package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/httpserver"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/auth"
)

// API runs the program that answers HTTP, until it is told to stop. It returns
// the exit code.
func API() int {
	return start("api", runAPI)
}

func runAPI(ctx context.Context, cfg *config.Config, log *logger.Logger) error {
	// it sends messages and reads none
	producers := slices.DeleteFunc(slices.Clone(cfg.MQ), func(c config.MQConfig) bool {
		return c.Type() == "consumer"
	})
	noTopics := func() []string { return nil }
	app, err := initialize(ctx, cfg, producers, noTopics, log)
	if err != nil {
		return err
	}
	server, err := app.initHTTP(ctx)
	if err != nil {
		return errors.Join(err, app.close(ctx))
	}
	return app.run(ctx, component{
		name: "http server",
		run:  server.Start,
		stop: func(ctx context.Context) error { return app.stopHTTP(ctx, server) },
	})
}

// initHTTP builds the HTTP server, with the routes on it.
func (app *App) initHTTP(ctx context.Context) (*registry.HTTPServerRegistry, error) {
	// create the first admin, or nobody could log in
	admin := auth.EnsureAdminInput(app.cfg.FirstAdmin)
	if err := app.driving.Auth.EnsureAdmin(ctx, admin); err != nil {
		return nil, fmt.Errorf("first admin: %w", err)
	}

	pages, err := httpserver.Templates()
	if err != nil {
		return nil, err
	}
	opts := http.Options{
		Pages:          pages,
		Metrics:        app.metrics.Handler(),
		TrustedProxies: app.cfg.HTTPServer.TrustedProxies,
	}
	if !app.cfg.App.Stage.IsProd() {
		opts.Docs = httpserver.Docs(app.cfg.App.AdminToken)
	}
	router := httpserver.NewRouter()
	http.Register(router, app.driving, opts)
	return registry.NewHTTPServerRegistry(router, app.cfg.HTTPServer, app.log, http.Probes), nil
}

// stopHTTP takes the app out of service before it closes the server:
// readiness answers 503 from now on, and the server keeps serving for the
// drain period, so a load balancer stops routing here while requests already
// on their way still land.
func (app *App) stopHTTP(ctx context.Context, server *registry.HTTPServerRegistry) error {
	app.driving.Health.Drain()
	select {
	case <-time.After(app.cfg.HTTPServer.ShutdownDrain):
	case <-ctx.Done():
	}
	return server.Stop(ctx)
}
