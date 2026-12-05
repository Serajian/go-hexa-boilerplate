// Package traceid carries the correlation id of one unit of work (an HTTP
// request, a consumed message, a job run) in its context. Entry points (driving
// adapters) set it; httpres, the logger and outbound adapters read it. The core
// and the use cases never touch it: they only pass ctx along.
package traceid

import (
	"context"

	"github.com/google/uuid"
)

type key struct{}

// Generate returns a new trace id.
func Generate() string { return uuid.NewString() }

// Set returns a copy of ctx that carries id.
func Set(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, key{}, id)
}

// Get returns the trace id in ctx, or "" when there is none.
func Get(ctx context.Context) string {
	id, _ := ctx.Value(key{}).(string)
	return id
}

// FromHeader returns the trace id received from outside when it is well
// formed — 1 to 128 characters of [A-Za-z0-9._-] — and a new one otherwise, so
// a client cannot write arbitrary text into the logs.
func FromHeader(v string) string {
	if v == "" || len(v) > maxLen {
		return Generate()
	}
	for _, r := range v {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '-' || r == '_' || r == '.'
		if !ok {
			return Generate()
		}
	}
	return v
}
