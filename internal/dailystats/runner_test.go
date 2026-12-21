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

func TestRunOnce(t *testing.T) {
	for name, err := range map[string]error{"records the day": nil, "says what went wrong": assert.AnError} {
		t.Run(name, func(t *testing.T) {
			store := &storeStub{err: err}

			got := (&Runner{Store: store, Logger: otelzap.New(zap.NewNop())}).RunOnce(context.Background())

			assert.ErrorIs(t, got, err)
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
		{"a whole hour on the hour", at(12, 0), time.Hour},
		{"to the next hour after a start part way through one", at(12, 40), 20 * time.Minute},
		{"to the next hour before the closing one", at(22, 30), 30 * time.Minute},
		{"to the closing run in the last hour", at(23, 10), 45 * time.Minute},
		{"to midnight once the day was closed", at(23, 55), 5 * time.Minute},
		{"by UTC hours in another time zone", at(12, 40).In(time.FixedZone("half", 5*60*60+30*60)), 20 * time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, UntilNext(tt.now))
		})
	}
}
