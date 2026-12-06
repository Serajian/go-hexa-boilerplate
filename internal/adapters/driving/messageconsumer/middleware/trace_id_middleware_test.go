package middleware

import (
	"context"
	"testing"
)

type traceKey struct{}

// spyTracer puts the incoming trace id in the context it returns.
type spyTracer struct{}

func (spyTracer) Start(ctx context.Context, incoming string) (context.Context, string) {
	return context.WithValue(ctx, traceKey{}, incoming), incoming
}

func TestTraceIDRunsTheHandlerUnderTheProducersTrace(t *testing.T) {
	t.Parallel()
	var trace any
	var value string
	h := TraceID(spyTracer{})(func(ctx context.Context, _, v []byte, _ map[string]string) error {
		trace, value = ctx.Value(traceKey{}), string(v)
		return nil
	})

	err := h(context.Background(), nil, []byte("payload"), map[string]string{traceHeader: "up-1"})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if trace != "up-1" || value != "payload" {
		t.Errorf("handler ran under trace %v with %q, want up-1 with payload", trace, value)
	}
}
