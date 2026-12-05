package metrics

import (
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Prometheus struct {
	registry *prometheus.Registry
	Metrics  Metrics
}

type Metrics struct {
	System SystemMetrics
	HTTP   HTTPMetrics
	Auth   AuthMetrics
}

var _ infrastructure.MetricsCollector = (*Prometheus)(nil)

func NewPrometheus() *Prometheus {
	registry := prometheus.NewRegistry()

	systemMetrics, systemCollectors := newSystemMetrics()
	httpMetrics, httpCollectors := newHTTPMetrics()
	authMetrics, authCollectors := newAuthMetrics()

	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	registry.MustRegister(systemCollectors...)
	registry.MustRegister(httpCollectors...)
	registry.MustRegister(authCollectors...)

	return &Prometheus{
		registry: registry,
		Metrics: Metrics{
			System: systemMetrics,
			HTTP:   httpMetrics,
			Auth:   authMetrics,
		},
	}
}

func (p *Prometheus) HTTPHandler() http.Handler {
	return promhttp.HandlerFor(p.registry, promhttp.HandlerOpts{})
}
