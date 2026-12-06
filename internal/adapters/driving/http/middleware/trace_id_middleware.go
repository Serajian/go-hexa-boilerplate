package middleware

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"

	"github.com/gin-gonic/gin"
)

// tracer is what this middleware needs from the tracing use case.
type tracer interface {
	Start(ctx context.Context, incoming string) (context.Context, string)
}

// TraceID starts the request's trace from the caller's X-Trace-ID header, keeps
// the id for httpres and echoes it in the response header.
func TraceID(tr tracer) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, id := tr.Start(c.Request.Context(), c.GetHeader(traceHeader))
		c.Request = c.Request.WithContext(reqctx.SetTraceID(ctx, id))
		c.Header(traceHeader, id)
		c.Next()
	}
}
