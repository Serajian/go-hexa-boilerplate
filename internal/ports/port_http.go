package ports

import (
	"boilerplate/config"
	"context"
	"net/http"
)

type HTTPServer interface {
	Start(ctx context.Context, handler http.Handler, cfg *config.HTTPServerConfig) error
	Stop(ctx context.Context, cfg *config.HTTPServerConfig) error
}
