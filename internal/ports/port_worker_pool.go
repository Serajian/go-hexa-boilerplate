package ports

import "context"

type Job interface {
	Execute(ctx context.Context) error
}

type WorkerPool interface {
	Start(ctx context.Context)
	Submit(job Job)
	Stop(ctx context.Context)
}
