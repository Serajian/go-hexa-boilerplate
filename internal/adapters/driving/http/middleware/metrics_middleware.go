package middleware

import (
	"net/http"
	"strconv"
	"time"
)

// requestRecorder is what this middleware needs from the monitoring use case.
type requestRecorder interface {
	ConnectionOpened()
	ConnectionClosed()
	RequestServed(method, path, status string, start time.Time)
}

// MetricsHTTP counts the open connections and each request served, by method,
// route template and status.
func MetricsHTTP(m requestRecorder) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m.ConnectionOpened()
			defer m.ConnectionClosed()

			start := time.Now()
			rec := record(w)
			next.ServeHTTP(rec, r)

			m.RequestServed(methodOf(r), routeOf(r), strconv.Itoa(rec.status), start)
		})
	}
}

// methodOf is the method of the request, or otherMethod.
func methodOf(r *http.Request) string {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodOptions, http.MethodConnect, http.MethodTrace:
		return r.Method
	default:
		return otherMethod
	}
}
