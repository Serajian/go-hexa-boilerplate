package infrastructure

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/config"
)

// Database defines the interface for dbPO operations.
type Database interface {
	Connect(ctx context.Context) error
	Close(ctx context.Context) error
	RunMigrations(ctx context.Context) error
	Ping(ctx context.Context) error
}

type Cache interface {
	Close(ctx context.Context)
}

type HTTPServer interface {
	Start(ctx context.Context, handler http.Handler, cfg *config.HTTPServerConfig) error
	Stop(ctx context.Context, cfg *config.HTTPServerConfig) error
}

// MessageQueueProducer defines the interface for produce message queue operations.
type MessageQueueProducer interface {
	Connect(ctx context.Context) error
	Close() error
	Produce(ctx context.Context, topic, key string, msg interface{}) error
}

// MessageQueueConsumer defines the interface for consume message queue operations.
type MessageQueueConsumer interface {
	Connect(ctx context.Context) error
	Close() error
	Consume(ctx context.Context) error
}
