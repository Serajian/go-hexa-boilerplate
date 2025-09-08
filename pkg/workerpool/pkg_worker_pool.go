package workerpool

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"boilerplate/config"
	"boilerplate/internal/ports"
	"boilerplate/pkg/logger"
)

// WorkerPool manages a pool of workers to execute jobs concurrently.
type WorkerPool struct {
	jobQueue   chan ports.Job
	workerNum  int
	wg         sync.WaitGroup
	stopOnce   sync.Once
	stopSignal chan struct{}

	// retryDelay: time between every try
	retryDelay time.Duration
	// retryMax: number of retry before drop job
	retryMax int

	totalJobs  int64
	doneJobs   int64
	missedJobs int64
	startTime  time.Time
	startOnce  sync.Once
}

// NewWorkerPool creates a new WorkerPool with the given configuration.
func NewWorkerPool(cfg config.WorkerPoolConfig) *WorkerPool {
	return &WorkerPool{
		jobQueue:   make(chan ports.Job, cfg.QueueSize),
		workerNum:  cfg.WorkerNum,
		stopSignal: make(chan struct{}),
		retryDelay: time.Duration(cfg.RetryDelay),
		retryMax:   cfg.RetryMax,
	}
}

// worker is an internal function that continuously executes jobs from the queue.
func (wp *WorkerPool) worker(ctx context.Context, id int) {
	traceID := config.GetTraceID(ctx)

	defer wp.wg.Done()

	for {
		select {
		case <-ctx.Done():
			logger.GetLogger().Error(&logger.Log{
				Event:      "worker pool",
				Error:      ctx.Err(),
				TraceID:    traceID,
				Additional: map[string]interface{}{"msg": "cancel ctx", "worker_id": id},
			})
			return
		case <-wp.stopSignal:
			logger.GetLogger().Error(&logger.Log{
				Event:      "worker pool",
				Error:      errors.New("stop signal received"),
				TraceID:    traceID,
				Additional: map[string]interface{}{"msg": "stopping... ", "worker_id": id},
			})
			return
		case job, ok := <-wp.jobQueue:
			if !ok {
				return
			}

			if job != nil {
				func(j ports.Job) {
					defer func() {
						if r := recover(); r != nil {
							logger.GetLogger().Error(&logger.Log{
								Event: "workerpool_panic",
								Error: fmt.Errorf(
									"job panicked: %v\n%s",
									r,
									string(debug.Stack()),
								),
								TraceID:    traceID,
								Additional: map[string]any{"worker_id": id},
							})
						}
					}()

					if err := j.Execute(ctx); err == nil {
						done := atomic.AddInt64(&wp.doneJobs, 1)
						total := atomic.LoadInt64(&wp.totalJobs)
						if done == total {
							wp.finishCycle(traceID)
						}
					} else {
						atomic.AddInt64(&wp.missedJobs, 1)
						logger.GetLogger().Error(&logger.Log{
							Event:      "worker pool",
							Error:      err,
							TraceID:    traceID,
							Additional: map[string]any{"worker_id": id},
						})
					}
				}(job)
			}

		}
	}
}

// Start launches the worker pool and starts the specified number of workers.
func (wp *WorkerPool) Start(ctx context.Context) {
	traceID := config.GetTraceID(ctx)
	logger.GetLogger().Info(&logger.Log{
		Event:      "worker pool start",
		Error:      nil,
		TraceID:    traceID,
		Additional: map[string]interface{}{"msg": "starting...", "worker_num": wp.workerNum},
	})

	for i := 0; i < wp.workerNum; i++ {
		wp.wg.Add(1)
		go wp.worker(ctx, i)
	}
}

// Submit adds a job to the worker pool for execution.
// If the job queue is full, it retries according to retryMax and retryDelay.
func (wp *WorkerPool) Submit(job ports.Job) {
	if job == nil {
		return
	}

	wp.startOnce.Do(func() {
		wp.startTime = time.Now()
	})

	atomic.AddInt64(&wp.totalJobs, 1)

	for i := 0; i < wp.retryMax; i++ {
		select {
		case wp.jobQueue <- job:
			return
		default:
			time.Sleep(wp.retryDelay)
		}
	}
}

// Stop gracefully shuts down the worker pool and waits for all workers to finish.
func (wp *WorkerPool) Stop(ctx context.Context) {
	traceID := config.GetTraceID(ctx)

	defer func() {
		if err := recover(); err != nil {
			logger.GetLogger().Warn(&logger.Log{
				Event:      "worker pool",
				Error:      fmt.Errorf("%v\n%s", err, string(debug.Stack())),
				TraceID:    traceID,
				Additional: nil,
			})
		}
	}()
	wp.stopOnce.Do(func() {
		close(wp.stopSignal)
		close(wp.jobQueue)
		wp.wg.Wait()
	})
}

// helper

func (wp *WorkerPool) resetStats() {
	atomic.StoreInt64(&wp.totalJobs, 0)
	atomic.StoreInt64(&wp.doneJobs, 0)
	atomic.StoreInt64(&wp.missedJobs, 0)
	wp.startTime = time.Time{}
	wp.startOnce = sync.Once{}
}

func (wp *WorkerPool) finishCycle(traceID string) {
	elapsed := time.Since(wp.startTime).String()
	total := atomic.LoadInt64(&wp.totalJobs)
	done := atomic.LoadInt64(&wp.doneJobs)
	missed := atomic.LoadInt64(&wp.missedJobs)

	logger.GetLogger().Info(&logger.Log{
		Event:   "worker pool",
		TraceID: traceID,
		Additional: map[string]any{
			"total_jobs":  total,
			"done_jobs":   done,
			"missed_jobs": missed,
			"duration":    elapsed,
		},
	})

	wp.resetStats()
}

// Ping implements the WorkerPool interface check at compile-time.
var _ ports.WorkerPool = (*WorkerPool)(nil)
