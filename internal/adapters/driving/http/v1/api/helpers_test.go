package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"
)

// spy stands for a use case: it keeps every call it gets and answers err.
type spy struct {
	err   error
	calls []call
}

type call struct {
	traceID string // of the request the call was made for
	method  string
	args    []any
}

func (s *spy) record(ctx context.Context, method string, args ...any) error {
	s.calls = append(s.calls, call{reqctx.TraceID(ctx), method, args})
	return s.err
}

// testTraceID is the trace ID of every request that send sends.
const testTraceID = "trace-1"

// answer is what a client gets, as far as the tests look at it.
type answer struct {
	status int
	Data   any `json:"data"`
	Error  struct {
		Code string `json:"code"`
	} `json:"error"`
}

// send sends a request to h, whose routes are mounted under /h.
func send(
	t *testing.T,
	h interface {
		RegisterRoutes(handle func(method, path string, h http.HandlerFunc))
	},
	method, path, body string,
) answer {
	t.Helper()
	mux := http.NewServeMux()
	h.RegisterRoutes(func(method, path string, h http.HandlerFunc) {
		mux.HandleFunc(method+" /h"+path, h)
	})
	r := httptest.NewRequest(method, "/h"+path, strings.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r.WithContext(reqctx.SetTraceID(r.Context(), testTraceID)))

	got := answer{status: w.Code}
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatalf("%s %s answered %q: %v", method, path, w.Body, err)
		}
	}
	return got
}

// fromJSON reads text the way send reads the data of an answer.
func fromJSON(t *testing.T, text string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return v
}
