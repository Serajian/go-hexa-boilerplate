package jobs

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"
)

// spyRegistrar records what was registered.
type spyRegistrar struct {
	jobs  map[string]func(context.Context) error
	every map[string]time.Duration
}

func newSpyRegistrar() *spyRegistrar {
	return &spyRegistrar{
		jobs:  map[string]func(context.Context) error{},
		every: map[string]time.Duration{},
	}
}

func (r *spyRegistrar) Every(
	name string,
	interval time.Duration,
	run func(context.Context) error,
) error {
	r.jobs[name] = run
	r.every[name] = interval
	return nil
}

// countingTracer gives every trace a new id, carried by the context.
type countingTracer struct{ n int }

type traceKey struct{}

func (c *countingTracer) Start(ctx context.Context, _ string) (context.Context, string) {
	c.n++
	id := "t-" + strconv.Itoa(c.n)
	return context.WithValue(ctx, traceKey{}, id), id
}

type stubHealth struct{ healthy bool }

func (h stubHealth) Check(context.Context) (bool, map[string]string) {
	if h.healthy {
		return true, map[string]string{"postgres": "OK"}
	}
	return false, map[string]string{"postgres": "connection refused"}
}

func TestRegisterSchedulesTheHealthCheck(t *testing.T) {
	t.Parallel()
	r := newSpyRegistrar()

	if err := New(stubHealth{healthy: true}, &countingTracer{}).Register(r); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if r.every["health-check"] != healthCheckEvery {
		t.Errorf("health-check every %v, want %v", r.every["health-check"], healthCheckEvery)
	}
}

func TestHealthCheckJob(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		healthy bool
		want    error
	}{
		{name: "passes while healthy", healthy: true, want: nil},
		{name: "fails while a dependency is down", healthy: false, want: errUnhealthy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newSpyRegistrar()
			_ = New(stubHealth{healthy: tc.healthy}, &countingTracer{}).Register(r)

			err := r.jobs["health-check"](context.Background())

			if !errors.Is(err, tc.want) { // errors.Is(nil, nil) is true
				t.Errorf("health-check job = %v, want %v", err, tc.want)
			}
		})
	}
}

// ctxHealth records the trace id of each call.
type ctxHealth struct{ ids []string }

func (h *ctxHealth) Check(ctx context.Context) (bool, map[string]string) {
	id, _ := ctx.Value(traceKey{}).(string)
	h.ids = append(h.ids, id)
	return true, nil
}

func TestEveryJobRunGetsItsOwnTraceID(t *testing.T) {
	t.Parallel()
	h := &ctxHealth{}
	r := newSpyRegistrar()
	_ = New(h, &countingTracer{}).Register(r)

	_ = r.jobs["health-check"](context.Background())
	_ = r.jobs["health-check"](context.Background())

	if len(h.ids) != 2 || h.ids[0] == "" || h.ids[0] == h.ids[1] {
		t.Errorf("trace ids of two runs = %q, want two different non-empty ids", h.ids)
	}
}
