// Package middleware wraps message handlers with what every message needs
// before its handler runs.
package middleware

import "context"

// HandlerFunc handles one consumed message. It is the type the router in
// infrastructure takes (messaging.HandlerFunc), spelled in plain Go types: an
// alias, so the two are one type and neither package imports the other.
type HandlerFunc = func(ctx context.Context, key, value []byte, headers map[string]string) error

// Middleware wraps a handler with work done before or after it.
type Middleware = func(HandlerFunc) HandlerFunc
