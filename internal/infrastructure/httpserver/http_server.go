package httpserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

type ServerHTTP struct {
	Log    *logger.Logger
	server *http.Server
}

// Start start httpserver server in blocking mode
func (s *ServerHTTP) Start(
	ctx context.Context,
	handler http.Handler,
	cfg *config.HTTPServerConfig,
) error {
	server := &http.Server{
		Addr:         cfg.Address(),
		Handler:      accessLog(s.Log, handler),
		ReadTimeout:  cfg.ReadTimeout(),
		WriteTimeout: cfg.WriteTimeout(),
		IdleTimeout:  cfg.IdleTimeout(),
	}

	s.server = server

	s.Log.Info(ctx, "http server started", "address", cfg.Address())

	return server.ListenAndServe()
}

// Stop handles the httpserver server in graceful shutdown
func (s *ServerHTTP) Stop(ctx context.Context, cfg *config.HTTPServerConfig) error {
	s.Log.Warn(ctx, "stop http server")

	ctxTimeout, cancel := context.WithTimeout(
		ctx,
		cfg.ShutdownTimeout()*time.Second,
	)
	defer cancel()

	s.server.SetKeepAlivesEnabled(false)

	if err := s.server.Shutdown(ctxTimeout); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
