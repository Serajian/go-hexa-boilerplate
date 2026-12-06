package boilerplate

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
)

// maxReplays is how many times a message the app failed to handle is handed to
// it again before it is left alone: without an end, the messages it can never
// handle would keep it from the ones it can.
const maxReplays = 3

type Service struct {
	checkers    []DrivenHealthChecker
	metric      DrivenMetricCollector
	limiter     DrivenRateLimiter
	log         DrivenLogger
	tracer      DrivenTracer
	deadLetters DrivenDeadLetters

	// started is set once every dependency has answered; draining once the
	// shutdown begins. Probes read them on other goroutines, hence atomic.
	started  atomic.Bool
	draining atomic.Bool
}

func NewService(
	checkers []DrivenHealthChecker,
	met DrivenMetricCollector,
	l DrivenRateLimiter,
	log DrivenLogger,
	tracer DrivenTracer,
	deadLetters DrivenDeadLetters,
) *Service {
	return &Service{
		checkers:    checkers,
		metric:      met,
		limiter:     l,
		log:         log,
		tracer:      tracer,
		deadLetters: deadLetters,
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

// ReplayDeadLetters hands the app again the messages it failed to handle: what
// broke them (a database that was down) may be over. One that fails again is
// reported every time, and handed over maxReplays times at most.
func (s *Service) ReplayDeadLetters(ctx context.Context) error {
	return s.deadLetters.Replay(ctx, func(d DeadLetter) bool {
		again := d.Replays < maxReplays
		if d.Replays > 0 {
			s.log.Error(ctx, "message failed again after replay",
				"dead_letter", d.ID, "error", d.Cause, "replays", d.Replays, "replay_again", again)
			// TODO: send an alert here too, once the app has somewhere to send
			// one (mail, Slack, ...): a driven port, called with d.
		}
		return again
	})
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

// HC asks every dependency whether it answers, and reports each one by name:
// "OK", or why it failed. The app is healthy only when all of them answer.
func (s *Service) HC(ctx context.Context) (bool, map[string]string) {
	results := make(map[string]string, len(s.checkers))
	healthy := true
	for _, c := range s.checkers {
		if err := c.Check(ctx); err != nil {
			results[c.Name()] = err.Error()
			healthy = false
			continue
		}
		results[c.Name()] = "OK"
	}
	return healthy, results
}

// Started reports whether the app has finished starting: every dependency has
// answered at least once. From then on it stays true whatever the dependencies
// do; their later outages are Ready's business, not a restart's.
func (s *Service) Started(ctx context.Context) bool {
	if s.started.Load() {
		return true
	}
	healthy, _ := s.HC(ctx)
	if healthy {
		s.started.Store(true)
	}
	return healthy
}

// Ready reports whether the app should be sent work now: it is not shutting
// down and every dependency answers, each one reported as HC does.
func (s *Service) Ready(ctx context.Context) (bool, map[string]string) {
	if s.draining.Load() {
		return false, map[string]string{"APP": "shutting down"}
	}
	return s.HC(ctx)
}

// Drain marks the start of the shutdown: from now on the app is not ready, so
// a load balancer stops sending it requests before the server closes.
func (s *Service) Drain() { s.draining.Store(true) }

func (s *Service) IncActiveConn() { s.metric.ActiveConnectionsInc() }

func (s *Service) DecActiveConn() { s.metric.ActiveConnectionsDec() }

func (s *Service) TrackReq(method, path, status string, start time.Time) {
	s.metric.TrackRequest(method, path, status, start)
}
