package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/auth"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/health"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/monitoring"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/ratelimit"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/tracing"
)

// spyRouter records the patterns and mounts them on a real ServeMux, which
// panics on a malformed or conflicting pattern.
type spyRouter struct {
	*http.ServeMux
	patterns []string
}

func (s *spyRouter) Handle(pattern string, h http.Handler) {
	s.patterns = append(s.patterns, pattern)
	s.ServeMux.Handle(pattern, h)
}

func TestRegisterMountsEveryRouteOnAServeMux(t *testing.T) {
	t.Parallel()
	r := &spyRouter{ServeMux: http.NewServeMux()}

	Register(r, &driving.Container{}, Options{
		Docs:    http.NotFoundHandler(),
		Metrics: http.NotFoundHandler(),
	})

	for _, want := range []string{
		"GET /api/swagger/",
		"GET /api/metrics",
		"GET /api/healthz",
		"GET /api/web/a",
		"POST /api/v1/auth/login",
		"POST /api/v1/admin/game",
		"GET /api/v1/admin/game",
		"GET /api/v1/admin/game/feed",
		"GET /api/v1/admin/game/{id}",
		"PATCH /api/v1/admin/game/{id}",
		"DELETE /api/v1/admin/game/{id}",
	} {
		if !slices.Contains(r.patterns, want) {
			t.Errorf("patterns %q lack %q", r.patterns, want)
		}
	}
}

func TestRegisterLeavesTheDocsAndMetricsOutWithoutAHandler(t *testing.T) {
	t.Parallel()
	r := &spyRouter{ServeMux: http.NewServeMux()}

	Register(r, &driving.Container{}, Options{})

	for _, off := range []string{"GET /api/swagger/", "GET /api/metrics"} {
		if slices.Contains(r.patterns, off) {
			t.Errorf("patterns %q mount %q, want it off", r.patterns, off)
		}
	}
}

// spyApp stands for the app domain; it records the requests counted and the
// failures reported.
type spyApp struct{ counted, failed []string }

func (s *spyApp) IncActiveConn() {}
func (s *spyApp) DecActiveConn() {}
func (s *spyApp) TrackReq(method, route, status string, _ time.Time) {
	s.counted = append(s.counted, method+" "+route+" "+status)
}

func (s *spyApp) ReportFailure(_ context.Context, op string, _ error) {
	s.failed = append(s.failed, op)
}

func (s *spyApp) StartTrace(ctx context.Context, _ string) (context.Context, string) {
	return ctx, "trace-1"
}

// answer is what a client gets: the response, and the parts of its envelope
// the tests look at.
type answer struct {
	*httptest.ResponseRecorder
	Metadata struct {
		TraceID string `json:"trace_id"`
	} `json:"metadata"`
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

// send has the app's routes, and /thing/{id} read with GET and deleted with
// DELETE, serve one request.
func send(method, path string) (answer, *spyApp) {
	app, mux := &spyApp{}, http.NewServeMux()
	ok := func(http.ResponseWriter, *http.Request) {}
	mux.HandleFunc("GET /thing/{id}", ok)
	mux.HandleFunc("DELETE /thing/{id}", ok)
	Register(mux, &driving.Container{
		Monitoring: monitoring.New(app),
		Tracing:    tracing.New(app),
	}, Options{})

	a := answer{ResponseRecorder: httptest.NewRecorder()}
	mux.ServeHTTP(a, httptest.NewRequest(method, path, nil))
	_ = json.Unmarshal(a.Body.Bytes(), &a) // a body that is not JSON leaves the parts empty
	return a, app
}

func TestAnUnknownURLIsAnswered404LikeAnyFailure(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/", "/nope", "/api/nope", "/api/v1/nope", "/thing/5/nope"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			got, app := send(http.MethodGet, path)

			if got.Code != http.StatusNotFound || got.Error.Code != "request.route_not_found" {
				t.Errorf("status %d body %q, want 404 request.route_not_found", got.Code, got.Body)
			}
			if got.Metadata.TraceID != "trace-1" {
				t.Errorf("trace id %q, want the one the request got", got.Metadata.TraceID)
			}
			if want := []string{"GET unmatched 404"}; !slices.Equal(app.counted, want) {
				t.Errorf("counted %q, want %q", app.counted, want)
			}
		})
	}
}

