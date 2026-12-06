package ratelimiter

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestTheSharedLimiterGivesUpOnARedisThatHangs(t *testing.T) {
	t.Parallel()
	hung, err := net.Listen("tcp", "127.0.0.1:0") // takes connections, never answers
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hung.Close() }()
	rdb := redis.NewClient(&redis.Options{
		Addr: hung.Addr().String(), ContextTimeoutEnabled: true,
	})
	defer func() { _ = rdb.Close() }()

	start := time.Now()
	_, err = NewSharedRateLimiter(rdb).Allow(
		context.Background(), "client", Rule{Rate: 1, Period: time.Second, Burst: 1})

	if took := time.Since(start); err == nil || took > time.Second {
		t.Errorf("Allow returned error %v after %v, want an error within a second", err, took)
	}
}
