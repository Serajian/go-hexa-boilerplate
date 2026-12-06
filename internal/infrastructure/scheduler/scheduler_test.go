package scheduler

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

// waitLimit bounds how long a test waits for something that should happen at
// once; it is a failure ceiling, not a sleep.
const waitLimit = 5 * time.Second

func newTestScheduler(t *testing.T, enabled bool) *Scheduler {
	t.Helper()
	s, err := newScheduler(time.UTC, enabled, logger.Nop())
	if err != nil {
		t.Fatalf("newScheduler: %v", err)
	}
	return s
}

func TestARegisteredJobRunsWithItsOwnDeadline(t *testing.T) {
	t.Parallel()
	s := newTestScheduler(t, true)
	hasDeadline := make(chan bool, 1)
	err := s.Every("probe", time.Millisecond, func(ctx context.Context) error {
		_, ok := ctx.Deadline()
		select {
		case hasDeadline <- ok:
		default:
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Every: %v", err)
	}

	go s.Start(context.Background())
	defer func() { _ = s.Stop() }()

	select {
	case ok := <-hasDeadline:
		if !ok {
			t.Error("job context has no deadline, want the per-job timeout")
		}
	case <-time.After(waitLimit):
		t.Fatal("job did not run")
	}
}

func TestStopWaitsForARunningJobToFinish(t *testing.T) {
	t.Parallel()
	s := newTestScheduler(t, true)
	started := make(chan struct{}, 1)
	var finished atomic.Bool
	err := s.Every("slow", time.Millisecond, func(ctx context.Context) error {
		select {
		case started <- struct{}{}:
		default:
		}
		<-ctx.Done() // cancelled by Stop
		finished.Store(true)
		return nil
	})
	if err != nil {
		t.Fatalf("Every: %v", err)
	}
	go s.Start(context.Background())

	select {
	case <-started:
	case <-time.After(waitLimit):
		t.Fatal("job did not start")
	}
	if err := s.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}

	if !finished.Load() {
		t.Error("Stop returned while the job was still running")
	}
}

func TestStartReturnsWhenTheContextIsCancelled(t *testing.T) {
	t.Parallel()
	s := newTestScheduler(t, true)
	ctx, cancel := context.WithCancel(context.Background())
	returned := make(chan struct{})

	go func() { s.Start(ctx); close(returned) }()
	cancel()

	select {
	case <-returned:
	case <-time.After(waitLimit):
		t.Fatal("Start did not return after the context was cancelled")
	}
}

func TestStartOffTheMasterRunsNothingAndReturnsWhenCtxIsDone(t *testing.T) {
	t.Parallel()
	logged := make(chan struct{})
	log, err := logger.New(logger.Config{Level: "info", Out: signalWriter(logged)})
	if err != nil {
		t.Fatal(err)
	}
	s, err := newScheduler(time.UTC, false, log)
	if err != nil {
		t.Fatalf("newScheduler: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	returned := make(chan struct{})

	go func() { s.Start(ctx); close(returned) }()

	<-logged // Start is past its log line: the old code returned right here
	select {
	case <-returned:
		t.Fatal("Start returned before ctx was done; the app would read it as a failure")
	default:
	}
	cancel()
	select {
	case <-returned:
	case <-time.After(waitLimit):
		t.Fatal("Start did not return after ctx was done on a non-master instance")
	}
}

func TestCronRejectsAnInvalidExpression(t *testing.T) {
	t.Parallel()
	s := newTestScheduler(t, true)

	if err := s.Cron("broken", "not a cron line", func(context.Context) error { return nil }); err == nil {
		t.Error("Cron accepted an invalid expression")
	}
}

// signalWriter closes ch on the first write.
type signalWriter chan struct{}

func (w signalWriter) Write(b []byte) (int, error) {
	select {
	case <-w:
	default:
		close(w)
	}
	return len(b), nil
}
