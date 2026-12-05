package registry

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/httpserver"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

type HTTPServerRegistry struct {
	server  *httpserver.ServerHTTP
	handler http.Handler
	cfg     *config.HTTPServerConfig
}

func NewHTTPServerRegistry(
	handler http.Handler,
	cfg *config.HTTPServerConfig,
	log *logger.Logger,
) *HTTPServerRegistry {
	return &HTTPServerRegistry{
		server:  &httpserver.ServerHTTP{Log: log},
		handler: handler,
		cfg:     cfg,
	}
}

func (s *HTTPServerRegistry) Start(ctx context.Context) error {
	return s.server.Start(ctx, s.handler, s.cfg)
}

func (s *HTTPServerRegistry) Stop(ctx context.Context) error {
	return s.server.Stop(ctx, s.cfg)
}
