package wikireview

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type store struct {
	runs int
	told int
	err  error
	// verifyRuns and verifyErr are for the verifications
	verifyRuns int
	verifyErr  error
}

func (s *store) NotifyDueReviews(context.Context) (int, error) {
	s.runs++
	return s.told, s.err
}

func (s *store) NotifyVerifications(context.Context) (int, error) {
	s.verifyRuns++
	return s.told, s.verifyErr
}

func TestRunOnce(t *testing.T) {
	logger := otelzap.New(zap.NewNop())

	t.Run("asks the store to tell the owners", func(t *testing.T) {
		s := &store{told: 2}
		(&Runner{Store: s, Logger: logger}).RunOnce(context.Background())
		assert.Equal(t, 1, s.runs)
		assert.Equal(t, 1, s.verifyRuns)
	})

	t.Run("a failure of one doesn't stop the other", func(t *testing.T) {
		s := &store{verifyErr: errors.New("down")}
		assert.NotPanics(t, func() { (&Runner{Store: s, Logger: logger}).RunOnce(context.Background()) })
		assert.Equal(t, 1, s.runs)
		assert.Equal(t, 1, s.verifyRuns)
	})

	t.Run("a failure is logged and the run ends", func(t *testing.T) {
		s := &store{err: errors.New("down")}
		assert.NotPanics(t, func() { (&Runner{Store: s, Logger: logger}).RunOnce(context.Background()) })
		assert.Equal(t, 1, s.runs)
	})
}

func TestRunStopsWithTheContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &store{}
	done := make(chan struct{})
	go func() {
		(&Runner{Store: s, Logger: otelzap.New(zap.NewNop())}).Run(ctx)
		close(done)
	}()
	<-done
	assert.Equal(t, 1, s.runs, "it runs once before it sees the context has ended")
}
