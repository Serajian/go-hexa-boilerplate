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
	"sync"
	"sync/atomic"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type ShortStringer interface {
	ShortString() string
}

type TraceIDGetter func(ctx context.Context) string

type Config struct {
	// Level override (string): "trace|debug|info|warn|error|fatal|panic"
	// If empty, reads from LOG_LEVEL/APP_LOG_LEVEL, then defaults by env.
	Level int

	// CallerSkipFrames for package-level functions (logger.Info/Debug/...)
	// Default: 4
	CallerSkipFrames int

	TraceIDGetter TraceIDGetter

	// Local switches to human-readable console output and, without a level
	// override, to trace level.
	Local bool
}

func DefaultConfig() Config {
	return Config{
		Level:            1,
		CallerSkipFrames: 4,
		TraceIDGetter:    nil,
	}
}

type core struct {
	base zerolog.Logger // used by package-level logger.Info(...)
	ctx  zerolog.Logger // used by From(ctx).Info(...) => +1 frame
	getT TraceIDGetter
}

type CtxLogger struct {
	c       *core
	traceID string
}

var (
	isInit atomic.Bool
	once   sync.Once
	single *core
)

// Init initializes singleton once (recommended in main after env load).
func Init(cfg Config) {
	once.Do(func() {
		single = newCore(cfg)
		isInit.Store(true)
	})
}

func c() *core {
	if !isInit.Load() || single == nil {
		panic("logger not initialized: call logger.Init(cfg) before using logger")
	}
	return single
}

func From(ctx context.Context) *CtxLogger {
	coreInst := c()

	if ctx == nil || coreInst.getT == nil {
		return &CtxLogger{c: coreInst}
	}

	return &CtxLogger{
		c:       coreInst,
		traceID: strings.TrimSpace(coreInst.getT(ctx)),
	}
}

// ---------------------------
// Package-level simple API
// ---------------------------

func Trace(msg string, keyVals ...any) {
	addFields(c().base.Trace(), keyVals...).Msg(strings.ToUpper(msg))
}

func Debug(msg string, keyVals ...any) {
	addFields(c().base.Debug(), keyVals...).Msg(strings.ToUpper(msg))
}

func Info(msg string, keyVals ...any) {
	addFields(c().base.Info(), keyVals...).Msg(strings.ToUpper(msg))
}

func Warn(msg string, keyVals ...any) {
	addFields(c().base.Warn(), keyVals...).Msg(strings.ToUpper(msg))
}

func Error(msg string, keyVals ...any) {
	addFields(c().base.Error(), keyVals...).Msg(strings.ToUpper(msg))
}

func Fatal(msg string, keyVals ...any) {
	addFields(c().base.Fatal(), keyVals...).Msg(strings.ToUpper(msg))
}

func Panic(msg string, keyVals ...any) {
	addFields(c().base.Panic(), keyVals...).Msg(strings.ToUpper(msg))
}

// ---------------------------
// Context-bound API (trace_id)
// ---------------------------

func (l *CtxLogger) Trace(msg string, keyVals ...any) { l.emit(l.c.ctx.Trace(), msg, keyVals...) }
func (l *CtxLogger) Debug(msg string, keyVals ...any) { l.emit(l.c.ctx.Debug(), msg, keyVals...) }
func (l *CtxLogger) Info(msg string, keyVals ...any)  { l.emit(l.c.ctx.Info(), msg, keyVals...) }
func (l *CtxLogger) Warn(msg string, keyVals ...any)  { l.emit(l.c.ctx.Warn(), msg, keyVals...) }
func (l *CtxLogger) Error(msg string, keyVals ...any) { l.emit(l.c.ctx.Error(), msg, keyVals...) }
func (l *CtxLogger) Fatal(msg string, keyVals ...any) { l.emit(l.c.ctx.Fatal(), msg, keyVals...) }
func (l *CtxLogger) Panic(msg string, keyVals ...any) { l.emit(l.c.ctx.Panic(), msg, keyVals...) }

func (l *CtxLogger) emit(event *zerolog.Event, msg string, keyVals ...any) {
	// inject trace_id only in From(ctx) path
	if l != nil && l.traceID != "" && !hasKey(keyVals, "trace_id") {
		// You said: in local you don't want trace_id at all.
		keyVals = append(keyVals, "trace_id", l.traceID)
	}
	addFields(event, keyVals...).Msg(strings.ToUpper(msg))
}

// ---------------------------
// Core construction
// ---------------------------

func newCore(cfg Config) *core {
	// env := detectEnv()
	level := detectLevel(cfg.Level, cfg.Local)

	skip := cfg.CallerSkipFrames
	if skip <= 0 {
		skip = 4
	}

	w := buildWriter(cfg.Local)

	// base logger: for package-level wrappers
	base := zerolog.New(w).
		With().
		CallerWithSkipFrameCount(skip).
		Timestamp().
		Logger().
		Level(level)

	// ctx logger: one extra frame (From(ctx) adds one more wrapper level)
	ctx := zerolog.New(w).
		With().
		CallerWithSkipFrameCount(skip + 1).
		Timestamp().
		Logger().
		Level(level)

	// global for dependencies that use zerolog/log
	zerolog.SetGlobalLevel(level)
	log.Logger = base

	return &core{
		base: base,
		ctx:  ctx,
		getT: cfg.TraceIDGetter,
	}
}

func buildWriter(local bool) io.Writer {
	if local {
		return zerolog.ConsoleWriter{
			Out:           os.Stdout,
			PartsOrder:    []string{"level", "message", "caller"},
			PartsExclude:  []string{"time"},
			FieldsExclude: []string{"trace_id"}, // hide in local
			FormatCaller: func(i interface{}) string {
				if caller, ok := i.(string); ok {
					_, file := filepath.Split(caller)
					return fmt.Sprintf("caller=%s", file)
				}
				return fmt.Sprintf("caller=%v", i)
			},
		}
	}
	// prod/k8s: JSON to stdout
	return os.Stdout
}

func detectLevel(override int, local bool) zerolog.Level {
	switch override {
	case -1:
		return zerolog.TraceLevel
	case 0:
		return zerolog.DebugLevel
	case 1:
		return zerolog.InfoLevel
	case 2:
		return zerolog.WarnLevel
	case 3:
		return zerolog.ErrorLevel
	case 4:
		return zerolog.FatalLevel
	case 5:
		return zerolog.PanicLevel
	case 6:
		return zerolog.NoLevel
	case 7:
		return zerolog.Disabled
	default:
		if local {
			return zerolog.TraceLevel
		}
		return zerolog.InfoLevel
	}
}

// ---------------------------
// KeyVals helpers (same style as your v1)
// ---------------------------

func hasKey(keyVals []any, want string) bool {
	for i := 0; i+1 < len(keyVals); i += 2 {
		k, ok := keyVals[i].(string)
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(k), want) {
			return true
		}
	}
	return false
}

func addFields(event *zerolog.Event, keyVals ...any) *zerolog.Event {
	if len(keyVals)%2 != 0 {
		keyVals = append(keyVals, "!MISSING-VALUE!")
	}
	for i := 0; i < len(keyVals); i += 2 {
		key, ok := keyVals[i].(string)
		if !ok || strings.TrimSpace(key) == "" {
			key = "!INVALID-KEY!"
		}
		val := keyVals[i+1]

		switch v := val.(type) {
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
