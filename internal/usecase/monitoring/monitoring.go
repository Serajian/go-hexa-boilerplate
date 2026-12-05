// Package monitoring holds the use cases that record and expose app metrics.
package monitoring

import (
	"context"
	"net/http"
	"time"
)

// recorder is what this use case needs from the app domain.
type recorder interface {
	IncActiveConn()
	DecActiveConn()
	TrackReq(method, path, status string, start time.Time)
	HttpHandler() http.Handler
	ReportFailure(ctx context.Context, op string, err error)
}

type UseCase struct {
	app recorder
}

func New(app recorder) *UseCase {
	return &UseCase{app: app}
}

func (u *UseCase) ConnectionOpened() { u.app.IncActiveConn() }

func (u *UseCase) ConnectionClosed() { u.app.DecActiveConn() }

func (u *UseCase) RequestServed(method, path, status string, start time.Time) {
	u.app.TrackReq(method, path, status, start)
}

// RequestFailed records a request the app failed to serve, with its error.
func (u *UseCase) RequestFailed(ctx context.Context, op string, err error) {
	u.app.ReportFailure(ctx, op, err)
}

// MetricsHandler serves the collected metrics.
func (u *UseCase) MetricsHandler() http.Handler { return u.app.HttpHandler() }
