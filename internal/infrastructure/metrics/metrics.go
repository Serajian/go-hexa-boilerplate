// Package metrics is the tool for Prometheus metrics. It knows no metric of its
// own: each domain states what it counts in its DrivenMetricCollector port, and
// the driven collector adapter of that domain defines the metrics here.
package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Registry holds the app's metrics and serves them.
type Registry struct {
	reg *prometheus.Registry
}

// New returns a Registry that already carries the Go runtime and process metrics.
func New() *Registry {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	return &Registry{reg: reg}
}

// Handler serves every registered metric in the Prometheus text format.
func (r *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(r.reg, promhttp.HandlerOpts{})
}

// The Must constructors register a metric and return it. They panic on an
// invalid or duplicate name: metrics are defined from literals at start-up, so
// that is a programming error.

// MustCounter registers a counter with the given label names.
func (r *Registry) MustCounter(name, help string, labels ...string) *prometheus.CounterVec {
	c := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)
	r.reg.MustRegister(c)
	return c
}

// MustGauge registers a gauge with the given label names.
func (r *Registry) MustGauge(name, help string, labels ...string) *prometheus.GaugeVec {
	g := prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: name, Help: help}, labels)
	r.reg.MustRegister(g)
	return g
}

// MustHistogram registers a histogram with the given buckets and label names.
func (r *Registry) MustHistogram(
	name, help string,
	buckets []float64,
	labels ...string,
) *prometheus.HistogramVec {
	h := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{Name: name, Help: help, Buckets: buckets},
		labels,
	)
	r.reg.MustRegister(h)
	return h
}
