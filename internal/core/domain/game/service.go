package game

import (
	"context"
)

type Service struct {
	repo DrivenRepository
}

func NewService(repo DrivenRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Make(ctx context.Context, gameData *Entity) error {
	if err := gameData.Status.Validate(); err != nil {
		return err
	}
	return s.repo.Create(ctx, gameData)
}

func (s *Service) GetByID(ctx context.Context, id int) (*Entity, error) {
	return s.repo.ReadByID(ctx, id)
}

// EditByID applies the given changes to the stored game; fields left nil keep
// their current value.
func (s *Service) EditByID(ctx context.Context, id int, changes Changes) (*Entity, error) {
	current, err := s.repo.ReadByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := current.apply(changes); err != nil {
		return nil, err
	}
	return s.repo.UpdateByID(ctx, current)
}

func (s *Service) RemoveByID(ctx context.Context, id int) error {
	return s.repo.DeleteByID(ctx, id)
}
