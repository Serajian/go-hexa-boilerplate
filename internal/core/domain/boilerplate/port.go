package boilerplate

import (
	"context"
	"time"
)

// DrivenHealthChecker tells whether one dependency the app needs to serve
// answers now. The app is ready only when every checker passes.
type DrivenHealthChecker interface {
	// Name labels the dependency in the readiness report.
	Name() string
	Check(ctx context.Context) error
}

type DrivenMetricCollector interface {
	ActiveConnectionsInc()
	ActiveConnectionsDec()
	TrackRequest(method, path, status string, start time.Time)
}

// DrivenRateLimiter decides whether the client behind key may make one more
// request now.
type DrivenRateLimiter interface {
	Allow(ctx context.Context, key string) bool
}

// DrivenLogger records what the app reports about itself: requests that failed
// inside it.
type DrivenLogger interface {
	Info(ctx context.Context, msg string, keyVals ...any)
	Error(ctx context.Context, msg string, keyVals ...any)
}

// DrivenTracer starts the trace of one unit of work (a request, a consumed
// message, a job run).
type DrivenTracer interface {
	// Start returns ctx carrying the trace id, and the id: incoming when it is
	// well formed, a new one otherwise.
	Start(ctx context.Context, incoming string) (context.Context, string)
}

// DrivenDeadLetters holds the messages the app failed to handle.
type DrivenDeadLetters interface {
	// Replay goes once through the messages that arrived since the last call.
	// It hands the app again each one again answers true for, and passes over
	// the others for good.
	Replay(ctx context.Context, again func(DeadLetter) bool) error
}
