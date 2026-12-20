package httpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// served runs one request through accessLog and returns the line it logged.
func served(t *testing.T, next http.HandlerFunc) map[string]any {
	t.Helper()
	var buf bytes.Buffer
	log, err := logger.New(logger.Config{Level: "info", Out: &buf})
	if err != nil {
		t.Fatal(err)
	}
	accessLog(log, nil, next).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodPost, "/api/v1/games/7", nil),
	)
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("access log %q is not one JSON line: %v", buf.String(), err)
	}
	return line
}

func TestAccessLogRecordsTheRequestItsStatusAndTraceID(t *testing.T) {
	t.Parallel()
	line := served(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(traceid.HTTPHeader, "trace-1") // set by the trace id middleware
		w.WriteHeader(http.StatusTeapot)
	})

	if line["method"] != "POST" || line["path"] != "/api/v1/games/7" {
		t.Errorf("method %v path %v, want POST /api/v1/games/7", line["method"], line["path"])
	}
	if line["status"] != float64(http.StatusTeapot) {
		t.Errorf("status = %v, want %d", line["status"], http.StatusTeapot)
	}
	if line["trace_id"] != "trace-1" {
		t.Errorf("trace_id = %v, want the one the response carries", line["trace_id"])
	}
	if _, ok := line["duration_ms"]; !ok {
		t.Error("no duration_ms in the access log")
	}
}

func TestAccessLogReportsOKWhenTheHandlerOnlyWrites(t *testing.T) {
	t.Parallel()
	line := served(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("hi")) })

	if line["status"] != float64(http.StatusOK) {
		t.Errorf("status = %v, want 200 when the handler never called WriteHeader", line["status"])
	}
}

// statusesLogged sends one request of path for each status in answers, through
// one accessLog that has /api/healthz quiet, and returns the statuses it logged.
func statusesLogged(t *testing.T, path string, answers ...int) []int {
	t.Helper()
	var buf bytes.Buffer
	log, err := logger.New(logger.Config{Level: "info", Out: &buf})
	if err != nil {
		t.Fatal(err)
	}
	next := 0
	h := accessLog(log, []string{"/api/healthz"}, http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(answers[next])
			next++
		}))
	for range answers {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	logged := make([]int, 0, len(lines))
	for _, l := range lines {
		var line struct{ Status int }
		if err := json.Unmarshal([]byte(l), &line); err != nil {
			t.Fatalf("access log line %q is not JSON: %v", l, err)
		}
		logged = append(logged, line.Status)
	}
	return logged
}

func TestAQuietPathIsLoggedOnlyWhenItsStatusChanges(t *testing.T) {
	t.Parallel()
	got := statusesLogged(t, "/api/healthz", 200, 200, 200, 503, 503, 200, 200)

	if want := []int{200, 503, 200}; !slices.Equal(got, want) {
		t.Errorf("logged statuses %v, want %v: the first answer and each change", got, want)
	}
}

func TestAPathThatIsNotQuietIsLoggedEveryTime(t *testing.T) {
	t.Parallel()
	got := statusesLogged(t, "/api/v1/games", 200, 200, 200)

	if want := []int{200, 200, 200}; !slices.Equal(got, want) {
		t.Errorf("logged statuses %v, want %v", got, want)
	}
}
