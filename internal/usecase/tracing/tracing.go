// Package tracing holds the use case every entry point calls first: start the
// trace of the unit of work it is about to run.
package tracing

import "context"

// tracer is what this use case needs from the app domain.
type tracer interface {
	StartTrace(ctx context.Context, incoming string) (context.Context, string)
}

type UseCase struct {
	app tracer
}

func New(app tracer) *UseCase {
	return &UseCase{app: app}
}

// Start returns ctx carrying the trace id, and the id: the incoming one (from a
// request or message header) when it is well formed, a new one otherwise.
func (u *UseCase) Start(ctx context.Context, incoming string) (context.Context, string) {
	return u.app.StartTrace(ctx, incoming)
}
