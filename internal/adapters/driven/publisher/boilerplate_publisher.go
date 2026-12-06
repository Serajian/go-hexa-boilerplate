package publisher

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
)

// broker is what the app's health check needs from the message queue: only
// whether a broker answers. It is not the shared producer seam, so the event
// publishers are not asked for a method they never call.
type broker interface {
	Ping(ctx context.Context) error
}

// BoilerplatePublisher reports whether the message queue answers. It asks a
// broker for metadata and produces nothing, so a probe leaves no message.
type BoilerplatePublisher struct {
	broker broker
}

func NewBoilerplatePublisher(b broker) *BoilerplatePublisher {
	return &BoilerplatePublisher{broker: b}
}

func (p *BoilerplatePublisher) Name() string { return "KAFKA" }

func (p *BoilerplatePublisher) Check(ctx context.Context) error { return p.broker.Ping(ctx) }

var _ boilerplate.DrivenHealthChecker = (*BoilerplatePublisher)(nil)
