package middleware

import (
	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/Serajian/go-hexa-boilerplate/pkg/httpresponse"
	"github.com/gin-gonic/gin"
)

func LocalRateLimiter(rl infrastructure.LocalRateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		if ip == "" {
			err := errs.BadRequestErr("client ip not found")
			httpresponse.Err(c, err, "client ip not found")
			c.Abort()
			return
		}

		if !rl.Allow(ip) {
			err := errs.TooManyErr("")
			httpresponse.Err(c, err, "time rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}
