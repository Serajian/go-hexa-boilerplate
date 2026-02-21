package middleware

import (
	"boilerplate/pkg/traceid"

	"github.com/gin-gonic/gin"
)

func TraceIDGenerator() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := traceid.Generate()

		currentCTX := c.Request.Context()
		newCTX := traceid.Set(currentCTX, traceID)

		c.Request = c.Request.WithContext(newCTX)

		c.Next()
	}
}
