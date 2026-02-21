package ports

import (
	"context"
)

type Producer interface {
	Produce(ctx context.Context, topic, key string, msg interface{}) error
}
