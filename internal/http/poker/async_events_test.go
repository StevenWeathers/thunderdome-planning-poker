package poker

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type asyncPokerStub struct {
	PokerDataSvc
	deadline *time.Time
	err      error
}

func (s *asyncPokerStub) OpenAsyncVoting(_ context.Context, _ string, deadline *time.Time) error {
	s.deadline = deadline
	return s.err
}

func (s *asyncPokerStub) GetGameByID(_ string, userID string) (*thunderdome.Poker, error) {
	phase := thunderdome.PokerAsyncPhaseVoting
	return &thunderdome.Poker{
		AsyncPhase:      &phase,
		VotingDeadline:  s.deadline,
		VotingLocked:    true,
		FacilitatorCode: "secret",
		Stories:         []*thunderdome.Story{{ID: "story"}},
	}, nil
}

func TestAsyncVotingStart(t *testing.T) {
	deadline := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		name     string
		value    string
		err      error
		deadline *time.Time
		wantErr  bool
	}{
		{name: "with a deadline", value: `{"deadline":"2030-01-02T03:04:05Z"}`, deadline: &deadline},
		{name: "without a deadline", value: `{"deadline":null}`},
		{name: "invalid deadline", value: `{"deadline":"tomorrow"}`, wantErr: true},
		{name: "rejected by the data service", value: `{}`, err: thunderdome.ErrPokerPhaseInvalid, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &asyncPokerStub{err: tt.err}
			s := &Service{PokerService: stub}

			_, msg, err, _ := s.AsyncVotingStart(context.Background(), "game", "user", tt.value)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.deadline, stub.deadline)

			var event wshub.SocketEvent
			require.NoError(t, json.Unmarshal(msg, &event))
			assert.Equal(t, "voting_phase_updated", event.Type)
			assert.Contains(t, event.Value, `"asyncPhase":"voting"`)
			assert.Contains(t, event.Value, `"id":"story"`)
			assert.NotContains(t, event.Value, "secret")
		})
	}
}
