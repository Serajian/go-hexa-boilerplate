package game

import (
	"context"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Make(ctx context.Context, gameData *Entity) error {
	return s.repo.Create(ctx, gameData)
}

func (s *Service) GetByID(ctx context.Context, id int) (*Entity, error) {
	return s.repo.ReadByID(ctx, id)
}

func (s *Service) EditByID(ctx context.Context, editData *Entity) (*Entity, error) {
	return s.repo.UpdateByID(ctx, editData)
}

func (s *Service) RemoveByID(ctx context.Context, id int) error {
	return s.repo.DeleteByID(ctx, id)
}

var _ Driving = (*Service)(nil)
