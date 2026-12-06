package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// record logs one line through a logger writing JSON to a buffer and returns it decoded.
func record(t *testing.T, cfg Config, log func(ctx context.Context, l *Logger)) map[string]any {
	t.Helper()
	var buf bytes.Buffer
	cfg.Out = &buf
	l, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	log(traceid.Set(context.Background(), "trace-9"), l)
	if buf.Len() == 0 {
		return nil
	}
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("log line %q is not JSON: %v", buf.String(), err)
	}
	return line
}

func TestLogWritesTheMessageFieldsTraceIDAndCaller(t *testing.T) {
	t.Parallel()
	line := record(t, Config{Level: "info"}, func(ctx context.Context, l *Logger) {
		l.Info(ctx, "order placed", "order_id", 7, "err", errors.New("late"))
	})

	if line["message"] != "order placed" || line["level"] != "info" {
		t.Errorf(
			"message %v at level %v; want %q at info, unchanged case",
			line["message"],
			line["level"],
			"order placed",
		)
	}
	if line["order_id"] != float64(7) || line["err"] != "late" || line["trace_id"] != "trace-9" {
		t.Errorf(
			"fields order_id=%v err=%v trace_id=%v; want 7, late, trace-9",
			line["order_id"],
			line["err"],
			line["trace_id"],
		)
	}
	if caller, _ := line["caller"].(string); !strings.Contains(caller, "logger_test.go") {
		t.Errorf("caller = %q; want the line that called Info, in logger_test.go", caller)
	}
}

func TestLinesBelowTheLevelAreDropped(t *testing.T) {
	t.Parallel()
	line := record(t, Config{Level: "warn"}, func(ctx context.Context, l *Logger) {
		l.Info(ctx, "noise")
	})

	if line != nil {
		t.Errorf("got %v; want nothing logged below warn", line)
	}
}

func TestNewRejectsAnUnknownLevel(t *testing.T) {
	t.Parallel()

	if _, err := New(Config{Level: "loud"}); err == nil {
		t.Error("want an error for level \"loud\", got nil")
	}
}

func TestNopWritesNothingAndDoesNotPanic(t *testing.T) {
	t.Parallel()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Nop logger panicked: %v", r)
		}
	}()
	Nop().Error(context.Background(), "dropped")
}

// wrapInfo stands for an adapter that logs on its caller's behalf.
func wrapInfo(ctx context.Context, l *Logger) { l.Info(ctx, "wrapped") }

func TestSkipReportsTheCallerOfTheWrapper(t *testing.T) {
	t.Parallel()
	line := record(t, Config{Level: "info"}, func(ctx context.Context, l *Logger) {
		callWrapper(ctx, l.Skip(1))
	})

	if caller, _ := line["caller"].(string); !strings.Contains(caller, "skip_caller_test.go") {
		t.Errorf(
			"caller = %q; want the line that called the wrapper, in skip_caller_test.go",
			caller,
		)
	}
}
