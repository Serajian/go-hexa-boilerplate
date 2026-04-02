package ratelimiter

import (
	"context"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type localClient struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type LocalRateLimiter struct {
	mu          sync.Mutex
	clients     map[string]*localClient
	rate        rate.Limit
	burst       int
	idleTTL     time.Duration
	cleanupTick time.Duration
}

func NewLocalRateLimiter(
	ctx context.Context,
	r float64,
	burst int,
	idleTTL, cleanupTick time.Duration,
) *LocalRateLimiter {
	l := &LocalRateLimiter{
		clients:     make(map[string]*localClient),
		rate:        rate.Limit(r),
		burst:       burst,
		idleTTL:     idleTTL,
		cleanupTick: cleanupTick,
	}

	go l.cleanupLoop(ctx)

	return l
}

func (l *LocalRateLimiter) Allow(ip string) bool {
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	client, ok := l.clients[ip]
	if !ok {
		client = &localClient{
			limiter:  rate.NewLimiter(l.rate, l.burst),
			lastSeen: now,
		}
		l.clients[ip] = client
	}

	client.lastSeen = now
	return client.limiter.Allow()
}

func (l *LocalRateLimiter) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(l.cleanupTick)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			now := time.Now()

			l.mu.Lock()
			for ip, client := range l.clients {
				if now.Sub(client.lastSeen) > l.idleTTL {
					delete(l.clients, ip)
				}
			}
			l.mu.Unlock()

		case <-ctx.Done():
			return
		}
	}
}
