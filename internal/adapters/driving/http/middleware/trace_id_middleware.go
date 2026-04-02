package middleware

import (
	"github.com/Serajian/go-hexa-boilerplate/pkg/traceid"

	"github.com/gin-gonic/gin"
)

func TraceIDGenerator() gin.HandlerFunc {
	return func(c *gin.Context) {
		currentCTX := c.Request.Context()

		traceID := traceid.Generate()
		newCTX := traceid.Set(currentCTX, traceID)

		c.Request = c.Request.WithContext(newCTX)

		c.Next()
	}
}
