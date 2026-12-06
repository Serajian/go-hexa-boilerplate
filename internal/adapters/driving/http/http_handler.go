// Package http is the driving HTTP adapter. It speaks net/http only: it
// registers its routes, each behind its middleware, on the router
// infrastructure built, and its handlers call use cases.
package http

import (
	"io"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/middleware"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/system"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/v1/api"
)

// router is what Register needs from the router infrastructure built.
// Patterns are "METHOD /path", with {name} wildcards read by r.PathValue.
type router interface {
	Handle(pattern string, handler http.Handler)
}

// Options are what the HTTP layer gets from infrastructure besides the router;
// bootstrap fills them.
type Options struct {
	Docs    http.Handler // serves Swagger under /api/swagger/; nil turns it off
	Metrics http.Handler // serves the metrics at /api/metrics; nil turns it off
	Pages   interface {  // the HTML templates of the web pages
		ExecuteTemplate(w io.Writer, name string, data any) error
	}
}

// Register mounts every route on r. Call it before the server starts.
func Register(r router, usecases *driving.Container, opts Options) {
	base := []middleware.Middleware{
		middleware.RecoverAndReport(usecases.Monitoring), // first: wraps everything
		middleware.RequestTime(),
		middleware.MetricsHTTP(usecases.Monitoring),
		middleware.TraceID(usecases.Tracing),
		middleware.FailureLog(usecases.Monitoring),
		middleware.Recover(), // last: a panic becomes a 500 the middleware above reports and counts
	}
	group := func(prefix string, mws []middleware.Middleware) func(string, string, http.HandlerFunc) {
		return func(method, path string, h http.HandlerFunc) {
			r.Handle(method+" "+prefix+path, chain(h, mws))
		}
	}

	if opts.Docs != nil {
		r.Handle("GET /api/swagger/", chain(opts.Docs, base))
	}
	if opts.Metrics != nil {
		r.Handle("GET /api/metrics", chain(opts.Metrics, base))
	}

	public := group("/api", base)
	system.NewWebHandler(opts.Pages).RegisterRoutes(public)
	system.NewBoilerplateHandler(usecases.Health).RegisterRoutes(public)

	v1 := append(base[:len(base):len(base)], middleware.RateLimit(usecases.RateLimit))
	api.NewGameAdminHandler(usecases.GameAdmin).RegisterRoutes(group("/api/v1/admin/game", v1))
}

// chain wraps h in mws, the first one outermost.
func chain(h http.Handler, mws []middleware.Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
