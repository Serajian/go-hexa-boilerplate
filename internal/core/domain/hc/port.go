package hc

import "context"

type Driven interface {
	Name() string
	Check(ctx context.Context) error
}

type Driving interface {
	HC(ctx context.Context) map[string]string
}
