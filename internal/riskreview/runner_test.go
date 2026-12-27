package riskreview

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
	err  error
}

func (s *store) NotifyDueRiskReviews(context.Context) (int, error) {
	s.runs++
	return 1, s.err
}

func TestRunOnce(t *testing.T) {
	logger := otelzap.New(zap.NewNop())

	t.Run("asks the store to tell of reviews due", func(t *testing.T) {
		s := &store{}
		assert.NoError(t, (&Runner{Store: s, Logger: logger}).RunOnce(context.Background()))
		assert.Equal(t, 1, s.runs)
	})

	t.Run("a failure is returned", func(t *testing.T) {
		s := &store{err: errors.New("down")}
		assert.ErrorIs(t, (&Runner{Store: s, Logger: logger}).RunOnce(context.Background()), s.err)
	})
}
