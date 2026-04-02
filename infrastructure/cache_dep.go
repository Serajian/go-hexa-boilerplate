package infrastructure

import "context"

type Cache interface {
	Close(ctx context.Context)
}
