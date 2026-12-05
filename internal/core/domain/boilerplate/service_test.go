package boilerplate_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
)

// spyLimiter records the keys it is asked about and answers with allow.
type spyLimiter struct {
	allow bool
	keys  []string
}

func (s *spyLimiter) Allow(_ context.Context, key string) bool {
	s.keys = append(s.keys, key)
	return s.allow
}

func newService(l boilerplate.DrivenRateLimiter) *boilerplate.Service {
	return boilerplate.NewService(nil, nil, nil, l)
}

func TestAdmitLetsAClientInWhileTheLimiterAllows(t *testing.T) {
	t.Parallel()
	spy := &spyLimiter{allow: true}

	if err := newService(spy).Admit(context.Background(), "10.0.0.1"); err != nil {
		t.Fatalf("Admit = %v, want nil", err)
	}
	if len(spy.keys) != 1 || spy.keys[0] != "10.0.0.1" {
		t.Errorf("limiter asked about %v, want [10.0.0.1]", spy.keys)
	}
}

func TestAdmitRejects(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		clientIP string
		allow    bool
		want     error
	}{
		{
			name:     "a client over its limit",
			clientIP: "10.0.0.1",
			allow:    false,
			want:     boilerplate.ErrRateLimited,
		},
		{
			name:     "a request without a client ip",
			clientIP: "",
			allow:    true,
			want:     boilerplate.ErrNoClientIP,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := newService(&spyLimiter{allow: tc.allow}).Admit(context.Background(), tc.clientIP)
			if !errors.Is(err, tc.want) {
				t.Errorf("Admit = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestAdmitDoesNotAskTheLimiterWithoutAClientIP(t *testing.T) {
	t.Parallel()
	spy := &spyLimiter{allow: true}

	_ = newService(spy).Admit(context.Background(), "")

	if len(spy.keys) != 0 {
		t.Errorf("limiter asked about %v, want no call", spy.keys)
	}
}
