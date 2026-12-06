package middleware

import (
	"context"
	"net/http"
)

// failureReporter is what this middleware needs from the monitoring use case.
type failureReporter interface {
	RequestFailed(ctx context.Context, op string, err error)
}

// FailureLog reports every request answered with a server error, once, with
// the error httpres.Err answered with. Client errors (4xx) are not failures of
// the app and are not reported.
func FailureLog(rep failureReporter) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := record(w)
			next.ServeHTTP(rec, r)

			if rec.status < http.StatusInternalServerError {
				return
			}
			rep.RequestFailed(r.Context(), op(r), rec.err)
		})
	}
}
