package diagnostics

import (
	"context"
	"net/http"
	"time"
)

type Service struct {
	repo      DrivenRepository
	messaging DrivenPublisher
	metric    DrivenMetricCollector
}

func NewService(r DrivenRepository, m DrivenPublisher, met DrivenMetricCollector) *Service {
	return &Service{
		repo:      r,
		messaging: m,
		metric:    met,
	}
}

func (s *Service) HC(ctx context.Context) (bool, map[string]string) {
	results := make(map[string]string)
	ok := "OK"
	isHealthy := true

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

	for _, v := range results {
		if v != ok {
			isHealthy = false
		}
	}

	return isHealthy, results
}

func (s *Service) IncActiveConn() { s.metric.ActiveConnectionsInc() }

func (s *Service) DecActiveConn() { s.metric.ActiveConnectionsDec() }

func (s *Service) TrackReq(method, path, status string, start time.Time) {
	s.metric.TrackRequest(method, path, status, start)
}

func (s *Service) HttpHandler() http.Handler {
	return s.metric.HttpHandler()
}

var _ Driving = (*Service)(nil)
