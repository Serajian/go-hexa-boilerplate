package http

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
)

// spyRouter records the patterns and mounts them on a real ServeMux, which
// panics on a malformed or conflicting pattern.
type spyRouter struct {
	mux      *http.ServeMux
	patterns []string
}

func (s *spyRouter) Handle(pattern string, h http.Handler) {
	s.patterns = append(s.patterns, pattern)
	s.mux.Handle(pattern, h)
}

func TestRegisterMountsEveryRouteOnAServeMux(t *testing.T) {
	t.Parallel()
	r := &spyRouter{mux: http.NewServeMux()}

	Register(r, &driving.Container{}, Options{
		Docs:    http.NotFoundHandler(),
		Metrics: http.NotFoundHandler(),
	})

	for _, want := range []string{
		"GET /api/swagger/",
		"GET /api/metrics",
		"GET /api/healthz",
		"GET /api/web/a",
		"POST /api/v1/admin/game/{$}",
		"PATCH /api/v1/admin/game/{$}",
	} {
		if !slices.Contains(r.patterns, want) {
			t.Errorf("patterns %q lack %q", r.patterns, want)
		}
	}
}

func TestRegisterLeavesTheDocsAndMetricsOutWithoutAHandler(t *testing.T) {
	t.Parallel()
	r := &spyRouter{mux: http.NewServeMux()}

	Register(r, &driving.Container{}, Options{})

	for _, off := range []string{"GET /api/swagger/", "GET /api/metrics"} {
		if slices.Contains(r.patterns, off) {
			t.Errorf("patterns %q mount %q, want it off", r.patterns, off)
		}
	}
}
