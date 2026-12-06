// Package event holds the message handlers, one file per domain; each turns
// the messages of its domain's topics into use case calls.
package event

import "context"

// handlerFunc is the handler type the router takes (messaging.HandlerFunc),
// spelled in plain Go types: an alias, so this package imports neither the
// router nor the middleware.
type handlerFunc = func(ctx context.Context, key, value []byte, headers map[string]string) error
