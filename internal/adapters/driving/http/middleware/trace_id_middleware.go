package middleware

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
	"github.com/gin-gonic/gin"
)

// TraceID puts the request's trace id in its context and in the response
// header: the one sent by the caller when it is well formed, a new one otherwise.
func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := traceid.FromHeader(c.GetHeader(traceid.HTTPHeader))
		c.Request = c.Request.WithContext(traceid.Set(c.Request.Context(), id))
		c.Header(traceid.HTTPHeader, id)
		c.Next()
	}
}
