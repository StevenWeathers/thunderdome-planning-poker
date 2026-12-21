package logging

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestDemoteCanceled(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		level zapcore.Level
	}{
		{"canceled", context.Canceled, zapcore.DebugLevel},
		{"wrapped", fmt.Errorf("get error: %w", context.Canceled), zapcore.DebugLevel},
		{"formatted", fmt.Errorf("get error: %v", context.Canceled), zapcore.DebugLevel},
		{"deadline", context.DeadlineExceeded, zapcore.ErrorLevel},
		{"other", errors.New("connection refused"), zapcore.ErrorLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, logs := observer.New(zapcore.DebugLevel)
			logger := zap.New(DemoteCanceled(core), zap.AddStacktrace(zapcore.ErrorLevel)).
				With(zap.String("version", "test"))

			logger.Error("failed", zap.Error(tt.err))

			require.Equal(t, 1, logs.Len())
			entry := logs.All()[0]
			assert.Equal(t, tt.level, entry.Level)
			assert.Equal(t, tt.level == zapcore.ErrorLevel, entry.Stack != "")
			assert.Equal(t, "test", entry.ContextMap()["version"])
		})
	}

	t.Run("dropped when debug is off", func(t *testing.T) {
		core, logs := observer.New(zapcore.InfoLevel)

		zap.New(DemoteCanceled(core)).Error("failed", zap.Error(context.Canceled))

		assert.Zero(t, logs.Len())
	})
}
