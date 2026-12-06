// Package logger writes structured logs. A Logger is built once in main with
// New and injected into whatever logs: infrastructure clients, driven adapters
// and bootstrap. Each call takes the context, whose trace id goes on the line.
package logger

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"

	"github.com/rs/zerolog"
)

// ShortStringer is implemented by values that have a compact form for logs.
type ShortStringer interface {
	ShortString() string
}

// Config is how main sets the logger up.
type Config struct {
	// Level is trace, debug, info, warn, error, fatal, panic or disabled;
	// empty means trace when Local, info otherwise.
	Level string
	// Local writes human-readable lines instead of JSON.
	Local bool
	// Out is where lines go; nil means stdout.
	Out io.Writer
}

// Logger is safe for concurrent use.
type Logger struct {
	zl   zerolog.Logger
	skip int
}

// New builds a logger from cfg.
func New(cfg Config) (*Logger, error) {
	return newCore(cfg)
}

// Nop returns a logger that writes nothing, for tests.
func Nop() *Logger {
	return &Logger{zl: zerolog.Nop()}
}

// Skip returns a logger whose lines name the caller frames further up: an
// adapter that logs on behalf of its caller uses Skip(1), so the line shows
// the caller, not the adapter.
func (l *Logger) Skip(frames int) *Logger {
	c := *l
	c.skip += frames
	return &c
}

func (l *Logger) Trace(ctx context.Context, msg string, keyVals ...any) {
	l.emit(ctx, l.zl.Trace(), msg, keyVals)
}

func (l *Logger) Debug(ctx context.Context, msg string, keyVals ...any) {
	l.emit(ctx, l.zl.Debug(), msg, keyVals)
}

func (l *Logger) Info(ctx context.Context, msg string, keyVals ...any) {
	l.emit(ctx, l.zl.Info(), msg, keyVals)
}

func (l *Logger) Warn(ctx context.Context, msg string, keyVals ...any) {
	l.emit(ctx, l.zl.Warn(), msg, keyVals)
}

func (l *Logger) Error(ctx context.Context, msg string, keyVals ...any) {
	l.emit(ctx, l.zl.Error(), msg, keyVals)
}

func (l *Logger) Fatal(ctx context.Context, msg string, keyVals ...any) {
	l.emit(ctx, l.zl.Fatal(), msg, keyVals)
}

func (l *Logger) Panic(ctx context.Context, msg string, keyVals ...any) {
	l.emit(ctx, l.zl.Panic(), msg, keyVals)
}

func (l *Logger) emit(ctx context.Context, event *zerolog.Event, msg string, keyVals []any) {
	if ctx != nil {
		if id := traceid.Get(ctx); id != "" && !hasKey(keyVals, traceIDField) {
			keyVals = append(keyVals, traceIDField, id)
		}
	}
	if l.skip > 0 {
		event = event.CallerSkipFrame(l.skip)
	}
	addFields(event, keyVals).Msg(msg)
}

func newCore(cfg Config) (*Logger, error) {
	level, err := parseLevel(cfg.Level, cfg.Local)
	if err != nil {
		return nil, err
	}
	out := cfg.Out
	if out == nil {
		out = os.Stdout
	}
	if cfg.Local {
		out = consoleWriter(out)
	}
	zl := zerolog.New(out).
		With().
		CallerWithSkipFrameCount(callerSkip).
		Timestamp().
		Logger().
		Level(level)
	return &Logger{zl: zl}, nil
}

func parseLevel(s string, local bool) (zerolog.Level, error) {
	switch s {
	case "":
		if local {
			return zerolog.TraceLevel, nil
		}
		return zerolog.InfoLevel, nil
	case "trace", "debug", "info", "warn", "error", "fatal", "panic", "disabled":
		return zerolog.ParseLevel(s)
	default:
		return zerolog.NoLevel, fmt.Errorf("logger: unknown level %q", s)
	}
}

// consoleWriter prints readable lines for local runs; the trace id is left out.
func consoleWriter(out io.Writer) io.Writer {
	return zerolog.ConsoleWriter{
		Out:           out,
		PartsOrder:    []string{"level", "message", "caller"},
		PartsExclude:  []string{"time"},
		FieldsExclude: []string{traceIDField},
		FormatCaller: func(i any) string {
			if caller, ok := i.(string); ok {
				_, file := filepath.Split(caller)
				return "caller=" + file
			}
			return fmt.Sprintf("caller=%v", i)
		},
	}
}

func hasKey(keyVals []any, want string) bool {
	for i := 0; i+1 < len(keyVals); i += 2 {
		if k, ok := keyVals[i].(string); ok && strings.EqualFold(strings.TrimSpace(k), want) {
			return true
		}
	}
	return false
}

func addFields(event *zerolog.Event, keyVals []any) *zerolog.Event {
	if len(keyVals)%2 != 0 {
		keyVals = append(keyVals, "!MISSING-VALUE!")
	}
	for i := 0; i < len(keyVals); i += 2 {
		key, ok := keyVals[i].(string)
		if !ok || strings.TrimSpace(key) == "" {
			key = "!INVALID-KEY!"
		}
		switch v := keyVals[i+1].(type) {
		case fmt.Stringer:
			if isNil(v) {
				event.Any(key, v)
			} else {
				event.Stringer(key, v)
			}
		case ShortStringer:
			if isNil(v) {
				event.Any(key, v)
			} else {
				event.Str(key, v.ShortString())
			}
		case error:
			event.AnErr(key, v)
		case []byte:
			event.Str(key, hex.EncodeToString(v))
		default:
			event.Any(key, v)
		}
	}
	return event
}

func isNil(i any) bool {
	if i == nil {
		return true
	}
	v := reflect.ValueOf(i)
	switch v.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func, reflect.Interface, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
