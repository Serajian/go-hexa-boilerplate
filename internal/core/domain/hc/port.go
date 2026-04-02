package hc

import "context"

type Driving interface {
	HC(ctx context.Context) map[string]string
}

type DrivenRepository interface {
	Name() string
	Check(ctx context.Context) error
}

type DrivenPublisher interface {
	Name() string
	Check(ctx context.Context) error
}
