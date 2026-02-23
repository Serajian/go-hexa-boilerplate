package hc

import "context"

type Driving interface {
	HC(ctx context.Context) map[string]string
}

type Driven interface {
	Name() string
	Check(ctx context.Context) error
}
