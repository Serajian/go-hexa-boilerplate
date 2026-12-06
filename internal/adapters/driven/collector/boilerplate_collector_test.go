package collector

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/metrics"
)

func TestBoilerplateCollectorRecordsConnectionsAndRequests(t *testing.T) {
	t.Parallel()
	reg := metrics.New()
	c := NewBoilerplateMetricCollector(reg)

	c.ActiveConnectionsInc()
	c.ActiveConnectionsInc()
	c.ActiveConnectionsDec()
	c.TrackRequest(http.MethodGet, "/api/health", "200", time.Now().Add(-time.Second))

	w := httptest.NewRecorder()
	reg.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	b, _ := io.ReadAll(w.Body)
	out := string(b)
	for _, want := range []string{
		`app_active_connections 1`,
		`app_http_requests_total{method="GET",route="/api/health",status="200"} 1`,
		`app_http_request_duration_seconds_count{method="GET",route="/api/health"} 1`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("scrape is missing %q", want)
		}
	}
}
