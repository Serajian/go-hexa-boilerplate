package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type SystemMetrics struct {
	activeConnections prometheus.Gauge
}

func newSystemMetrics() (SystemMetrics, []prometheus.Collector) {
	activeConnections := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "app_active_connections",
		Help: "Current number of active connections.",
	})

	metrics := SystemMetrics{
		activeConnections: activeConnections,
	}

	collectors := []prometheus.Collector{
		activeConnections,
	}

	return metrics, collectors
}

func (m *SystemMetrics) IncActiveConnections() {
	m.activeConnections.Inc()
}

func (m *SystemMetrics) DecActiveConnections() {
	m.activeConnections.Dec()
}
