// Package scheduler runs jobs on time, on top of gocron. It knows nothing about
// what a job does: jobs are registered from outside (the driving adapter
// internal/adapters/driving/jobs) and wired in bootstrap.
package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"
	_ "time/tzdata" // LoadLocation must work in images without a zoneinfo database

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
)

// Scheduler runs registered jobs, on the master instance only. Every run gets
// its own deadline (jobTimeout), runs never overlap, and errors and panics are
// logged.
type Scheduler struct {
	cron    gocron.Scheduler
	enabled bool
	log     *logger.Logger

	stopped  chan struct{}
	stopOnce sync.Once
	stopErr  error
}

// New builds the scheduler from the app config: its timezone, and whether this
// instance is the master.
func New(log *logger.Logger) (*Scheduler, error) {
	app := config.App()
	loc, err := time.LoadLocation(app.Timezone)
	if err != nil {
		return nil, fmt.Errorf("scheduler: load timezone %q: %w", app.Timezone, err)
	}
	return newScheduler(loc, app.IsMaster, log)
}

func newScheduler(loc *time.Location, enabled bool, log *logger.Logger) (*Scheduler, error) {
	cron, err := gocron.NewScheduler(
		gocron.WithLocation(loc),
		gocron.WithStopTimeout(stopTimeout),
		gocron.WithGlobalJobOptions(
			gocron.WithSingletonMode(gocron.LimitModeReschedule),
			gocron.WithEventListeners(
				gocron.AfterJobRunsWithError(func(_ uuid.UUID, name string, err error) {
					log.Error(
						context.Background(),
						"scheduled job failed",
						"job",
						name,
						"error",
						err.Error(),
					)
				}),
				gocron.AfterJobRunsWithPanic(func(_ uuid.UUID, name string, recovered any) {
					log.Error(
						context.Background(),
						"scheduled job panicked",
						"job",
						name,
						"recover",
						recovered,
					)
				}),
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("scheduler: %w", err)
	}
	return &Scheduler{cron: cron, enabled: enabled, log: log, stopped: make(chan struct{})}, nil
}

// Every runs the job every interval.
func (s *Scheduler) Every(
	name string,
	interval time.Duration,
	run func(context.Context) error,
) error {
	return s.add(name, gocron.DurationJob(interval), run)
}

// DailyAt runs the job every day at hour:minute, in the scheduler's timezone.
func (s *Scheduler) DailyAt(name string, hour, minute uint, run func(context.Context) error) error {
	return s.add(
		name,
		gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(hour, minute, 0))),
		run,
	)
}

// WeeklyAt runs the job every week on day at hour:minute.
func (s *Scheduler) WeeklyAt(
	name string,
	day time.Weekday,
	hour, minute uint,
	run func(context.Context) error,
) error {
	return s.add(name, gocron.WeeklyJob(
		1,
		gocron.NewWeekdays(day),
		gocron.NewAtTimes(gocron.NewAtTime(hour, minute, 0)),
	), run)
}

// Cron runs the job on a standard five-field crontab line ("*/3 * * * *").
func (s *Scheduler) Cron(name, expr string, run func(context.Context) error) error {
	return s.add(name, gocron.CronJob(expr, false), run)
}

func (s *Scheduler) add(
	name string,
	def gocron.JobDefinition,
	run func(context.Context) error,
) error {
	task := gocron.NewTask(func(ctx context.Context) error { // gocron cancels ctx on Stop
		ctx, cancel := context.WithTimeout(ctx, jobTimeout)
		defer cancel()
		return run(ctx)
	})
	if _, err := s.cron.NewJob(def, task, gocron.WithName(name)); err != nil {
		return fmt.Errorf("scheduler: add job %q: %w", name, err)
	}
	return nil
}

// Start runs the jobs and blocks until ctx is cancelled or Stop is called; it
// returns only after running jobs have finished. Off the master it runs
// nothing but still blocks, so the app does not read its return as a failure.
func (s *Scheduler) Start(ctx context.Context) {
	if !s.enabled {
		s.log.Info(ctx, "scheduler disabled: not the master instance")
		select {
		case <-ctx.Done():
		case <-s.stopped:
		}
		return
	}
	s.cron.Start()
	s.log.Info(ctx, "scheduler started", "jobs", len(s.cron.Jobs()))

	select {
	case <-ctx.Done():
	case <-s.stopped:
	}
	if err := s.Stop(); err != nil {
		s.log.Error(ctx, "scheduler stop", "error", err.Error())
	}
}

// Stop cancels running jobs' contexts and waits for them (up to stopTimeout).
// It is safe to call more than once and from several goroutines; every call
// returns after the shutdown is done.
func (s *Scheduler) Stop() error {
	s.stopOnce.Do(func() {
		close(s.stopped)
		s.stopErr = s.cron.Shutdown()
	})
	return s.stopErr
}
