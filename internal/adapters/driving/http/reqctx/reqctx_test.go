package reqctx_test

import (
	"context"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"
)

func TestReceivedAtReturnsTheTimeSetOnTheContext(t *testing.T) {
	t.Parallel()
	want := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)

	got, ok := reqctx.ReceivedAt(reqctx.SetReceivedAt(context.Background(), want))

	if !ok || !got.Equal(want) {
		t.Errorf("ReceivedAt = %v, %v; want %v, true", got, ok, want)
	}
}

func TestReceivedAtReportsFalseWhenNothingWasSet(t *testing.T) {
	t.Parallel()

	if got, ok := reqctx.ReceivedAt(context.Background()); ok {
		t.Errorf("ReceivedAt = %v, true; want false on a bare context", got)
	}
}

func TestTraceIDIsWhatWasSet(t *testing.T) {
	t.Parallel()
	ctx := reqctx.SetTraceID(context.Background(), "t-9")

	if got := reqctx.TraceID(ctx); got != "t-9" {
		t.Errorf("TraceID = %q, want %q", got, "t-9")
	}
	if got := reqctx.TraceID(context.Background()); got != "" {
		t.Errorf("TraceID of a bare context = %q, want empty", got)
	}
}
