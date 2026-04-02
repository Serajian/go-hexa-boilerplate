package driven

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/diagnostics"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

type Repository struct {
	Diagnostics diagnostics.DrivenRepository
	Game        game.DrivenRepository
}

type Publisher struct {
	Diagnostics diagnostics.DrivenPublisher
	Game        game.DrivenPublisher
}

type MetricCollector struct {
	Diagnostics diagnostics.DrivenMetricCollector
}
