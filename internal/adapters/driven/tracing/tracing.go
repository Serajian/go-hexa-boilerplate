// Package tracing implements boilerplate.DrivenTracer on top of
// internal/infrastructure/traceid.
package tracing

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

type Tracer struct{}

func (Tracer) Start(ctx context.Context, incoming string) (context.Context, string) {
	id := traceid.FromHeader(incoming) // a new id when incoming is empty or malformed
	return traceid.Set(ctx, id), id
}

var _ boilerplate.DrivenTracer = Tracer{}
