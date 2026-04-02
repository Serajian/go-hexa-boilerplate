package metrics

import (
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Collectors struct {
	ActiveConnections prometheus.Gauge
	RequestCounter    *prometheus.CounterVec
	UserInviteTotal   *prometheus.CounterVec
	RequestDuration   *prometheus.HistogramVec
	UserRegisterTotal prometheus.Counter
}

type Prometheus struct {
	registerer *prometheus.Registry
	Collectors Collectors
}

func (p *Prometheus) SetRegistry() {
	customRegistry := prometheus.NewRegistry()
	p.registerer = customRegistry
}

func (p *Prometheus) HttpHandler() http.Handler {
	return promhttp.HandlerFor(p.registerer, promhttp.HandlerOpts{})
}

func (p *Prometheus) RegisterCollectors() {
	p.setGauges()
	p.setCounters()
	p.setHistograms()

	p.registerer.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),

		p.Collectors.ActiveConnections,
		p.Collectors.RequestCounter,
		p.Collectors.RequestDuration,

		p.Collectors.UserRegisterTotal,
		p.Collectors.UserInviteTotal,
	)
}

var _ infrastructure.MetricsCollector = (*Prometheus)(nil)

func (p *Prometheus) setGauges() {
	activeConnections := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "app_active_connections",
		Help: "Number of currently active connections",
	})
	p.Collectors.ActiveConnections = activeConnections
}

func (p *Prometheus) setCounters() {
	requestCounter := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_http_requests_total",
			Help: "Total number of HTTP requests processed",
		},
		[]string{"method", "route", "status"},
	)
	p.Collectors.RequestCounter = requestCounter

	userInviteTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_user_invite_total",
			Help: "Total number of successful user invites",
		},
		[]string{"target"}, // email, phone_number
	)
	p.Collectors.UserInviteTotal = userInviteTotal

	userRegisterTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_user_register_total",
		Help: "Total number of successful user register",
	})
	p.Collectors.UserRegisterTotal = userRegisterTotal
}

func (p *Prometheus) setHistograms() {
	requestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"method", "route"},
	)
	p.Collectors.RequestDuration = requestDuration
}
