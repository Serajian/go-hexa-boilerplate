package middleware

import "context"

// tracer is what this middleware needs from the tracing use case.
type tracer interface {
	Start(ctx context.Context, incoming string) (context.Context, string)
}

// TraceID starts the message's trace from the producer's trace_id header, so
// the handler and everything it calls log under the producer's trace.
func TraceID(tr tracer) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, key, value []byte, headers map[string]string) error {
			ctx, _ = tr.Start(ctx, headers[traceHeader])
			return next(ctx, key, value, headers)
		}
	}
}
