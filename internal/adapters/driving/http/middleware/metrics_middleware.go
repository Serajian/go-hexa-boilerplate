package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// requestRecorder is what this middleware needs from the monitoring use case.
type requestRecorder interface {
	ConnectionOpened()
	ConnectionClosed()
	RequestServed(method, path, status string, start time.Time)
}

func MetricsHTTP(rec requestRecorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		rec.ConnectionOpened()
		defer rec.ConnectionClosed()

		start := time.Now()

		c.Next()

		// the route template, not the raw path: ids in URLs would make a series each
		route := c.FullPath()
		if route == "" {
			route = unmatchedRoute
		}
		rec.RequestServed(c.Request.Method, route, strconv.Itoa(c.Writer.Status()), start)
	}
}
