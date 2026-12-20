package httpserver

import (
	"context"
	"errors"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

// ServerHTTP is built whole by New, so Stop may run before, during or after
// Start without racing it.
type ServerHTTP struct {
	log    *logger.Logger
	server *http.Server
}

// New serves handler; the paths in quiet are left out of the access log while
// their answer does not change.
func New(
	handler http.Handler,
	cfg config.HTTPServerConfig,
	log *logger.Logger,
	quiet []string,
) *ServerHTTP {
	return &ServerHTTP{
		log: log,
		server: &http.Server{
			Addr:         cfg.Address(),
			Handler:      accessLog(log, quiet, handler),
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
	}
}

// Start serves until Stop is called, then returns nil; any other end is an error.
func (s *ServerHTTP) Start(ctx context.Context) error {
	s.log.Info(ctx, "http server started", "address", s.server.Addr)
	if err := s.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Stop refuses new connections and waits for the requests in flight until ctx
// is done.
func (s *ServerHTTP) Stop(ctx context.Context) error {
	s.log.Warn(ctx, "stopping http server")
	return s.server.Shutdown(ctx)
}
