package database

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

func TestRedisKeepsToTheDeadlineOfItsCaller(t *testing.T) {
	t.Parallel()
	hung, err := net.Listen("tcp", "127.0.0.1:0") // takes connections, never answers
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hung.Close() }()
	r := &Redis{Log: logger.Nop(), Config: &RedisConfig{
		Host: "127.0.0.1", Port: hung.Addr().(*net.TCPAddr).Port,
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	err = r.Connect(ctx)

	if took := time.Since(start); err == nil || took > time.Second {
		t.Errorf("Connect returned error %v after %v, want an error within a second", err, took)
	}
	_ = r.Client.Close()
}
