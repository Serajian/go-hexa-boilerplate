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

		method := c.Request.Method
		path := c.Request.URL.Path

		c.Next()

		rec.RequestServed(method, path, strconv.Itoa(c.Writer.Status()), start)
	}
}
