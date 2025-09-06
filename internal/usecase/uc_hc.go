package usecase

import (
	"context"

	"boilerplate/internal/ports"
)

type HealthCheckUseCase struct {
	checkers []ports.HealthChecker
}

func NewCheckHealth(checkers ...ports.HealthChecker) *HealthCheckUseCase {
	return &HealthCheckUseCase{checkers: checkers}
}

func (uc *HealthCheckUseCase) Execute(ctx context.Context) map[string]string {
	results := make(map[string]string)

	for _, c := range uc.checkers {
		if err := c.Check(ctx); err != nil {
			results[c.Name()] = err.Error()
		} else {
			results[c.Name()] = "OK"
		}
	}
	return results
}
