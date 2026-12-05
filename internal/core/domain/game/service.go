package game

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
)

type Service struct {
	repo DrivenRepository
	log  DrivenLogger
}

func NewService(repo DrivenRepository, log DrivenLogger) *Service {
	return &Service{repo: repo, log: log}
}

func (s *Service) Make(ctx context.Context, gameData *Entity) error {
	if err := gameData.Status.Validate(); err != nil {
		return err
	}
	if err := s.repo.Create(ctx, gameData); err != nil {
		return err
	}
	s.log.Info(ctx, "game created", "name", gameData.Name)
	return nil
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

// List returns one page of the games; the page size is kept within bounds.
func (s *Service) List(ctx context.Context, req page.Request) (page.Result[*Entity], error) {
	return s.repo.List(ctx, req.Normalize())
}

// ListAfter returns the games after a cursor; the size is kept within bounds.
func (s *Service) ListAfter(
	ctx context.Context,
	req page.CursorRequest,
) (page.CursorResult[*Entity], error) {
	return s.repo.ListAfter(ctx, req.Normalize())
}
