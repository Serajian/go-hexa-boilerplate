package infrastructure

import "net/http"

type MetricsCollector interface {
	SetRegistry()
	HttpHandler() http.Handler
	RegisterCollectors()
}
