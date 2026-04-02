package scheduler

import (
	"context"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/config"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
)

// TODO: fix this

// Task represents a scheduled job with its execution rules.
type Task struct {
	name        string                // name of the task
	run         func(context.Context) // function to execute
	matchFn     func(time.Time) bool  // function to check if it's time to run
	noOverlap   bool                  // prevent overlapping runs
	runningFlag int32                 // atomic flag to prevent overlap
	lastRun     time.Time
}

// Scheduler manages the execution of scheduled tasks at specific times or intervals.
type Scheduler struct {
	ticker    *time.Ticker   // ticker for triggering tasks
	tickEvery time.Duration  // frequency of ticks
	stop      chan struct{}  // signal channel to stop scheduler
	stopOnce  sync.Once      // ensure stop runs once
	tasks     []Task         // registered tasks
	loc       *time.Location // timezone for task execution
	// container *presentation.Containers
}

// NewScheduler creates a new Scheduler instance and registers default tasks.
func NewScheduler(_ context.Context,

// container *presentation.Containers
) *Scheduler {
	loc, _ := time.LoadLocation("Asia/Tehran")

	s := &Scheduler{
		stop: make(chan struct{}),
		// container: container,
		tasks:     []Task{},
		tickEvery: time.Second,
		loc:       loc,
	}
	s.registerTasks()

	return s
}

// Start begins executing registered tasks based on their schedules.
func (s *Scheduler) Start(ctx context.Context) {
	if len(s.tasks) == 0 {
		logger.From(ctx).Info("no tasks registered")
		return
	}

	s.ticker = time.NewTicker(s.tickEvery)

	go func() {
		defer s.ticker.Stop()
		for {
			select {
			case now := <-s.ticker.C:
				s.tick(ctx, now.In(s.loc))
			case <-s.stop:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}

// Stop halts the scheduler and releases its resources.
func (s *Scheduler) Stop(ctx context.Context) {
	s.stopOnce.Do(func() {
		close(s.stop)
		if s.ticker != nil {
			s.ticker.Stop()
		}
		logger.From(ctx).Warn("scheduler stopped")
	})
}

// tick checks all registered tasks and runs those that match the current time.
func (s *Scheduler) tick(ctx context.Context, now time.Time) {
	for i := range s.tasks {
		t := &s.tasks[i]
		if t.matchFn(now) {
			if !t.lastRun.IsZero() &&
				t.lastRun.Truncate(time.Second).Equal(now.Truncate(time.Second)) {
				continue
			}
			t.lastRun = now.Truncate(time.Second)
			if t.noOverlap && !atomic.CompareAndSwapInt32(&t.runningFlag, 0, 1) {
				continue
			}
			go func(tt *Task) {
				defer func() {
					if tt.noOverlap {
						atomic.StoreInt32(&tt.runningFlag, 0)
					}
					if r := recover(); r != nil {
						logger.From(ctx).
							Error("scheduler panic", "task", tt.name, "stack", string(debug.Stack()), "r", r)
					}
				}()

				taskCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
				defer cancel()

				start := time.Now()
				tt.run(taskCtx)

				logger.From(ctx).
					Info("scheduler finished task", "name", tt.name, "duration", time.Since(start).String())
			}(t)
		}
	}
}

// registerTasks defines and registers default scheduled tasks for the app.
func (s *Scheduler) registerTasks() {
	if !config.App().IsMaster() {
		return
	}

	logger.Info("scheduler registered on master")

	// Daily Task
	s.everyDayAt("daily-store-record", 7, 0, func(_ context.Context) {
		// TODO: ...
	})

	// Weekly Task
	s.everyWeekdayAt("weekly-task", time.Friday, 8, 10, func(_ context.Context) {
		// TODO: ...
	})

	// Custom Task (every 3 minutes)
	s.custom("",
		func(t time.Time) bool { return t.Minute()%3 == 0 && t.Second() == 2 },
		func(_ context.Context) {
			// TODO: ...
		})
}

// ---------- Helpers ----------
// custom registers a custom task with a match function.
func (s *Scheduler) custom(name string, matchFn func(time.Time) bool, job func(context.Context)) {
	s.tasks = append(s.tasks, Task{
		name:      name,
		run:       job,
		matchFn:   matchFn,
		noOverlap: true,
	})
}

// everyWeekdayAt registers a task to run on a specific weekday and time.
func (s *Scheduler) everyWeekdayAt(
	name string,
	weekday time.Weekday,
	hour, minute int,
	job func(context.Context),
) {
	s.tasks = append(s.tasks, Task{
		name: name,
		run:  job,
		matchFn: func(t time.Time) bool {
			return t.Weekday() == weekday &&
				t.Hour() == hour &&
				t.Minute() == minute &&
				t.Second() == 0
		},
		noOverlap: true,
	})
}

// everyDayAt registers a task to run every day at a specific time.
func (s *Scheduler) everyDayAt(name string, hour, minute int, job func(context.Context)) {
	s.tasks = append(s.tasks, Task{
		name: name,
		run:  job,
		matchFn: func(t time.Time) bool {
			return t.Hour() == hour &&
				t.Minute() == minute &&
				t.Second() == 0
		},
		noOverlap: true,
	})
}
