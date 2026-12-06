package driven

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

type Repository struct {
	Boilerplate []boilerplate.DrivenHealthChecker // one per store: Postgres, Redis
	Game        game.DrivenRepository
}

type Publisher struct {
	Boilerplate boilerplate.DrivenHealthChecker // the message queue
	Game        game.DrivenEventPublisher
	DeadLetters boilerplate.DrivenDeadLetters // the messages the app failed to handle
}

type MetricCollector struct {
	Boilerplate boilerplate.DrivenMetricCollector
}

type RateLimiter struct {
	Boilerplate boilerplate.DrivenRateLimiter
}
