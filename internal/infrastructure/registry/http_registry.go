package registry

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/httpserver"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

type HTTPServerRegistry struct {
	server *httpserver.ServerHTTP
}

func NewHTTPServerRegistry(
	handler http.Handler,
	cfg config.HTTPServerConfig,
	log *logger.Logger,
	quiet []string,
) *HTTPServerRegistry {
	return &HTTPServerRegistry{server: httpserver.New(handler, cfg, log, quiet)}
}

func (s *HTTPServerRegistry) Start(ctx context.Context) error { return s.server.Start(ctx) }

func (s *HTTPServerRegistry) Stop(ctx context.Context) error { return s.server.Stop(ctx) }
