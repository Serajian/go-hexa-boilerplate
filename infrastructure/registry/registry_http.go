package registry

import (
	"context"
	"net/http"

	"boilerplate/config"
	"boilerplate/infrastructure"
	"boilerplate/infrastructure/httpserver"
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
	if err := s.server.Start(ctx, s.handler, s.cfg); err != nil {
		return err
	}
	return nil
}

func (s *HTTPServerRegistry) Stop(ctx context.Context) error {
	if err := s.server.Stop(ctx, s.cfg); err != nil {
		return err
	}
	return nil
}
