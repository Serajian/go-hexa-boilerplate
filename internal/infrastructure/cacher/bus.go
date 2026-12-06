package cacher

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// redisBus is the bus over a Redis pub/sub channel.
type redisBus struct {
	client *redis.Client
}

func (b redisBus) Publish(ctx context.Context, msg string) error {
	return b.client.Publish(ctx, invalidationChannel, msg).Err()
}

func (b redisBus) Subscribe(ctx context.Context) (<-chan string, error) {
	ps := b.client.Subscribe(ctx, invalidationChannel)
	if _, err := ps.Receive(ctx); err != nil { // waits for the subscription to be confirmed
		_ = ps.Close()
		return nil, err
	}

	out := make(chan string)
	go func() {
		defer close(out)
		defer func() { _ = ps.Close() }()
		in := ps.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case m, ok := <-in:
				if !ok {
					return
				}
				select {
				case out <- m.Payload:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out, nil
}
