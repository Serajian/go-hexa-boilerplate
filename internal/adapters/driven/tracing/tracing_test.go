package tracing

import (
	"context"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

func TestStartKeepsAWellFormedIncomingID(t *testing.T) {
	t.Parallel()
	ctx, id := Tracer{}.Start(context.Background(), "upstream-42")

	if id != "upstream-42" || traceid.Get(ctx) != "upstream-42" {
		t.Errorf("id %q, context %q, want both %q", id, traceid.Get(ctx), "upstream-42")
	}
}

func TestStartGeneratesAnIDWhenNoneOrABadOneArrives(t *testing.T) {
	t.Parallel()
	for _, incoming := range []string{"", "has spaces\nand newlines"} {
		ctx, id := Tracer{}.Start(context.Background(), incoming)
		if id == "" || id == incoming || traceid.Get(ctx) != id {
			t.Errorf("Start(%q) = id %q, context %q; want a new id, carried by the context",
				incoming, id, traceid.Get(ctx))
		}
	}
}
