package traceid

import (
	"context"

	"github.com/google/uuid"
)

type key struct{}

func Generate() string {
	return uuid.New().String()
}

func Set(ctx context.Context, traceID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, key{}, traceID)
}

func Get(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if val := ctx.Value(key{}); val != nil {
		if traceID, ok := val.(string); ok {
			return traceID
		}
	}

	return ""
}

func NewCTX(ctx context.Context) context.Context {
	traceID := Get(ctx)

	rawCtx := context.Background()

	newCtxWithTraceID := Set(rawCtx, traceID)

	return newCtxWithTraceID
}
