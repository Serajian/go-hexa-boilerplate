package httpserver

import (
	"math"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// accessLog logs one line per request: method, raw path, status, duration and
// the trace id the response carries (the trace id middleware runs inside, so
// the request's context does not have it yet). A quiet path, such as a probe
// a load balancer asks every few seconds, is logged only when its status
// differs from the one before: its first request, and each change after it.
func accessLog(log *logger.Logger, quiet []string, next http.Handler) http.Handler {
	last := make(map[string]*atomic.Int64, len(quiet)) // only read while serving: no lock
	for _, path := range quiet {
		last[path] = new(atomic.Int64)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)

		status := int64(sw.status)
		if l, ok := last[r.URL.Path]; ok && l.Swap(status) == status {
			return // the same answer as the last request of this path
		}

		ms := float64(time.Since(start)) / float64(time.Millisecond)
		keyVals := []any{
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration_ms", math.Round(ms*1000) / 1000,
		}
		if id := w.Header().Get(traceid.HTTPHeader); id != "" {
			keyVals = append(keyVals, "trace_id", id)
		}
		log.Info(r.Context(), "http request", keyVals...)
	})
}

// statusWriter remembers the status the handler wrote.
type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wrote {
		w.status, w.wrote = code, true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	w.wrote = true
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach Flush and the like underneath.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
