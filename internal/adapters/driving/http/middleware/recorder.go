package middleware

import (
	"net/http"
	"strings"
)

// Middleware wraps a handler; Register chains them around every route.
type Middleware = func(http.Handler) http.Handler

// recorder is the response writer the middleware share for one request: it
// remembers the status written and the error httpres.Err answered with. The
// first middleware that needs it wraps the writer; the rest find it.
type recorder struct {
	http.ResponseWriter
	status  int
	written bool
	err     error
}

// record returns the request's recorder, wrapping w if no middleware has yet.
func record(w http.ResponseWriter) *recorder {
	if rec, ok := w.(*recorder); ok {
		return rec
	}
	return &recorder{ResponseWriter: w, status: http.StatusOK}
}

func (r *recorder) WriteHeader(code int) {
	if !r.written {
		r.status, r.written = code, true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(b []byte) (int, error) {
	r.written = true
	return r.ResponseWriter.Write(b)
}

// KeepError is how httpres.Err hands over the error it answered with.
func (r *recorder) KeepError(err error) { r.err = err }

// Unwrap lets http.ResponseController reach Flush and the like underneath.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// routeOf is the path of the route pattern the request matched ("GET
// /games/{id}" gives "/games/{id}"), or unmatchedRoute: a template, not the raw
// path, so ids in URLs do not each become a metric series. "/" is the pattern
// that takes what no route does; a home page is "GET /{$}".
func routeOf(r *http.Request) string {
	p := r.Pattern
	if p == "/" {
		return unmatchedRoute
	}
	if _, path, ok := strings.Cut(p, " "); ok {
		p = path
	}
	p = strings.TrimSuffix(p, "{$}")
	if p == "" {
		return unmatchedRoute
	}
	return p
}

// op names the request in reports: method and route.
func op(r *http.Request) string { return r.Method + " " + routeOf(r) }
