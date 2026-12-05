package infrastructure

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
)

type HTTPServer interface {
	Start(ctx context.Context, handler http.Handler, cfg *config.HTTPServerConfig) error
	Stop(ctx context.Context, cfg *config.HTTPServerConfig) error
}
