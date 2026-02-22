package httpserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"boilerplate/config"
	"boilerplate/identifiers"
	"boilerplate/internal/ports"
	"boilerplate/pkg/logger"
)

type ServerHTTP struct {
	server *http.Server
}

// Start start httpserver server in blocking mode
func (s *ServerHTTP) Start(ctx context.Context, handler http.Handler) error {
	httpServer := config.Get().HTTPServer

	server := &http.Server{
		Addr:         httpServer.GetAddress(),
		Handler:      handler,
		ReadTimeout:  httpServer.GetTimeout(identifiers.HttpServerTimeoutReadKey),
		WriteTimeout: httpServer.GetTimeout(identifiers.HttpServerTimeoutWriteKey),
		IdleTimeout:  httpServer.GetTimeout(identifiers.HttpServerTimeoutIdleKey),
	}

	s.server = server

	logger.From(ctx).Info("http server started", "address", httpServer.GetAddress())

	return server.ListenAndServe()
}

// Stop handles the httpserver server in graceful shutdown
func (s *ServerHTTP) Stop(ctx context.Context) error {
	logger.From(ctx).Warn("stop http server")

	ctxTimeout, cancel := context.WithTimeout(
		ctx,
		config.Get().HTTPServer.GetTimeout(identifiers.HttpServerTimeoutShutdownKey)*time.Second,
	)
	defer cancel()

	s.server.SetKeepAlivesEnabled(false)

	if err := s.server.Shutdown(ctxTimeout); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

var _ ports.HTTPServer = (*ServerHTTP)(nil)
