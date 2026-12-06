package messageconsumer

import (
	"slices"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer/event"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer/middleware"
)

// spyRouter records the topics it is given a handler for.
type spyRouter struct{ topics []string }

func (s *spyRouter) Handle(topic string, _ middleware.HandlerFunc) {
	s.topics = append(s.topics, topic)
}

func TestRegisterMountsEveryTopicOnce(t *testing.T) {
	t.Parallel()
	r := &spyRouter{}

	Register(r, &driving.Container{}, Topics{Game: event.GameTopics{Created: "game.created"}})

	if !slices.Equal(r.topics, []string{"game.created"}) {
		t.Errorf("mounted topics %q, want [game.created]", r.topics)
	}
}
