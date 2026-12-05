package registry

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/metrics"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
)

type MetricsRegistry struct {
	collector   infrastructure.MetricsCollector
	httpHandler http.Handler
}

func NewMetricsRegistry(ctx context.Context) *MetricsRegistry {
	prom := metrics.NewPrometheus()

	hh := prom.HTTPHandler()

	logger.From(ctx).Info("Metrics registry initialized")

	return &MetricsRegistry{
		collector:   prom,
		httpHandler: hh,
	}
}

func (r *MetricsRegistry) HttpHandler() http.Handler {
	return r.httpHandler
}

func (r *MetricsRegistry) Metrics() *metrics.Metrics {
	return &r.collector.(*metrics.Prometheus).Metrics
}
