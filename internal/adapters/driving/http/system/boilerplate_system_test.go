package system

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
)

// fakeHealth is an app in a given state.
type fakeHealth struct {
	started, ready bool
	status         map[string]string
}

func (f fakeHealth) Started(context.Context) bool { return f.started }

func (f fakeHealth) Ready(context.Context) (ready bool, status map[string]string) {
	return f.ready, f.status
}

func probe(health prober, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	NewBoilerplateHandler(health).RegisterRoutes(
		func(method, path string, h http.HandlerFunc) { mux.HandleFunc(method+" "+path, h) })
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestStartupzPassesOnceTheAppHasStarted(t *testing.T) {
	t.Parallel()
	for started, want := range map[bool]int{
		true:  http.StatusOK,
		false: http.StatusServiceUnavailable,
	} {
		// ready says the opposite: it is not what this probe asks
		w := probe(fakeHealth{started: started, ready: !started}, "/startupz")
		if w.Code != want {
			t.Errorf("started %v answered %d %s, want %d", started, w.Code, w.Body, want)
		}
	}
}

func TestHealthzPassesWhateverTheStateOfTheApp(t *testing.T) {
	t.Parallel()
	w := probe(fakeHealth{started: false, ready: false}, "/healthz")
	if w.Code != http.StatusOK {
		t.Errorf("healthz of an app that is down answered %d %s, want 200", w.Code, w.Body)
	}
}

func TestReadyzAnswersTheStatusOfEachDependencyWhileTheAppIsReady(t *testing.T) {
	t.Parallel()
	status := map[string]string{"postgres": "up", "redis": "slow"}

	w := probe(fakeHealth{ready: true, status: status}, "/readyz")

	var got struct{ Data HcResponse }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("readyz answered %q: %v", w.Body, err)
	}
	if w.Code != http.StatusOK || !got.Data.IsHealthy || !maps.Equal(got.Data.Status, status) {
		t.Errorf("readyz answered %d %+v, want 200, healthy and %v", w.Code, got.Data, status)
	}
}

func TestReadyzFailsWhileTheAppIsNotReady(t *testing.T) {
	t.Parallel()
	w := probe(fakeHealth{started: true, ready: false}, "/readyz")

	var got httpres.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("readyz answered %q: %v", w.Body, err)
	}
	if w.Code != http.StatusServiceUnavailable || got.Error.Code != "app.unhealthy" {
		t.Errorf("readyz answered %d %+v, want 503 app.unhealthy", w.Code, got.Error)
	}
}
