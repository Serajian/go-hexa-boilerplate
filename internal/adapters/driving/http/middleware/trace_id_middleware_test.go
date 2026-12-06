package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"
)

// fakeTracer records the incoming id and answers with id.
type fakeTracer struct {
	id       string
	incoming []string
}

func (f *fakeTracer) Start(ctx context.Context, incoming string) (context.Context, string) {
	f.incoming = append(f.incoming, incoming)
	return ctx, f.id
}

func TestTraceIDStartsTheTraceFromTheHeaderAndEchoesTheID(t *testing.T) {
	t.Parallel()
	tr := &fakeTracer{id: "t-1"}
	var seen string
	mux := route("GET /x", func(_ http.ResponseWriter, r *http.Request) {
		seen = reqctx.TraceID(r.Context())
	}, TraceID(tr))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set(traceHeader, "upstream-42")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if len(tr.incoming) != 1 || tr.incoming[0] != "upstream-42" {
		t.Errorf("tracer got %q, want the request header [\"upstream-42\"]", tr.incoming)
	}
	if seen != "t-1" || w.Header().Get(traceHeader) != "t-1" {
		t.Errorf("reqctx %q, response header %q, want both the tracer's id %q",
			seen, w.Header().Get(traceHeader), "t-1")
	}
}
