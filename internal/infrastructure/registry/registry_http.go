package registry

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/httpserver"
)

type HTTPServerRegistry struct {
	server  infrastructure.HTTPServer
	handler http.Handler
	cfg     *config.HTTPServerConfig
}

func NewHTTPServerRegistry(handler http.Handler, cfg *config.HTTPServerConfig) *HTTPServerRegistry {
	return &HTTPServerRegistry{
		server:  &httpserver.ServerHTTP{},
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
