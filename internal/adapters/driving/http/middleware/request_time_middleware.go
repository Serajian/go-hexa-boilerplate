package middleware

import (
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"

	"github.com/gin-gonic/gin"
)

// RequestTime stamps the moment the request arrived on its context; httpres
// reports it as request_time and the duration. Register it first, so the
// duration covers the whole chain.
func RequestTime() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(reqctx.SetReceivedAt(c.Request.Context(), time.Now()))
		c.Next()
	}
}
