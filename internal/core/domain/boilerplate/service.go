package boilerplate

import (
	"context"
	"net/http"
	"time"
)

type Service struct {
	repo      DrivenRepository
	messaging DrivenPublisher
	metric    DrivenMetricCollector
	limiter   DrivenRateLimiter
}

func NewService(
	r DrivenRepository,
	m DrivenPublisher,
	met DrivenMetricCollector,
	l DrivenRateLimiter,
) *Service {
	return &Service{
		repo:      r,
		messaging: m,
		metric:    met,
		limiter:   l,
	}
}

// Admit lets a request from clientIP through, or says why it may not pass.
func (s *Service) Admit(ctx context.Context, clientIP string) error {
	if clientIP == "" {
		return ErrNoClientIP
	}
	if !s.limiter.Allow(ctx, clientIP) {
		return ErrRateLimited
	}
	return nil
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
