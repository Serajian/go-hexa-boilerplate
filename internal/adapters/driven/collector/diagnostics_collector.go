package collector

import (
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure/registry"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/diagnostics"
)

type DiagnosticsMetricCollector struct {
	collector *registry.MetricsRegistry
}

func NewDiagnosticsMetricCollector(c *registry.MetricsRegistry) *DiagnosticsMetricCollector {
	return &DiagnosticsMetricCollector{collector: c}
}

func (c *DiagnosticsMetricCollector) ActiveConnectionsInc() {
	c.collector.Collection().ActiveConnections.Inc()
}

func (c *DiagnosticsMetricCollector) ActiveConnectionsDec() {
	c.collector.Collection().ActiveConnections.Dec()
}

func (c *DiagnosticsMetricCollector) TrackRequest(method, path, status string, start time.Time) {
	duration := time.Since(start).Seconds()

	c.collector.Collection().RequestCounter.WithLabelValues(method, path, status).Inc()
	c.collector.Collection().RequestDuration.WithLabelValues(method, path).Observe(duration)
}

func (c *DiagnosticsMetricCollector) HttpHandler() http.Handler {
	return c.collector.HttpHandler()
}

var _ diagnostics.DrivenMetricCollector = (*DiagnosticsMetricCollector)(nil)
