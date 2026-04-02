package registry

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure/metrics"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
)

type MetricsRegistry struct {
	collector   infrastructure.MetricsCollector
	httpHandler http.Handler
}

func NewMetricsRegistry(ctx context.Context) *MetricsRegistry {
	c := &metrics.Prometheus{}

	c.SetRegistry()

	c.RegisterCollectors()

	hh := c.HttpHandler()

	logger.From(ctx).Info("Metrics registry initialized")

	return &MetricsRegistry{
		collector:   c,
		httpHandler: hh,
	}
}

func (r *MetricsRegistry) HttpHandler() http.Handler {
	return r.httpHandler
}

func (r *MetricsRegistry) Collection() *metrics.Collectors {
	return &r.collector.(*metrics.Prometheus).Collectors
}
