package stepdebug

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/Serajian/go-hexa-boilerplate/pkg/traceid"
)

type Step struct {
	Name   string `json:"name"`
	Status string `json:"status"`          // "passed" | "failed"
	Error  string `json:"error,omitempty"` // Only set if failed
}

type Tracker struct {
	ctx       context.Context
	eventName string
	total     int
	passed    int
	failed    int
	steps     []Step
	traceID   string
}

// NewTracker initializes a new debug tracker
func NewTracker(ctx context.Context, eventName string, totalSteps int) *Tracker {
	traceID := traceid.Get(ctx)
	return &Tracker{
		ctx:       ctx,
		eventName: eventName,
		total:     totalSteps,
		traceID:   traceID,
		steps:     []Step{},
	}
}

// Step marks one step as passed
func (t *Tracker) Step(name string) {
	t.passed++
	t.steps = append(t.steps, Step{Name: name, Status: "passed"})
}

// FailStep marks one step as failed and records the error message
func (t *Tracker) FailStep(name string, err error) {
	t.failed++
	step := Step{Name: name, Status: "failed"}
	if err != nil {
		step.Error = err.Error()
	}
	t.steps = append(t.steps, step)
}

// Done logs the final state when function exits (use with defer)
func (t *Tracker) Done() {
	logger.Debug(
		t.eventName,
		"has_fail",
		t.failed > 0,
		"is_finish",
		t.passed == t.total,
		"total",
		t.total,
		"passed",
		t.passed,
		"failed",
		t.failed,
		"steps",
		t.steps,
	)
}
