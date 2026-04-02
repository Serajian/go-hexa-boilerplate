package infrastructure

import "context"

// Database defines the interface for dbPO operations.
type Database interface {
	Connect(ctx context.Context) error
	Close(ctx context.Context) error
	RunMigrations(ctx context.Context) error
	Ping(ctx context.Context) error
}
