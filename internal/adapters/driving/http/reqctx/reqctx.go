// Package reqctx holds the values the HTTP layer works out once per request and
// keeps on the request context, so later middleware, handlers and httpres read
// them instead of working them out again.
//
// Only the HTTP layer uses it; use cases and the core never do. A value that
// drives business logic (who the user is, for instance) is read here by the
// handler and passed to the use case in its input, never through the context.
package reqctx

import (
	"context"
	"time"
)

// key is unexported so no other package can read or overwrite these values
// except through the functions below.
type key int

const (
	receivedAtKey key = iota
	traceIDKey
)

// SetReceivedAt returns a context carrying the moment the request arrived.
func SetReceivedAt(ctx context.Context, t time.Time) context.Context {
	return context.WithValue(ctx, receivedAtKey, t)
}

// ReceivedAt returns the moment the request arrived, and whether it was set.
func ReceivedAt(ctx context.Context) (time.Time, bool) {
	t, ok := ctx.Value(receivedAtKey).(time.Time)
	return t, ok
}

// SetTraceID returns a context carrying the request's trace id, for httpres.
func SetTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceIDKey, id)
}

// TraceID returns the request's trace id, or "" when none was set.
func TraceID(ctx context.Context) string {
	id, _ := ctx.Value(traceIDKey).(string)
	return id
}