func TestAMethodNoRouteOfTheURLTakesIsAnswered405WithTheOnesTaken(t *testing.T) {
	t.Parallel()
	for _, method := range []string{http.MethodPost, http.MethodOptions, "MADEUP"} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()

			got, app := send(method, "/thing/5")

			if got.Code != http.StatusMethodNotAllowed ||
				got.Error.Code != "request.method_not_allowed" {
				t.Errorf("status %d body %q, want 405 request.method_not_allowed",
					got.Code, got.Body)
			}
			if allow := got.Header().Get("Allow"); allow != "GET, HEAD, DELETE" {
				t.Errorf("Allow %q, want the methods of /thing/{id}", allow)
			}
			if got.Metadata.TraceID != "trace-1" || len(app.counted) != 1 {
				t.Errorf("trace id %q, counted %q, want both, like any request",
					got.Metadata.TraceID, app.counted)
			}
		})
	}
}

func TestARequestARouteTakesStillReachesIt(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/thing/5", "/api/healthz"} {
		if got, _ := send(http.MethodGet, path); got.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, got.Code)
		}
	}
}

// Admit lets every client make every request.
func (s *spyApp) Admit(context.Context, string) error { return nil }

// fakeUsers stands for the user domain; its one admin has the token "admin".
type fakeUsers struct{}

func (fakeUsers) Login(context.Context, string, string) (string, error) { return "", nil }
func (fakeUsers) EnsureAdmin(context.Context, string, string) error     { return nil }
func (fakeUsers) AuthorizeAdmin(_ context.Context, token string) error {
	if token != "admin" {
		return errs.Unauthorized("test.no_admin", "not the admin's token")
	}
	return nil
}

// ask has the app's routes serve one request that carries token.
func ask(method, path, token string) int {
	app, mux := &spyApp{}, http.NewServeMux()
	Register(mux, &driving.Container{
		Monitoring: monitoring.New(app),
		Tracing:    tracing.New(app),
		RateLimit:  ratelimit.New(app),
		Auth:       auth.New(fakeUsers{}),
	}, Options{})

	r := httptest.NewRequest(method, path, http.NoBody)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w.Code
}

func TestEveryAdminRouteIsClosedToWhoeverIsNotAnAdmin(t *testing.T) {
	t.Parallel()
	r := &spyRouter{ServeMux: http.NewServeMux()}
	Register(r, &driving.Container{}, Options{})

	tried := 0
	for _, pattern := range r.patterns {
		method, path, _ := strings.Cut(pattern, " ")
		if !strings.HasPrefix(path, "/api/v1/admin") {
			continue
		}
		tried++
		path = strings.ReplaceAll(path, "{id}", "5")
		if got := ask(method, path, "a stranger"); got != http.StatusUnauthorized {
			t.Errorf("%s = %d, want 401", pattern, got)
		}
	}
	if tried == 0 {
		t.Errorf("no admin route among %q", r.patterns)
	}
}

func TestAnAdminReachesTheAdminRoutes(t *testing.T) {
	t.Parallel()
	// the handler itself refuses this id, before it needs a use case
	got := ask(http.MethodDelete, "/api/v1/admin/game/x", "admin")
	if got != http.StatusBadRequest {
		t.Errorf("DELETE of a game whose id is not a number = %d, want 400", got)
	}
}

func TestLoggingInTakesNoToken(t *testing.T) {
	t.Parallel()
	// the handler itself refuses this body, before it needs a use case
	got := ask(http.MethodPost, "/api/v1/auth/login", "")
	if got != http.StatusBadRequest {
		t.Errorf("login without a body = %d, want 400", got)
	}
}

func TestEveryProbeTheAccessLogLeavesOutIsARoute(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	Register(mux, &driving.Container{}, Options{})

	for _, path := range Probes {
		if _, pattern := mux.Handler(
			httptest.NewRequest(http.MethodGet, path, nil),
		); pattern == catchAll {
			t.Errorf("probe %s is no route", path)
		}
	}
}

// downApp stands for an app none of whose dependencies answers.
type downApp struct{}

func (downApp) HC(context.Context) (bool, map[string]string)    { return false, nil }
func (downApp) Started(context.Context) bool                    { return false }
func (downApp) Ready(context.Context) (bool, map[string]string) { return false, nil }
func (downApp) Drain()                                          {}

func TestAProbeThatAnswers503IsNotReportedAsAFailure(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/api/startupz", "/api/readyz"} {
		app, mux := &spyApp{}, http.NewServeMux()
		Register(mux, &driving.Container{
			Monitoring: monitoring.New(app),
			Tracing:    tracing.New(app),
			Health:     health.New(downApp{}),
		}, Options{})

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

		if w.Code != http.StatusServiceUnavailable || len(app.failed) != 0 {
			t.Errorf("GET %s answered %d and reported %q, want 503 and nothing reported",
				path, w.Code, app.failed)
		}
	}
}
