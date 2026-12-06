package middleware

import (
	"net/http"
	"testing"
	"time"
)

// spyRecorder records the requests the middleware reports.
type spyRecorder struct{ routes, statuses []string }

func (s *spyRecorder) ConnectionOpened() {}
func (s *spyRecorder) ConnectionClosed() {}
func (s *spyRecorder) RequestServed(_, route, status string, _ time.Time) {
	s.routes = append(s.routes, route)
	s.statuses = append(s.statuses, status)
}

func TestMetricsHTTPReportsTheRouteTemplateNotTheRawPath(t *testing.T) {
	t.Parallel()
	spy := &spyRecorder{}
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }
	mux := route("GET /games/{id}", ok, MetricsHTTP(spy))

	get(mux, "/games/1")
	get(mux, "/games/2")
	get(MetricsHTTP(spy)(http.HandlerFunc(ok)), "/nowhere") // reached without a matched route

	want := []string{"/games/{id}", "/games/{id}", unmatchedRoute}
	for i := range want {
		if i >= len(spy.routes) || spy.routes[i] != want[i] {
			t.Fatalf("reported routes %v; want %v", spy.routes, want)
		}
	}
}
