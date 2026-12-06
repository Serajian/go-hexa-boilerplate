package traceid_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

func TestSetThenGetReturnsTheTraceID(t *testing.T) {
	t.Parallel()
	ctx := traceid.Set(context.Background(), "abc-123")

	if got := traceid.Get(ctx); got != "abc-123" {
		t.Errorf("Get = %q, want %q", got, "abc-123")
	}
}

func TestGetOnAContextWithoutATraceIDIsEmpty(t *testing.T) {
	t.Parallel()
	if got := traceid.Get(context.Background()); got != "" {
		t.Errorf("Get = %q, want empty", got)
	}
}

func TestFromHeaderKeepsAWellFormedID(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"abc-123", "0f8e_9a.77", strings.Repeat("a", 128)} {
		if got := traceid.FromHeader(in); got != in {
			t.Errorf("FromHeader(%q) = %q, want it kept", in, got)
		}
	}
}

func TestFromHeaderReplacesAnUntrustworthyID(t *testing.T) {
	t.Parallel()
	for name, in := range map[string]string{
		"empty":     "",
		"too long":  strings.Repeat("a", 129),
		"newline":   "abc\nlevel=error msg=forged",
		"space":     "abc def",
		"non-ascii": "آیدی",
		"quote":     `abc"`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := traceid.FromHeader(in)
			if got == in || got == "" {
				t.Errorf("FromHeader(%q) = %q, want a freshly generated id", in, got)
			}
		})
	}
}
