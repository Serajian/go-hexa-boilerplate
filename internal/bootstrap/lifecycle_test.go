package bootstrap

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

// journal records what the components and closers did, in order.
type journal struct {
	mu     sync.Mutex
	events []string
}

func (j *journal) add(event string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.events = append(j.events, event)
}

func (j *journal) list() []string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return slices.Clone(j.events)
}

// untilCancelled stands for a consumer or a listener: it stops when ctx is done.
func untilCancelled(j *journal, name string) component {
	return component{name: name, run: func(ctx context.Context) error {
		<-ctx.Done()
		j.add("stopped " + name)
		return nil
	}}
}

// untilStopped stands for an HTTP server: ctx does not stop it, stop does.
func untilStopped(j *journal, name string) component {
	stopped := make(chan struct{})
	return component{
		name: name,
		run: func(context.Context) error {
			<-stopped
			j.add("stopped " + name)
			return nil
		},
		stop: func(context.Context) error {
			close(stopped)
			return nil
		},
	}
}

func closing(j *journal, name string) closer {
	return closer{name: name, close: func(context.Context) error {
		j.add("closed " + name)
		return nil
	}}
}

// started returns a ctx and a cancel that stands for the shutdown signal.
func started(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return ctx, cancel
}

func TestRunStopsEveryComponentBeforeClosingAnything(t *testing.T) {
	t.Parallel()
	j := &journal{}
	ctx, signal := started(t)
	signal()

	err := runAll(ctx, logger.Nop(), time.Minute,
		[]component{untilStopped(j, "http"), untilCancelled(j, "consumer")},
		[]closer{closing(j, "producer"), closing(j, "db")},
	)
	if err != nil {
		t.Fatalf("runAll after a shutdown signal = %v, want nil", err)
	}

	got := j.list()
	if len(got) != 4 {
		t.Fatalf("events = %v, want 2 stops then 2 closes", got)
	}
	for _, e := range got[:2] {
		if !strings.HasPrefix(e, "stopped ") {
			t.Errorf("events = %v, want both components stopped before any closer runs", got)
		}
	}
	if !slices.Equal(got[2:], []string{"closed producer", "closed db"}) {
		t.Errorf("closers ran as %v, want producer then db, in the order given", got[2:])
	}
}

func TestRunShutsEverythingDownWhenOneComponentFails(t *testing.T) {
	t.Parallel()
	j := &journal{}
	ctx, _ := started(t) // no shutdown signal: the failure alone must stop the app
	boom := errors.New("port in use")

	err := runAll(ctx, logger.Nop(), time.Minute,
		[]component{
			{name: "http", run: func(context.Context) error { return boom }},
			untilCancelled(j, "consumer"),
		},
		[]closer{closing(j, "db")},
	)

	if !errors.Is(err, boom) {
		t.Errorf("runAll = %v, want it to return the failing component's error", err)
	}
	if !slices.Equal(j.list(), []string{"stopped consumer", "closed db"}) {
		t.Errorf("events = %v, want the other component stopped and the closer run", j.list())
	}
}

func TestRunTreatsAPanicLikeAFailure(t *testing.T) {
	t.Parallel()
	j := &journal{}
	ctx, _ := started(t)

	err := runAll(ctx, logger.Nop(), time.Minute,
		[]component{
			{name: "scheduler", run: func(context.Context) error { panic("nil map") }},
			untilCancelled(j, "consumer"),
		},
		nil,
	)

	if err == nil || !strings.Contains(err.Error(), "scheduler") ||
		!strings.Contains(err.Error(), "nil map") {
		t.Errorf("runAll = %v, want an error naming the component and what it panicked with", err)
	}
	if !slices.Equal(j.list(), []string{"stopped consumer"}) {
		t.Errorf("events = %v, want the other component stopped", j.list())
	}
}

func TestRunTreatsAComponentThatEndsOnItsOwnAsAFailure(t *testing.T) {
	t.Parallel()
	ctx, _ := started(t)

	err := runAll(ctx, logger.Nop(), time.Minute,
		[]component{{name: "consumer", run: func(context.Context) error { return nil }}},
		nil,
	)

	if err == nil || !strings.Contains(err.Error(), "consumer") {
		t.Errorf("runAll = %v, want an error: a component must run until it is stopped", err)
	}
}

func TestRunGivesUpWaitingAfterTheTimeoutAndStillCloses(t *testing.T) {
	t.Parallel()
	j := &journal{}
	ctx, signal := started(t)
	stuck := make(chan struct{})
	t.Cleanup(func() { close(stuck) })
	signal()

	err := runAll(ctx, logger.Nop(), time.Millisecond,
		[]component{{name: "job", run: func(context.Context) error { <-stuck; return nil }}},
		[]closer{closing(j, "db")},
	)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("runAll = %v, want a deadline error for the component that never stopped", err)
	}
	if !slices.Equal(j.list(), []string{"closed db"}) {
		t.Errorf("events = %v, want the closers run even after the timeout", j.list())
	}
}

func TestRunReportsEveryCloserError(t *testing.T) {
	t.Parallel()
	ctx, signal := started(t)
	signal()
	first, second := errors.New("flush failed"), errors.New("db close failed")

	err := runAll(ctx, logger.Nop(), time.Minute, nil, []closer{
		{name: "producer", close: func(context.Context) error { return first }},
		{name: "db", close: func(context.Context) error { return second }},
	})

	if !errors.Is(err, first) || !errors.Is(err, second) {
		t.Errorf("runAll = %v, want both closer errors, not only the first", err)
	}
}
