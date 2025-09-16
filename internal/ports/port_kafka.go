package ports

import (
	"context"
)

type Producer interface {
	Produce(ctx context.Context, topic string, msg interface{}) error
}
