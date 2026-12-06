package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"syscall"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
)

// errPanic is what a recovered panic becomes: an internal error whose cause
// holds the panic value and whose stack is where the panic happened.
var errPanic = errs.Internal("http.panic", "internal server error")

// Recover turns a panic in the handler into an ordinary internal error,
// answered with httpres.Err. Register it last, right before the handler, so
// the middleware around it — FailureLog, MetricsHTTP — sees a 500 like any
// other and reports and counts it.
func Recover() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := record(w)
			defer func() {
				if p := recover(); p != nil {
					_ = answerPanic(rec, r, p) // the recorder keeps the error for FailureLog
				}
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

// RecoverAndReport is the last resort for panics no Recover caught — in a
// middleware, or on a route without Recover — and reports them itself.
// Register it first. A panic Recover handled never reaches it, so nothing is
// reported twice.
func RecoverAndReport(rep failureReporter) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := record(w)
			defer func() {
				if p := recover(); p != nil {
					if err := answerPanic(rec, r, p); err != nil {
						rep.RequestFailed(r.Context(), op(r), err)
					}
				}
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

// answerPanic answers the request a panic interrupted and returns the error it
// answered with; nil when there is nothing to answer, because the client hung up.
func answerPanic(rec *recorder, r *http.Request, p any) error {
	if p == http.ErrAbortHandler { //nolint:errorlint // net/http compares the panic value itself
		panic(p) // net/http's own signal to abort the response; not ours to swallow
	}
	cause, ok := p.(error)
	if !ok {
		cause = fmt.Errorf("%v", p)
	}
	if errors.Is(cause, syscall.EPIPE) || errors.Is(cause, syscall.ECONNRESET) {
		return nil // the client is gone: nothing can be written, and the app did not fail
	}

	// the stack is taken here, while the panicking frames are still on it
	err := errPanic.Wrap(fmt.Errorf("panic: %w", cause))
	if rec.written {
		rec.KeepError(err) // too late for a new status; FailureLog still reports it if it was a 5xx
		return err
	}
	httpres.Err(rec, r, err)
	return err
}
