package dailystats

import (
	"context"
	"testing"
	"time"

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

func TestUntilNext(t *testing.T) {
	at := func(hour, minute int) time.Time { return time.Date(2027, 3, 1, hour, minute, 0, 0, time.UTC) }
	tests := []struct {
		name string
		now  time.Time
		want time.Duration
	}{
		{"an hour during the day", at(12, 0), time.Hour},
		{"just before the day closes", at(23, 10), 45 * time.Minute},
		{"an hour once the day was closed", at(23, 55), time.Hour},
		{"in another time zone", at(23, 10).In(time.FixedZone("east", 5*60*60)), 45 * time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, untilNext(tt.now))
		})
	}
}
