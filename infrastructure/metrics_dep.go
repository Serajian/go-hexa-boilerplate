package infrastructure

import "net/http"

type MetricsCollector interface {
	HTTPHandler() http.Handler
}
