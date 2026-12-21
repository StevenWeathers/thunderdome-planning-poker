package dailystats

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type storeStub struct {
	runs int
	err  error
}

func (s *storeStub) RecordDailyStats(context.Context) error {
	s.runs++
	return s.err
}

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{"records at once", nil},
		{"carries on past a failure", assert.AnError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			store := &storeStub{err: tt.err}

			(&Runner{Store: store, Logger: otelzap.New(zap.NewNop())}).Run(ctx)

			assert.Equal(t, 1, store.runs)
		})
	}
}
