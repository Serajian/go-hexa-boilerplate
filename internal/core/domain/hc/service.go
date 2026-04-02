package hc

import "context"

type Service struct {
	repo      DrivenRepository
	messaging DrivenPublisher
}

func NewService(r DrivenRepository, m DrivenPublisher) *Service {
	return &Service{
		repo:      r,
		messaging: m,
	}
}

func (s *Service) HC(ctx context.Context) map[string]string {
	results := make(map[string]string)
	ok := "OK"

	results[s.repo.Name()] = ok
	results[s.messaging.Name()] = ok

	errR := s.repo.Check(ctx)
	if errR != nil {
		results[s.repo.Name()] = errR.Error()
	}

	errK := s.messaging.Check(ctx)
	if errK != nil {
		results[s.messaging.Name()] = errK.Error()
	}

	return results
}

var _ Driving = (*Service)(nil)
