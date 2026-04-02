package driven

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/hc"
)

type Repository struct {
	Hc   hc.DrivenRepository
	Game game.DrivenRepository
}

type Publisher struct {
	Hc   hc.DrivenPublisher
	Game game.DrivenPublisher
}

type MetricCollector struct{}
