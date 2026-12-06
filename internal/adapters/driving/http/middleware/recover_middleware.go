package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"syscall"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/errs"

	"github.com/gin-gonic/gin"
)

// errPanic is what a recovered panic becomes: an internal error whose cause
// holds the panic value and whose stack is where the panic happened.
var errPanic = errs.Internal("http.panic", "internal server error")

// Recover turns a panic in the handler into an ordinary internal error,
// answered with httpres.Err. Register it last, right before the handlers, so
// the middleware around it — FailureLog, MetricsHTTP — sees a 500 like any
// other and reports and counts it.
func Recover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				_ = answerPanic(c, r) // the error stays on the context for FailureLog
			}
		}()
		c.Next()
	}
}

// RecoverAndReport is the last resort for panics no Recover caught — in a
// middleware, or on a route without Recover — and reports them itself. Register
// it first on the engine, in place of gin.Recovery. A panic Recover handled
// never reaches it, so nothing is reported twice.
func RecoverAndReport(rep failureReporter) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				if err := answerPanic(c, r); err != nil {
					rep.RequestFailed(c.Request.Context(), c.Request.Method+" "+routeOf(c), err)
				}
			}
		}()
		c.Next()
	}
}

// answerPanic answers the request a panic interrupted and returns the error it
// answered with; nil when there is nothing to answer, because the client hung up.
func answerPanic(c *gin.Context, r any) error {
	if r == http.ErrAbortHandler { //nolint:errorlint // net/http compares the panic value itself
		panic(r) // net/http's own signal to abort the response; not ours to swallow
	}
	cause, ok := r.(error)
	if !ok {
		cause = fmt.Errorf("%v", r)
	}
	if errors.Is(cause, syscall.EPIPE) || errors.Is(cause, syscall.ECONNRESET) {
		c.Abort() // the client is gone: nothing can be written, and the app did not fail
		return nil
	}

	// the stack is taken here, while the panicking frames are still on it
	err := errPanic.Wrap(fmt.Errorf("panic: %w", cause))
	if c.Writer.Written() {
		_ = c.Error(err) // too late for a new status; FailureLog still reports it if it was a 5xx
		c.Abort()
		return err
	}
	httpres.Err(c, err)
	c.Abort()
	return err
}

// routeOf is the route template of the request, or unmatchedRoute.
func routeOf(c *gin.Context) string {
	if route := c.FullPath(); route != "" {
		return route
	}
	return unmatchedRoute
}
