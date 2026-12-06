// Package publisher implements the domains' DrivenEventPublisher ports on top
// of the message queue: one <domain>_publisher.go per domain, all sharing the
// producer seam below.
package publisher

import "context"

// producer is what every publisher of this package needs from the message
// queue. It is declared once, here, so a new domain's publisher reuses it and
// deleting one domain's file never takes it away.
type producer interface {
	Produce(ctx context.Context, topic, key string, msg any) error
}
