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
	c.collector.Metrics().System.IncActiveConnections()
}

func (c *DiagnosticsMetricCollector) ActiveConnectionsDec() {
	c.collector.Metrics().System.DecActiveConnections()
}

func (c *DiagnosticsMetricCollector) TrackRequest(method, path, status string, start time.Time) {
	duration := time.Since(start)

	c.collector.Metrics().HTTP.IncRequestsTotal(method, path, status)
	c.collector.Metrics().HTTP.ObserveRequestDuration(method, path, duration)
}

func (c *DiagnosticsMetricCollector) HttpHandler() http.Handler {
	return c.collector.HttpHandler()
}

var _ diagnostics.DrivenMetricCollector = (*DiagnosticsMetricCollector)(nil)
