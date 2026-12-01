package poker

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type estimateQueueStub struct {
	queued []string
	err    error
}

func (s *estimateQueueStub) QueueEstimate(_ context.Context, pokerID string, userID string, storyID string) error {
	s.queued = []string{pokerID, userID, storyID}
	return s.err
}

func TestStoryFinalizeQueuesTheEstimate(t *testing.T) {
	const value = `{"planId":"story","planPoints":"5"}`

	tests := []struct {
		name        string
		queueErr    error
		finalizeErr error
		wantQueued  []string
		wantErr     bool
	}{
		{name: "queued for who saved the points", wantQueued: []string{"game", "user", "story"}},
		{name: "failing to queue doesn't fail the save", queueErr: errors.New("down"),
			wantQueued: []string{"game", "user", "story"}},
		{name: "nothing is queued when the points aren't saved", finalizeErr: errors.New("no"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queue := &estimateQueueStub{err: tt.queueErr}
			s := &Service{logger: otelzap.New(zap.NewNop()), PokerService: &itemPokerStub{finalizeErr: tt.finalizeErr}}
			s.EnableEstimatePush(queue)

			_, _, err, _ := s.StoryFinalize(context.Background(), "game", "user", value)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.wantQueued, queue.queued)
		})
	}
}
