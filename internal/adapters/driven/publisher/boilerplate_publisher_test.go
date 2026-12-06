package publisher

import (
	"context"
	"errors"
	"testing"
)

type fakeBroker struct{ err error }

func (b fakeBroker) Ping(context.Context) error { return b.err }

func TestBoilerplatePublisherReportsWhatTheBrokerPingReturns(t *testing.T) {
	t.Parallel()
	down := errors.New("no broker")
	tests := map[string]error{"up": nil, "down": down}
	for name, want := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := NewBoilerplatePublisher(fakeBroker{err: want})
			if got := p.Check(context.Background()); !errors.Is(got, want) {
				t.Errorf("Check() = %v, want %v", got, want)
			}
			if p.Name() != "KAFKA" {
				t.Errorf("Name() = %q, want KAFKA", p.Name())
			}
		})
	}
}
