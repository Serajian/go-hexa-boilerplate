package middleware

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"
)

// tracer is what this middleware needs from the tracing use case.
type tracer interface {
	Start(ctx context.Context, incoming string) (context.Context, string)
}

// TraceID starts the request's trace from the caller's X-Trace-ID header, keeps
// the id for httpres and echoes it in the response header.
func TraceID(tr tracer) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, id := tr.Start(r.Context(), r.Header.Get(traceHeader))
			w.Header().Set(traceHeader, id)
			next.ServeHTTP(w, r.WithContext(reqctx.SetTraceID(ctx, id)))
		})
	}
}
