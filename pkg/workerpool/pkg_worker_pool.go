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

	totalJobs int64
	doneJobs  int64
	startTime time.Time
	startOnce sync.Once
}

func NewWorkerPool(cfg config.WorkerPoolConfig) *WorkerPool {
	return &WorkerPool{
		jobQueue:   make(chan ports.Job, cfg.QueueSize),
		workerNum:  cfg.WorkerNum,
		stopSignal: make(chan struct{}),
		retryDelay: time.Duration(cfg.RetryDelay),
		retryMax:   cfg.RetryMax,
	}
}

func (wp *WorkerPool) worker(id int, ctx context.Context) {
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
				if err := job.Execute(ctx); err == nil {
					done := atomic.AddInt64(&wp.doneJobs, 1)
					total := atomic.LoadInt64(&wp.totalJobs)
					if done == total {
						elapsed := time.Since(wp.startTime)
						logMap := map[string]interface{}{
							"total jobs":  total,
							"done jobs":   done,
							"missed jobs": total - done,
							"duration":    elapsed,
						}

						logger.GetLogger().Info(&logger.Log{
							Event:      "worker pool",
							Error:      nil,
							TraceID:    traceID,
							Additional: logMap,
						})
					}
				} else {
					logger.GetLogger().Error(&logger.Log{
						Event:      "worker pool",
						Error:      errors.New("job error"),
						TraceID:    traceID,
						Additional: map[string]interface{}{"worker_id": id},
					})
				}
			}
		}
	}
}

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
		go wp.worker(i, ctx)
	}
}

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

var _ ports.WorkerPool = (*WorkerPool)(nil)
