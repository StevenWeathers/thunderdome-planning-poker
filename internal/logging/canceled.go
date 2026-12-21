// Package logging adjusts what the application's logger writes.
package logging

import (
	"context"
	"errors"
	"strings"

	"go.uber.org/zap/zapcore"
)

// DemoteCanceled logs errors caused by a canceled context at debug level without a stack trace,
// because they mean the client went away before the request finished, not that something failed.
func DemoteCanceled(core zapcore.Core) zapcore.Core {
	return canceledCore{core}
}

type canceledCore struct {
	zapcore.Core
}

func (c canceledCore) With(fields []zapcore.Field) zapcore.Core {
	return canceledCore{c.Core.With(fields)}
}

func (c canceledCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	// asking the wrapped core keeps its level and sampling
	if c.Core.Check(ent, nil) == nil {
		return ce
	}
	return ce.AddCore(ent, c)
}

func (c canceledCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	if ent.Level == zapcore.ErrorLevel && isCanceled(fields) {
		ent.Level = zapcore.DebugLevel
		ent.Stack = ""
		if !c.Enabled(ent.Level) {
			return nil
		}
	}
	return c.Core.Write(ent, fields)
}

func isCanceled(fields []zapcore.Field) bool {
	for _, field := range fields {
		if field.Type != zapcore.ErrorType {
			continue
		}
		err, ok := field.Interface.(error)
		// many errors are wrapped with %v, which leaves only the message to go by
		if ok && (errors.Is(err, context.Canceled) || strings.HasSuffix(err.Error(), context.Canceled.Error())) {
			return true
		}
	}
	return false
}
