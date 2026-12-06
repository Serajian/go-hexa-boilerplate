package cacher

import (
	"context"
	"sync"
)

// fakeBus stands in for the Redis channel: every message reaches every
// subscriber, as it reaches every instance. Delivery is unbuffered and straight
// into the channel Listen ranges over, so a Publish returns only after each
// listener has taken the message — and, since a listener handles messages one
// at a time, after it finished the one before. Like Redis, it sends nothing
// once the context is done.
type fakeBus struct {
	mu         sync.Mutex
	subs       []*fakeSub
	subscribed chan struct{}
	err        error
}

type fakeSub struct {
	mu   sync.Mutex
	out  chan string
	done chan struct{}
}

func newFakeBus() *fakeBus { return &fakeBus{subscribed: make(chan struct{}, 8)} }

func (b *fakeBus) Publish(ctx context.Context, msg string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	subs := append([]*fakeSub(nil), b.subs...)
	b.mu.Unlock()
	for _, s := range subs {
		s.send(msg)
	}
	return nil
}

func (s *fakeSub) send(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-s.done: // unsubscribed: out may be closed
		return
	default:
	}
	select {
	case s.out <- msg:
	case <-s.done:
	}
}

func (b *fakeBus) Subscribe(ctx context.Context) (<-chan string, error) {
	if b.err != nil {
		return nil, b.err
	}
	s := &fakeSub{out: make(chan string), done: make(chan struct{})}
	b.mu.Lock()
	b.subs = append(b.subs, s)
	b.mu.Unlock()

	go func() {
		<-ctx.Done()
		close(s.done)
		s.mu.Lock()
		close(s.out)
		s.mu.Unlock()
	}()
	b.subscribed <- struct{}{}
	return s.out, nil
}
