package poker

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type storyboardEstimateStub struct {
	called   []string
	board    string
	err      error
	notified []string
}

func (s *storyboardEstimateStub) ApplyPokerEstimate(_ context.Context, storyID string, points string) (string, error) {
	s.called = []string{storyID, points}

	return s.board, s.err
}

func TestStoryFinalizeWritesBackToStoryboard(t *testing.T) {
	const value = `{"planId":"story","planPoints":"5"}`

	tests := []struct {
		name        string
		board       string
		err         error
		finalizeErr error
		disabled    bool
		wantCalled  []string
		wantNotify  []string
		wantErr     bool
	}{
		{name: "written back and shown", board: "board", wantCalled: []string{"story", "5"}, wantNotify: []string{"board"}},
		{name: "nothing shown when nothing changed", wantCalled: []string{"story", "5"}},
		{name: "the story stays finalized when writing back fails", err: errors.New("no"), wantCalled: []string{"story", "5"}},
		{name: "not when finalizing fails", finalizeErr: errors.New("no"), wantErr: true},
		{name: "without storyboards", disabled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &storyboardEstimateStub{board: tt.board, err: tt.err}
			s := &Service{PokerService: &itemPokerStub{finalizeErr: tt.finalizeErr}, logger: otelzap.New(zap.NewNop())}
			if !tt.disabled {
				s.EnableStoryboardEstimates(data, func(id string) { data.notified = append(data.notified, id) })
			}

			_, msg, err, _ := s.StoryFinalize(context.Background(), "game", "user", value)

			assert.Equal(t, tt.wantCalled, data.called)
			assert.Equal(t, tt.wantNotify, data.notified)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, msg)
		})
	}
}
