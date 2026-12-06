package httpserver

import (
	"math"
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// accessLog logs one line per request: method, raw path, status, duration and
// the trace id the response carries (the trace id middleware runs inside, so
// the request's context does not have it yet).
func accessLog(log *logger.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)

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
