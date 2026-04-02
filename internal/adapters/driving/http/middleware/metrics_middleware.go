package middleware

import (
	"strconv"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/diagnostics"
	"github.com/gin-gonic/gin"
)

func MetricsHTTP(srv diagnostics.Driving) gin.HandlerFunc {
	return func(c *gin.Context) {
		srv.IncActiveConn()
		defer srv.DecActiveConn()

		start := time.Now()

		method := c.Request.Method
		path := c.Request.URL.Path

		c.Next()

		st := c.Writer.Status()
		status := strconv.Itoa(st)

		srv.TrackReq(method, path, status, start)
	}
}
