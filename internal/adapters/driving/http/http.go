// Package http is the driving HTTP adapter. It speaks net/http only: it
// registers its routes, each behind its middleware, on the router
// infrastructure built, and its handlers call use cases.
package http

import (
	"io"
	"net/http"
	"net/netip"
	"strings"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/middleware"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/system"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/v1/api"
)

// router is what Register needs from the router infrastructure built.
// Patterns are "METHOD /path", with {name} wildcards read by r.PathValue.
type router interface {
	Handle(pattern string, handler http.Handler)
	// Handler returns the pattern that takes r.
	Handler(r *http.Request) (h http.Handler, pattern string)
}

// Options are what the HTTP layer gets from infrastructure and the configuration
// besides the router; bootstrap fills them.
type Options struct {
	Docs    http.Handler // serves Swagger under /api/swagger/; nil turns it off
	Metrics http.Handler // serves the metrics at /api/metrics; nil turns it off
	Pages   interface {  // the HTML templates of the web pages
		ExecuteTemplate(w io.Writer, name string, data any) error
	}
	TrustedProxies []netip.Prefix // the networks of the proxies in front of the app
}

// Probes are the paths of the probes. A load balancer asks them every few
// seconds, so bootstrap has the server's access log leave them out while their
// answer does not change.
var Probes = []string{"/api/startupz", "/api/healthz", "/api/readyz"}

// Register mounts every route on r. Call it before the server starts.
func Register(r router, usecases *driving.Container, opts Options) {
	// probe is what the probes get. Their 503 is an answer, not a failure of
	// the app, so they go without FailureLog, and without the Recover it needs:
	// RecoverAndReport reports a panic in one itself.
	probe := []middleware.Middleware{
		middleware.RecoverAndReport(usecases.Monitoring), // first: wraps everything
		middleware.RequestTime(),
		middleware.MetricsHTTP(usecases.Monitoring),
		middleware.TraceID(usecases.Tracing),
	}
	base := append(
		probe[:len(probe):len(probe)],
		middleware.FailureLog(usecases.Monitoring),
		middleware.Recover(), // last: a panic becomes a 500 the middleware above reports and counts
	)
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
	system.NewBoilerplateHandler(usecases.Health).RegisterRoutes(group("/api", probe))

	v1 := append(
		base[:len(base):len(base)],
		middleware.RateLimit(usecases.RateLimit, opts.TrustedProxies),
	)
	api.NewAuthHandler(usecases.Auth).RegisterRoutes(group("/api/v1/auth", v1))

	admin := append(v1[:len(v1):len(v1)], middleware.AdminOnly(usecases.Auth))
	api.NewGameAdminHandler(usecases.GameAdmin).RegisterRoutes(group("/api/v1/admin/game", admin))

	r.Handle(catchAll, chain(noRoute(r), base))
}

// catchAll is the pattern that takes every request no route takes.
const catchAll = "/"

// noRoute answers a request no route of r takes: 405, with the methods it could
// have used, when a route takes its URL, and 404 otherwise.
func noRoute(r router) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		allowed := methodsOf(r, req)
		if len(allowed) == 0 {
			httpres.Err(w, req, errRouteNotFound)
			return
		}
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		httpres.Err(w, req, errMethodNotAllowed)
	}
}

// methodsOf returns the methods the routes of r take at the URL of req.
func methodsOf(r router, req *http.Request) []string {
	var methods []string
	probe := req.WithContext(req.Context()) // a copy: req keeps its own method
	for _, method := range []string{
		http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions,
	} {
		probe.Method = method
		if _, pattern := r.Handler(probe); pattern != catchAll {
			methods = append(methods, method)
		}
	}
	return methods
}

// chain wraps h in mws, the first one outermost.
func chain(h http.Handler, mws []middleware.Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
