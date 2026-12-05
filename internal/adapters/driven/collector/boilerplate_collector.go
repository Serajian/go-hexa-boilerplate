package collector

import (
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

type BoilerplateMetricCollector struct {
	collector *registry.MetricsRegistry
}

func NewBoilerplateMetricCollector(c *registry.MetricsRegistry) *BoilerplateMetricCollector {
	return &BoilerplateMetricCollector{collector: c}
}

func (c *BoilerplateMetricCollector) ActiveConnectionsInc() {
	c.collector.Metrics().System.IncActiveConnections()
}

func (c *BoilerplateMetricCollector) ActiveConnectionsDec() {
	c.collector.Metrics().System.DecActiveConnections()
}

func (c *BoilerplateMetricCollector) TrackRequest(method, path, status string, start time.Time) {
	duration := time.Since(start)

	c.collector.Metrics().HTTP.IncRequestsTotal(method, path, status)
	c.collector.Metrics().HTTP.ObserveRequestDuration(method, path, duration)
}

func (c *BoilerplateMetricCollector) HttpHandler() http.Handler {
	return c.collector.HttpHandler()
}

var _ boilerplate.DrivenMetricCollector = (*BoilerplateMetricCollector)(nil)
