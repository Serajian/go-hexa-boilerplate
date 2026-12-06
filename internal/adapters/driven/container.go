package driven

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

type Repository struct {
	Boilerplate boilerplate.DrivenRepository
	Game        game.DrivenRepository
}

type Publisher struct {
	Boilerplate boilerplate.DrivenPublisher
	Game        game.DrivenEventPublisher
}

type MetricCollector struct {
	Boilerplate boilerplate.DrivenMetricCollector
}

type RateLimiter struct {
	Boilerplate boilerplate.DrivenRateLimiter
}
