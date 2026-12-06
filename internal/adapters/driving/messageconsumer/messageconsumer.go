// Package messageconsumer is the driving Kafka adapter. It registers its
// routes, each behind its middleware, on the router infrastructure built, and
// its handlers call use cases. It never sees the Kafka client.
package messageconsumer

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer/event"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer/middleware"
)

// router is what Register needs from the router infrastructure built: one
// handler per topic.
type router interface {
	Handle(topic string, h middleware.HandlerFunc)
}

// Topics names the topics the handlers read, one group per domain; bootstrap
// converts each group from config.
type Topics struct {
	Game event.GameTopics
}

// Register mounts every route on r. Call it before the consumer starts.
func Register(r router, usecases *driving.Container, topics Topics) {
	base := []middleware.Middleware{
		middleware.TraceID(usecases.Tracing),
	}
	handle := func(topic string, h middleware.HandlerFunc) {
		r.Handle(topic, chain(h, base))
	}

	event.NewGameHandler(usecases.GameEvents, topics.Game).RegisterRoutes(handle)
}

// chain wraps h in mws, the first one outermost.
func chain(h middleware.HandlerFunc, mws []middleware.Middleware) middleware.HandlerFunc {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
