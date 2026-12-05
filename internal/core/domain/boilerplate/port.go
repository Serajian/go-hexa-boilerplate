package boilerplate

import (
	"context"
	"net/http"
	"time"
)

type DrivenRepository interface {
	Name() string
	Check(ctx context.Context) error
}

type DrivenPublisher interface {
	Name() string
	Check(ctx context.Context) error
}

type DrivenMetricCollector interface {
	ActiveConnectionsInc()
	ActiveConnectionsDec()
	TrackRequest(method, path, status string, start time.Time)
	HttpHandler() http.Handler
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
