package collector

import (
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/metrics"

	"github.com/prometheus/client_golang/prometheus"
)

// BoilerplateMetricCollector records the app domain's metrics: open
// connections and served HTTP requests.
type BoilerplateMetricCollector struct {
	registry          *metrics.Registry
	activeConnections prometheus.Gauge
	requestsTotal     *prometheus.CounterVec
	requestDuration   *prometheus.HistogramVec
}

// NewBoilerplateMetricCollector defines the app domain's metrics on r.
func NewBoilerplateMetricCollector(r *metrics.Registry) *BoilerplateMetricCollector {
	return &BoilerplateMetricCollector{
		registry: r,
		activeConnections: r.MustGauge(
			"app_active_connections", "Current number of active connections.",
		).WithLabelValues(),
		requestsTotal: r.MustCounter(
			"app_http_requests_total", "Total number of HTTP requests processed.",
			"method", "route", "status",
		),
		requestDuration: r.MustHistogram(
			"app_http_request_duration_seconds", "HTTP request duration in seconds.",
			httpDurationBuckets, "method", "route",
		),
	}
}

func (c *BoilerplateMetricCollector) ActiveConnectionsInc() { c.activeConnections.Inc() }

func (c *BoilerplateMetricCollector) ActiveConnectionsDec() { c.activeConnections.Dec() }

func (c *BoilerplateMetricCollector) TrackRequest(method, path, status string, start time.Time) {
	c.requestsTotal.WithLabelValues(method, path, status).Inc()
	c.requestDuration.WithLabelValues(method, path).Observe(time.Since(start).Seconds())
}

func (c *BoilerplateMetricCollector) HttpHandler() http.Handler { return c.registry.Handler() }

var _ boilerplate.DrivenMetricCollector = (*BoilerplateMetricCollector)(nil)
