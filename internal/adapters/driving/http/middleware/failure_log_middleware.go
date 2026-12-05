package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// failureReporter is what this middleware needs from the monitoring use case.
type failureReporter interface {
	RequestFailed(ctx context.Context, op string, err error)
}

// FailureLog reports every request answered with a server error, once, with
// the error httpres.Err kept on the context. Client errors (4xx) are not
// failures of the app and are not reported.
func FailureLog(rep failureReporter) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Writer.Status() < http.StatusInternalServerError {
			return
		}
		route := c.FullPath()
		if route == "" {
			route = unmatchedRoute
		}
		var err error
		if last := c.Errors.Last(); last != nil {
			err = last.Err
		}
		rep.RequestFailed(c.Request.Context(), c.Request.Method+" "+route, err)
	}
}
