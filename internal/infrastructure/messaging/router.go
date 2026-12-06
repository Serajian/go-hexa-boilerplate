package messaging

import (
	"context"
	"fmt"
	"maps"
	"slices"
)

// HandlerFunc handles one consumed message. It is an alias of a function type
// made of plain Go types, so the driving adapter declares the same alias and
// registers its handlers here without importing this package, the way HTTP
// handlers share http.Handler with the router.
type HandlerFunc = func(ctx context.Context, key, value []byte, headers map[string]string) error

// Router sends each consumed message to the handler registered for its topic,
// as http.ServeMux does for request paths.
type Router struct {
	routes map[string]HandlerFunc
}

func NewRouter() *Router {
	return &Router{routes: make(map[string]HandlerFunc)}
}

// Handle registers h for topic. Like http.ServeMux, it panics when the topic
// already has a handler: two routes for one topic is a wiring bug, and
// bootstrap registers every route before anything starts.
func (r *Router) Handle(topic string, h HandlerFunc) {
	if _, taken := r.routes[topic]; taken {
		panic(fmt.Sprintf("messaging: topic %q is routed twice", topic))
	}
	r.routes[topic] = h
}

// Topics lists the routed topics; the consumer subscribes to these and nothing
// else.
func (r *Router) Topics() []string {
	return slices.Sorted(maps.Keys(r.routes))
}

// Dispatch hands a message to the handler of its topic.
func (r *Router) Dispatch(
	ctx context.Context,
	topic string,
	key, value []byte,
	headers map[string]string,
) error {
	h, ok := r.routes[topic]
	if !ok {
		return fmt.Errorf("messaging: no handler for topic %q", topic)
	}
	return h(ctx, key, value, headers)
}
