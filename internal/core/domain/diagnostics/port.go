package diagnostics

import (
	"context"
	"net/http"
	"time"
)

type Driving interface {
	HC(ctx context.Context) (bool, map[string]string)
	IncActiveConn()
	DecActiveConn()
	TrackReq(method, path, status string, start time.Time)
	HttpHandler() http.Handler
}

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
