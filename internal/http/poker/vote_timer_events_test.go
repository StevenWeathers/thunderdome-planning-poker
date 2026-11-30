package poker

import (
	"context"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type voteTimerStub struct {
	PokerDataSvc
	seconds int
	expired bool
	ended   bool
}

func (s *voteTimerStub) ExtendVoteTime(_ string, _ string, seconds int) ([]*thunderdome.Story, error) {
	s.seconds = seconds
	return []*thunderdome.Story{}, nil
}

func (s *voteTimerStub) VoteTimeExpired(_ string, _ string) (bool, error) {
	return s.expired, nil
}

func (s *voteTimerStub) EndStoryVoting(_ string, _ string) ([]*thunderdome.Story, error) {
	s.ended = true
	return []*thunderdome.Story{}, nil
}

func TestVoteTimeExtend(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		seconds int
		wantErr error
	}{
		{name: "adds time", value: `{"planId":"story","seconds":30}`, seconds: 30},
		{name: "no time", value: `{"planId":"story"}`, wantErr: thunderdome.ErrPokerVoteTimeInvalid},
		{name: "negative", value: `{"planId":"story","seconds":-1}`, wantErr: thunderdome.ErrPokerVoteTimeInvalid},
		{name: "too much", value: `{"planId":"story","seconds":601}`, wantErr: thunderdome.ErrPokerVoteTimeInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &voteTimerStub{}
			s := &Service{PokerService: stub}

			_, msg, err, _ := s.VoteTimeExtend(context.Background(), "game", "user", tt.value)

			assert.Equal(t, tt.seconds, stub.seconds)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			assert.Contains(t, string(msg), `"vote_time_extended"`)
		})
	}
}

func TestVoteTimeout(t *testing.T) {
	for name, expired := range map[string]bool{"ends expired voting": true, "ignores voting with time left": false} {
		t.Run(name, func(t *testing.T) {
			stub := &voteTimerStub{expired: expired}
			s := &Service{PokerService: stub}

			_, msg, err, _ := s.VoteTimeout(context.Background(), "game", "user", "story")

			require.NoError(t, err)
			assert.Equal(t, expired, stub.ended)
			if expired {
				assert.Contains(t, string(msg), `"voting_ended"`)
			} else {
				assert.Nil(t, msg)
			}
		})
	}
}

func TestReviseRejectsInvalidVoteTimeLimit(t *testing.T) {
	s := &Service{}

	for _, value := range []string{`{"voteTimeLimitSec":-1}`, `{"voteTimeLimitSec":3601}`} {
		_, _, err, _ := s.Revise(context.Background(), "game", "user", value)

		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteTimeInvalid, value)
	}
}
