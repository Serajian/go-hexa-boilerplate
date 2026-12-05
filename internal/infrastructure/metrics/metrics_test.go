package metrics_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/metrics"
)

// scrape returns what a Prometheus scraper would read from h.
func scrape(t *testing.T, h http.Handler) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	b, _ := io.ReadAll(w.Body)
	return string(b)
}

func TestHandlerServesRegisteredMetricsAndTheGoRuntime(t *testing.T) {
	t.Parallel()
	r := metrics.New()
	r.MustCounter("app_things_total", "Things done.", "kind").WithLabelValues("a").Inc()
	r.MustGauge("app_open_things", "Things open.").WithLabelValues().Set(3)
	r.MustHistogram("app_thing_seconds", "Thing time.", []float64{1}).WithLabelValues().Observe(0.5)

	out := scrape(t, r.Handler())
	for _, want := range []string{
		`app_things_total{kind="a"} 1`,
		`app_open_things 3`,
		`app_thing_seconds_count 1`,
		`go_goroutines`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("scrape is missing %q", want)
		}
	}
}

func TestMustCounterPanicsOnADuplicateName(t *testing.T) {
	t.Parallel()
	r := metrics.New()
	r.MustCounter("app_things_total", "Things done.")
	defer func() {
		if recover() == nil {
			t.Error("want a panic for a second app_things_total, got none")
		}
	}()
	r.MustCounter("app_things_total", "Things done.")
}
