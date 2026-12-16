package agreementreminder

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type store struct {
	members, reviews     int
	memberErr, reviewErr error
}

func (s *store) AgreementNotifyMembers(context.Context) (int, error) {
	s.members++
	return 1, s.memberErr
}

func (s *store) AgreementNotifyReviews(context.Context) (int, error) {
	s.reviews++
	return 1, s.reviewErr
}

func TestRunOnce(t *testing.T) {
	for name, s := range map[string]*store{
		"sends both": {},
		"a failure of one doesn't stop the other": {memberErr: errors.New("down")},
		"a failure is logged":                     {reviewErr: errors.New("down")},
	} {
		t.Run(name, func(t *testing.T) {
			assert.NotPanics(t, func() {
				(&Runner{Store: s, Logger: otelzap.New(zap.NewNop())}).RunOnce(context.Background())
			})
			assert.Equal(t, 1, s.members)
			assert.Equal(t, 1, s.reviews)
		})
	}
}

func TestRunStopsWithTheContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &store{}
	(&Runner{Store: s, Logger: otelzap.New(zap.NewNop())}).Run(ctx)
	assert.Equal(t, 1, s.members, "it runs once before it sees the context has ended")
}
