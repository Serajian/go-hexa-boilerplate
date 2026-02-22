package ports

import (
	"context"
	"net/http"

	"boilerplate/config"
)

type HTTPServer interface {
	Start(ctx context.Context, handler http.Handler, cfg *config.HTTPServerConfig) error
	Stop(ctx context.Context, cfg *config.HTTPServerConfig) error
}
