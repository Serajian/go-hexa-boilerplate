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
