package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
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
	r := gin.New()
	r.Use(MetricsHTTP(spy))
	r.GET("/games/:id", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, path := range []string{"/games/1", "/games/2", "/nowhere"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	want := []string{"/games/:id", "/games/:id", unmatchedRoute}
	for i := range want {
		if i >= len(spy.routes) || spy.routes[i] != want[i] {
			t.Fatalf("reported routes %v; want %v", spy.routes, want)
		}
	}
}
