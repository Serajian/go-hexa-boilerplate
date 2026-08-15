// Package reqtime stashes the moment a request was received on its context, so the
// response layer can report request_time / response_time / duration in the metadata.
package reqtime

import (
	"context"
	"time"
)

type key struct{}

// Set returns a context carrying the request-received time.
func Set(ctx context.Context, t time.Time) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, key{}, t)
}

// Get returns the request-received time and whether it was set.
func Get(ctx context.Context) (time.Time, bool) {
	if ctx == nil {
		return time.Time{}, false
	}
	if t, ok := ctx.Value(key{}).(time.Time); ok {
		return t, true
	}
	return time.Time{}, false
}
