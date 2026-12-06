// Package jobs is the driving adapter for time: each job runs a use case on a
// schedule. It declares the scheduler methods and the use case methods it needs
// as its own interfaces; bootstrap passes the scheduler engine
// (internal/infrastructure/scheduler) and the use cases.
package jobs

import (
	"context"
	"fmt"
	"time"
)

const healthCheckEvery = 5 * time.Minute

// registrar is the part of the scheduler engine these jobs use.
type registrar interface {
	Every(name string, interval time.Duration, run func(context.Context) error) error
}

// healthChecker is the health use case method the health-check job calls.
type healthChecker interface {
	Check(ctx context.Context) (bool, map[string]string)
}

// tracer is the tracing use case method every run starts with.
type tracer interface {
	Start(ctx context.Context, incoming string) (context.Context, string)
}

type Jobs struct {
	health healthChecker
	tracer tracer
}

func New(health healthChecker, tr tracer) *Jobs {
	return &Jobs{health: health, tracer: tr}
}

// Register adds every job to the scheduler.
func (j *Jobs) Register(r registrar) error {
	return r.Every("health-check", healthCheckEvery, j.traced(j.checkHealth))
}

// traced gives every run of a job its own trace id: a run is a unit of work,
// like a request.
func (j *Jobs) traced(run func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		ctx, _ = j.tracer.Start(ctx, "")
		return run(ctx)
	}
}

// checkHealth fails, and so gets logged by the scheduler, while a dependency
// is down.
func (j *Jobs) checkHealth(ctx context.Context) error {
	healthy, status := j.health.Check(ctx)
	if !healthy {
		return errUnhealthy.Wrap(fmt.Errorf("dependencies: %v", status))
	}
	return nil
}
