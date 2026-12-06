package middleware

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

// spyRecorder records the requests the middleware reports.
type spyRecorder struct{ methods, routes, statuses []string }

func (s *spyRecorder) ConnectionOpened() {}
func (s *spyRecorder) ConnectionClosed() {}
func (s *spyRecorder) RequestServed(method, route, status string, _ time.Time) {
	s.methods = append(s.methods, method)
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

func TestMetricsHTTPReportsTheCatchAllRouteAsUnmatched(t *testing.T) {
	t.Parallel()
	spy := &spyRecorder{}
	ok := func(http.ResponseWriter, *http.Request) {}

	get(route("/", ok, MetricsHTTP(spy)), "/nowhere")
	get(route("GET /{$}", ok, MetricsHTTP(spy)), "/") // a home page is a route

	if want := []string{unmatchedRoute, "/"}; !slices.Equal(spy.routes, want) {
		t.Errorf("reported routes %q, want %q", spy.routes, want)
	}
}

func TestMetricsHTTPReportsEveryMadeUpMethodAsOther(t *testing.T) {
	t.Parallel()
	spy := &spyRecorder{}
	h := route("/", func(http.ResponseWriter, *http.Request) {}, MetricsHTTP(spy))

	for _, method := range []string{"MADEUP1", "MADEUP2", "get", http.MethodPatch} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, "/", nil))
	}

	if want := []string{"other", "other", "other", "PATCH"}; !slices.Equal(spy.methods, want) {
		t.Errorf("reported methods %q, want %q", spy.methods, want)
	}
}
