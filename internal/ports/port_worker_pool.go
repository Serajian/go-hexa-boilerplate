package ports

import "context"

// Job defines the interface for a job that can be executed.
type Job interface {
	Execute(ctx context.Context) error
}

// WorkerPool defines the interface for a worker pool that manages job execution.
type WorkerPool interface {
	Start(ctx context.Context)
	Submit(job Job)
	Stop(ctx context.Context)
}
