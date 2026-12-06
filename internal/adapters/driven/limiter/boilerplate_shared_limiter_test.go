package limiter

import (
	"context"
	"errors"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/ratelimiter"
)

// fakeShared is the limiter in Redis. It refuses one client, or fails.
type fakeShared struct {
	refused string
	err     error
}

func (f fakeShared) Allow(
	_ context.Context, key string, _ ratelimiter.Rule,
) (*ratelimiter.Result, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &ratelimiter.Result{Allowed: key != f.refused}, nil
}

// fakeNext is the limiter of this instance alone. It refuses one client.
type fakeNext struct{ refused string }

func (f fakeNext) Allow(_ context.Context, key string) bool { return key != f.refused }

func TestTheSharedCountDecidesWhileRedisAnswers(t *testing.T) {
	t.Parallel()
	l := NewBoilerplateSharedRateLimiter(
		fakeNext{refused: "b"}, fakeShared{refused: "a"}, logger.Nop())

	for key, want := range map[string]bool{"a": false, "b": true} {
		if got := l.Allow(context.Background(), key); got != want {
			t.Errorf("Allow(%q) = %v, want %v, as the shared count says", key, got, want)
		}
	}
}

func TestThisInstanceDecidesWhileRedisDoesNotAnswer(t *testing.T) {
	t.Parallel()
	l := NewBoilerplateSharedRateLimiter(
		fakeNext{refused: "b"},
		fakeShared{refused: "a", err: errors.New("redis down")},
		logger.Nop(),
	)

	for key, want := range map[string]bool{"a": true, "b": false} {
		if got := l.Allow(context.Background(), key); got != want {
			t.Errorf("Allow(%q) = %v, want %v, as the next limiter says", key, got, want)
		}
	}
}
