// Package logging implements the domains' DrivenLogger ports on top of the
// infrastructure logger. One adapter serves every domain whose port has this
// shape; each domain gets its own compile-time check below.
package logging

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

type Logger struct {
	log *logger.Logger
}

// New wraps log; lines name the service that logged, not this adapter.
func New(log *logger.Logger) *Logger {
	return &Logger{log: log.Skip(1)}
}

func (l *Logger) Info(ctx context.Context, msg string, keyVals ...any) {
	l.log.Info(ctx, msg, keyVals...)
}

func (l *Logger) Error(ctx context.Context, msg string, keyVals ...any) {
	l.log.Error(ctx, msg, keyVals...)
}

var (
	_ boilerplate.DrivenLogger = (*Logger)(nil)
	_ game.DrivenLogger        = (*Logger)(nil)
)
