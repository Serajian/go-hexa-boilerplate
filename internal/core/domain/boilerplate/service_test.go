package boilerplate_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
)

// spyLimiter records the keys it is asked about and answers with allow.
type spyLimiter struct {
	allow bool
	keys  []string
}

func (s *spyLimiter) Allow(_ context.Context, key string) bool {
	s.keys = append(s.keys, key)
	return s.allow
}

func newService(l boilerplate.DrivenRateLimiter) *boilerplate.Service {
	return boilerplate.NewService(nil, nil, l, nil, nil, nil)
}

func TestAdmitLetsAClientInWhileTheLimiterAllows(t *testing.T) {
	t.Parallel()
	spy := &spyLimiter{allow: true}

	if err := newService(spy).Admit(context.Background(), "10.0.0.1"); err != nil {
		t.Fatalf("Admit = %v, want nil", err)
	}
	if len(spy.keys) != 1 || spy.keys[0] != "10.0.0.1" {
		t.Errorf("limiter asked about %v, want [10.0.0.1]", spy.keys)
	}
}

func TestAdmitRejects(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		clientIP string
		allow    bool
		want     error
	}{
		{
			name:     "a client over its limit",
			clientIP: "10.0.0.1",
			allow:    false,
			want:     boilerplate.ErrRateLimited,
		},
		{
			name:     "a request without a client ip",
			clientIP: "",
			allow:    true,
			want:     boilerplate.ErrNoClientIP,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := newService(&spyLimiter{allow: tc.allow}).Admit(context.Background(), tc.clientIP)
			if !errors.Is(err, tc.want) {
				t.Errorf("Admit = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestAdmitDoesNotAskTheLimiterWithoutAClientIP(t *testing.T) {
	t.Parallel()
	spy := &spyLimiter{allow: true}

	_ = newService(spy).Admit(context.Background(), "")

	if len(spy.keys) != 0 {
		t.Errorf("limiter asked about %v, want no call", spy.keys)
	}
}

// spyLog records the lines the service logs.
type spyLog struct {
	errors []logLine
}

type logLine struct {
	msg     string
	keyVals []any
}

func (l *spyLog) Info(_ context.Context, _ string, _ ...any) {}
func (l *spyLog) Error(_ context.Context, msg string, keyVals ...any) {
	l.errors = append(l.errors, logLine{msg, keyVals})
}

// field returns the value logged under key, or nil.
func field(keyVals []any, key string) any {
	for i := 0; i+1 < len(keyVals); i += 2 {
		if keyVals[i] == key {
			return keyVals[i+1]
		}
	}
	return nil
}

func TestReportFailureLogsTheErrorWithItsCauseOnce(t *testing.T) {
	t.Parallel()
	log := &spyLog{}
	cause := errors.New("connection refused")
	failure := boilerplate.ErrRateLimited.Wrap(cause) // any errs value with a cause

	boilerplate.NewService(nil, nil, nil, log, nil, nil).
		ReportFailure(context.Background(), "GET /api/v1/games/:id", failure)

	if len(log.errors) != 1 {
		t.Fatalf("logged %d error lines, want 1", len(log.errors))
	}
	line := log.errors[0]
	if op := field(line.keyVals, "op"); op != "GET /api/v1/games/:id" {
		t.Errorf("op = %v, want the failed operation", op)
	}
	if err, _ := field(line.keyVals, "error").(error); !errors.Is(err, cause) {
		t.Errorf("error = %v, want one that carries the cause %v", err, cause)
	}
}

// spyTracer records the incoming ids it is given and answers with its own.
type spyTracer struct{ incoming []string }

type traceKey struct{}

func (s *spyTracer) Start(ctx context.Context, incoming string) (context.Context, string) {
	s.incoming = append(s.incoming, incoming)
	return context.WithValue(ctx, traceKey{}, "t-1"), "t-1"
}

func TestStartTraceHandsTheIncomingIDToTheTracer(t *testing.T) {
	t.Parallel()
	spy := &spyTracer{}

	ctx, id := boilerplate.NewService(nil, nil, nil, nil, spy, nil).
		StartTrace(context.Background(), "upstream-42")

	if len(spy.incoming) != 1 || spy.incoming[0] != "upstream-42" {
		t.Errorf("tracer got %q, want [\"upstream-42\"]", spy.incoming)
	}
	if id != "t-1" || ctx.Value(traceKey{}) != "t-1" {
		t.Errorf(
			"StartTrace = (ctx with %v, %q), want the tracer's context and id",
			ctx.Value(traceKey{}),
			id,
		)
	}
}

// stubChecker answers Check with err.
type stubChecker struct {
	name string
	err  error
}

func (c stubChecker) Name() string                  { return c.name }
func (c stubChecker) Check(_ context.Context) error { return c.err }

func TestHCIsHealthyWhenEveryDependencyAnswers(t *testing.T) {
	t.Parallel()
	svc := boilerplate.NewService([]boilerplate.DrivenHealthChecker{
		stubChecker{name: "POSTGRES"},
		stubChecker{name: "KAFKA"},
	}, nil, nil, nil, nil, nil)

	healthy, got := svc.HC(context.Background())

	if !healthy {
		t.Error("HC reports unhealthy, want healthy")
	}
	for _, name := range []string{"POSTGRES", "KAFKA"} {
		if got[name] != "OK" {
			t.Errorf("status of %s = %q, want OK", name, got[name])
		}
	}
}

func TestHCIsUnhealthyWhenOneDependencyFails(t *testing.T) {
	t.Parallel()
	svc := boilerplate.NewService([]boilerplate.DrivenHealthChecker{
		stubChecker{name: "POSTGRES"},
		stubChecker{name: "KAFKA", err: errors.New("no broker")},
	}, nil, nil, nil, nil, nil)

	healthy, got := svc.HC(context.Background())

	if healthy {
		t.Error("HC reports healthy, want unhealthy")
	}
	if got["POSTGRES"] != "OK" || got["KAFKA"] != "no broker" {
		t.Errorf("statuses = %v, want POSTGRES OK and KAFKA \"no broker\"", got)
	}
}

// flakyChecker answers Check with whatever err holds at the time.
type flakyChecker struct{ err error }

func (c *flakyChecker) Name() string                  { return "POSTGRES" }
func (c *flakyChecker) Check(_ context.Context) error { return c.err }

func TestStartedStaysFalseUntilEveryDependencyHasAnswered(t *testing.T) {
	t.Parallel()
	db := &flakyChecker{err: errors.New("connection refused")}
	svc := boilerplate.NewService([]boilerplate.DrivenHealthChecker{db}, nil, nil, nil, nil, nil)

	if svc.Started(context.Background()) {
		t.Fatal("Started = true while the database is down, want false")
	}
	db.err = nil
	if !svc.Started(context.Background()) {
		t.Error("Started = false once the database answers, want true")
	}
}

func TestStartedStaysTrueWhenADependencyFailsLater(t *testing.T) {
	t.Parallel()
	db := &flakyChecker{}
	svc := boilerplate.NewService([]boilerplate.DrivenHealthChecker{db}, nil, nil, nil, nil, nil)
	_ = svc.Started(context.Background())

	db.err = errors.New("connection refused")

	if !svc.Started(context.Background()) {
		t.Error("Started = false after a later outage, want true: an outage is Ready's business")
	}
}

func TestReadyIsFalseOnceDrainingEvenWithEveryDependencyUp(t *testing.T) {
	t.Parallel()
	svc := boilerplate.NewService([]boilerplate.DrivenHealthChecker{
		stubChecker{name: "POSTGRES"},
	}, nil, nil, nil, nil, nil)
	if ready, _ := svc.Ready(context.Background()); !ready {
		t.Fatal("Ready = false before draining with the database up, want true")
	}

	svc.Drain()

	ready, got := svc.Ready(context.Background())
	if ready {
		t.Error("Ready = true after Drain, want false")
	}
	if got["APP"] != "shutting down" {
		t.Errorf("statuses = %v, want APP \"shutting down\"", got)
	}
}

// spyDeadLetters holds one dead letter and records whether it was replayed.
type spyDeadLetters struct {
	letter   boilerplate.DeadLetter
	err      error
	replayed bool
}

func (s *spyDeadLetters) Replay(_ context.Context, again func(boilerplate.DeadLetter) bool) error {
	s.replayed = again(s.letter)
	return s.err
}

func TestReplayDeadLettersReportsAMessageThatFailsAgainAndGivesUpAfterThreeReplays(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name               string
		replays            int
		replayed, reported bool
	}{
		{name: "never replayed", replays: 0, replayed: true, reported: false},
		{name: "failed again once", replays: 1, replayed: true, reported: true},
		{name: "failed again twice", replays: 2, replayed: true, reported: true},
		{name: "failed again three times", replays: 3, replayed: false, reported: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			log := &spyLog{}
			spy := &spyDeadLetters{letter: boilerplate.DeadLetter{
				ID: "game.created.dlt/0/7", Cause: "cannot handle", Replays: tc.replays,
			}}

			err := boilerplate.NewService(nil, nil, nil, log, nil, spy).
				ReplayDeadLetters(context.Background())
			if err != nil {
				t.Fatalf("ReplayDeadLetters = %v, want nil", err)
			}

			if spy.replayed != tc.replayed {
				t.Errorf("replayed = %t, want %t", spy.replayed, tc.replayed)
			}
			if reported := len(log.errors) == 1; reported != tc.reported {
				t.Fatalf("logged %d error lines, want one: %t", len(log.errors), tc.reported)
			}
			if !tc.reported {
				return
			}
			line := log.errors[0].keyVals
			if field(line, "dead_letter") != spy.letter.ID ||
				field(line, "error") != spy.letter.Cause {
				t.Errorf("logged %v, want where the message waits and why it failed", line)
			}
		})
	}
}

func TestReplayDeadLettersFailsWhenTheMessagesCannotBeRead(t *testing.T) {
	t.Parallel()
	spy := &spyDeadLetters{err: boilerplate.ErrDeadLetters}

	err := boilerplate.NewService(nil, nil, nil, &spyLog{}, nil, spy).
		ReplayDeadLetters(context.Background())
	if !errors.Is(err, boilerplate.ErrDeadLetters) {
		t.Errorf("ReplayDeadLetters = %v, want %v", err, boilerplate.ErrDeadLetters)
	}
}
