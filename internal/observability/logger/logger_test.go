package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/observability/traceid"
)

// record logs one line through a core writing JSON to a buffer and returns it decoded.
func record(t *testing.T, cfg Config, log func(l *Logger)) map[string]any {
	t.Helper()
	var buf bytes.Buffer
	cfg.Out = &buf
	c, err := newCore(cfg)
	if err != nil {
		t.Fatal(err)
	}
	log(c.from(traceid.Set(context.Background(), "trace-9")))
	if buf.Len() == 0 {
		return nil
	}
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("log line %q is not JSON: %v", buf.String(), err)
	}
	return line
}

func TestFromWritesTheMessageFieldsTraceIDAndCaller(t *testing.T) {
	t.Parallel()
	line := record(t, Config{Level: "info"}, func(l *Logger) {
		l.Info("order placed", "order_id", 7, "err", errors.New("late"))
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
	line := record(t, Config{Level: "warn"}, func(l *Logger) { l.Info("noise") })

	if line != nil {
		t.Errorf("got %v; want nothing logged below warn", line)
	}
}

func TestNewCoreRejectsAnUnknownLevel(t *testing.T) {
	t.Parallel()

	if _, err := newCore(Config{Level: "loud"}); err == nil {
		t.Error("want an error for level \"loud\", got nil")
	}
}

func TestFromWorksBeforeInit(t *testing.T) {
	t.Parallel()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("From panicked before Init: %v", r)
		}
	}()
	From(context.Background()).Debug("before init")
}
