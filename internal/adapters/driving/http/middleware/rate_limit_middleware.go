package middleware

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"

	"github.com/gin-gonic/gin"
)

// admitter is the use case method this middleware calls.
type admitter interface {
	Admit(ctx context.Context, clientIP string) error
}

// RateLimit rejects a request the rate-limit use case does not admit.
func RateLimit(uc admitter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := uc.Admit(c.Request.Context(), c.ClientIP()); err != nil {
			httpres.Err(c, err)
			c.Abort()
			return
		}
		c.Next()
	}
}
