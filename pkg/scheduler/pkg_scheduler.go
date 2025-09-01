package scheduler

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"boilerplate/config"
	"boilerplate/pkg/logger"
)

// TODO: fix this
type Task struct {
	name        string
	run         func(context.Context)
	matchFn     func(time.Time) bool
	noOverlap   bool
	runningFlag int32
}

type Scheduler struct {
	ticker    *time.Ticker
	tickEvery time.Duration
	stop      chan struct{}
	stopOnce  sync.Once
	// container *presentation.Containers
	tasks   []Task
	traceID string
	loc     *time.Location
}

func NewScheduler(ctx context.Context,

// container *presentation.Containers
) *Scheduler {
	traceID := config.GetTraceID(ctx)
	loc, _ := time.LoadLocation("Asia/Tehran")

	s := &Scheduler{
		stop: make(chan struct{}),
		// container: container,
		tasks:     []Task{},
		traceID:   traceID,
		tickEvery: time.Second,
		loc:       loc,
	}
	s.registerTasks()

	return s
}

func (s *Scheduler) Start(ctx context.Context) {
	if len(s.tasks) == 0 {
		logger.GetLogger().Info(&logger.Log{
			Event:   "scheduler",
			TraceID: s.traceID,
			Additional: map[string]interface{}{
				"tasks": 0,
				"msg":   "no tasks registered",
			},
		})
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

func (s *Scheduler) Stop() {
	s.stopOnce.Do(func() {
		close(s.stop)
		if s.ticker != nil {
			s.ticker.Stop()
		}
		logger.GetLogger().Warn(&logger.Log{
			Event:      "scheduler",
			TraceID:    s.traceID,
			Additional: map[string]interface{}{"msg": "scheduler stopped"},
		})
	})
}

func (s *Scheduler) tick(ctx context.Context, now time.Time) {
	for i := range s.tasks {
		t := &s.tasks[i]
		if t.matchFn(now) {
			if t.noOverlap && !atomic.CompareAndSwapInt32(&t.runningFlag, 0, 1) {
				continue
			}
			go func(tt *Task) {
				defer func() {
					if tt.noOverlap {
						atomic.StoreInt32(&tt.runningFlag, 0)
					}
					if r := recover(); r != nil {
						logger.GetLogger().Error(&logger.Log{
							Event:   "scheduler_panic",
							Error:   fmt.Errorf("task %s panic: %v", tt.name, r),
							TraceID: s.traceID,
						})
					}
				}()

				taskCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
				defer cancel()

				start := time.Now()
				tt.run(taskCtx)

				logger.GetLogger().Info(&logger.Log{
					Event:   "scheduler",
					TraceID: s.traceID,
					Additional: map[string]interface{}{
						"finished_task": tt.name,
						"duration":      time.Since(start).String(),
					},
				})
			}(t)
		}
	}
}

func (s *Scheduler) registerTasks() {
	if !config.Get().AppConfig.IsMaster {
		return
	}

	logger.GetLogger().Info(&logger.Log{
		Event:      "scheduler",
		TraceID:    s.traceID,
		Additional: map[string]interface{}{"msg": "scheduler registered on master"},
	})

	// Daily Task
	s.everyDayAt("daily-store-record", 7, 0, func(jobCtx context.Context) {
		// TODO: ...
	})

	// Weekly Task
	s.everyWeekdayAt("weekly-task", time.Friday, 8, 10, func(jobCtx context.Context) {
		// TODO: ...
	})

	// Custom Task (every 3 minutes)
	s.custom("",
		func(t time.Time) bool { return t.Minute()%3 == 0 && t.Second() == 2 },
		func(jobCtx context.Context) {
			// TODO: ...
		})
}

// ---------- Helpers ----------

func (s *Scheduler) custom(name string, matchFn func(time.Time) bool, job func(context.Context)) {
	s.tasks = append(s.tasks, Task{
		name:      name,
		run:       job,
		matchFn:   matchFn,
		noOverlap: true,
	})
}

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
				t.Second() < int(s.tickEvery/time.Second)+1
		},
		noOverlap: true,
	})
}

func (s *Scheduler) everyDayAt(name string, hour, minute int, job func(context.Context)) {
	s.tasks = append(s.tasks, Task{
		name: name,
		run:  job,
		matchFn: func(t time.Time) bool {
			return t.Hour() == hour &&
				t.Minute() == minute &&
				t.Second() < int(s.tickEvery/time.Second)+1
		},
		noOverlap: true,
	})
}
