package boilerplate

import (
	"context"
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
)

type Service struct {
	repo      DrivenRepository
	messaging DrivenPublisher
	metric    DrivenMetricCollector
	limiter   DrivenRateLimiter
	log       DrivenLogger
	tracer    DrivenTracer
}

func NewService(
	r DrivenRepository,
	m DrivenPublisher,
	met DrivenMetricCollector,
	l DrivenRateLimiter,
	log DrivenLogger,
	tracer DrivenTracer,
) *Service {
	return &Service{
		repo:      r,
		messaging: m,
		metric:    met,
		limiter:   l,
		log:       log,
		tracer:    tracer,
	}
}

// StartTrace starts the trace of one unit of work: ctx comes back carrying its
// trace id.
func (s *Service) StartTrace(ctx context.Context, incoming string) (context.Context, string) {
	return s.tracer.Start(ctx, incoming)
}

// ReportFailure records an operation that failed inside the app — a request
// answered with a server error — once, with the error's cause and, when it has
// one, its stack. Every failure reaches here, so no adapter has to remember to
// log the errors it returns.
func (s *Service) ReportFailure(ctx context.Context, op string, err error) {
	keyVals := []any{"op", op, "error", err}
	if e, ok := errs.As(err); ok && e.StackTrace() != "" {
		keyVals = append(keyVals, "stack", e.StackTrace())
	}
	s.log.Error(ctx, "operation failed", keyVals...)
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
