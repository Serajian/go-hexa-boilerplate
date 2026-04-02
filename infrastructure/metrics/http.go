package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type HTTPMetrics struct {
	requestsTotal   *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
}

func newHTTPMetrics() (HTTPMetrics, []prometheus.Collector) {
	requestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_http_requests_total",
			Help: "Total number of HTTP requests processed.",
		},
		[]string{"method", "route", "status"},
	)

	requestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"method", "route"},
	)

	metrics := HTTPMetrics{
		requestsTotal:   requestsTotal,
		requestDuration: requestDuration,
	}

	collectors := []prometheus.Collector{
		requestsTotal,
		requestDuration,
	}

	return metrics, collectors
}

func (m *HTTPMetrics) IncRequestsTotal(method, route, status string) {
	m.requestsTotal.WithLabelValues(method, route, status).Inc()
}

func (m *HTTPMetrics) ObserveRequestDuration(method, route string, d time.Duration) {
	m.requestDuration.WithLabelValues(method, route).Observe(d.Seconds())
}
