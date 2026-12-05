// Package logger writes structured logs. Every line is written through
// From(ctx), which adds the trace id of the context.
//
// It works before Init — JSON at info level on stdout — so tests and early
// start-up code need no set-up; main calls Init once with the app's settings.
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
	"sync/atomic"

	"github.com/Serajian/go-hexa-boilerplate/internal/observability/traceid"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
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

type core struct {
	zl zerolog.Logger
}

// Logger writes lines for one context.
type Logger struct {
	c       *core
	traceID string
}

// current is replaced as a whole by Init, so readers never see a half-built core.
var current atomic.Pointer[core]

func init() {
	c, _ := newCore(Config{}) // the zero Config is always valid
	current.Store(c)
}

// Init replaces the logger with one built from cfg. It also becomes the
// logger of libraries that log through zerolog/log.
func Init(cfg Config) error {
	c, err := newCore(cfg)
	if err != nil {
		return err
	}
	current.Store(c)
	log.Logger = c.zl
	return nil
}

// From returns the logger for ctx; its lines carry the trace id of ctx.
func From(ctx context.Context) *Logger {
	return current.Load().from(ctx)
}

func (c *core) from(ctx context.Context) *Logger {
	l := &Logger{c: c}
	if ctx != nil {
		l.traceID = traceid.Get(ctx)
	}
	return l
}

func (l *Logger) Trace(msg string, keyVals ...any) { l.emit(l.c.zl.Trace(), msg, keyVals) }
func (l *Logger) Debug(msg string, keyVals ...any) { l.emit(l.c.zl.Debug(), msg, keyVals) }
func (l *Logger) Info(msg string, keyVals ...any)  { l.emit(l.c.zl.Info(), msg, keyVals) }
func (l *Logger) Warn(msg string, keyVals ...any)  { l.emit(l.c.zl.Warn(), msg, keyVals) }
func (l *Logger) Error(msg string, keyVals ...any) { l.emit(l.c.zl.Error(), msg, keyVals) }
func (l *Logger) Fatal(msg string, keyVals ...any) { l.emit(l.c.zl.Fatal(), msg, keyVals) }
func (l *Logger) Panic(msg string, keyVals ...any) { l.emit(l.c.zl.Panic(), msg, keyVals) }

func (l *Logger) emit(event *zerolog.Event, msg string, keyVals []any) {
	if l.traceID != "" && !hasKey(keyVals, traceIDField) {
		keyVals = append(keyVals, traceIDField, l.traceID)
	}
	addFields(event, keyVals).Msg(msg)
}

func newCore(cfg Config) (*core, error) {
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
	return &core{zl: zl}, nil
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
