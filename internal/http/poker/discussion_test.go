package poker

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type discussionStub struct {
	PokerDataSvc
	calls []string
	err   error
}

func (s *discussionStub) SetVote(_ string, _ string, _ string, value string) ([]*thunderdome.Story, bool, error) {
	s.calls = append(s.calls, "vote:"+value)
	return []*thunderdome.Story{}, false, nil
}

func (s *discussionStub) SetVoteComment(_ string, _ string, _ string, comment string) ([]*thunderdome.Story, error) {
	s.calls = append(s.calls, "comment:"+comment)
	return []*thunderdome.Story{}, s.err
}

func (s *discussionStub) SetStoryNotes(_ string, _ string, notes string) ([]*thunderdome.Story, error) {
	s.calls = append(s.calls, "notes:"+notes)
	return []*thunderdome.Story{}, s.err
}

func (s *discussionStub) SetStoryNeedsInfo(_ string, _ string, needsInfo bool, note string) ([]*thunderdome.Story, error) {
	s.calls = append(s.calls, fmt.Sprintf("needsinfo:%t:%s", needsInfo, note))
	return []*thunderdome.Story{}, s.err
}

func (s *discussionStub) SetFinalRationale(_ string, _ string, rationale string) ([]*thunderdome.Story, error) {
	s.calls = append(s.calls, "rationale:"+rationale)
	return []*thunderdome.Story{}, s.err
}

func (s *discussionStub) FinalizeStory(_ string, _ string, points string) ([]*thunderdome.Story, error) {
	s.calls = append(s.calls, "finalize:"+points)
	return []*thunderdome.Story{}, nil
}

func (s *discussionStub) GetStories(string, string) []*thunderdome.Story { return nil }

func TestDiscussionEvents(t *testing.T) {
	tests := []struct {
		name  string
		event func(*Service) func(context.Context, string, string, string) (any, []byte, error, bool)
		value string
		err   error
		calls []string
	}{
		{name: "a vote without a reason leaves the reason alone", value: `{"planId":"s","voteValue":"3"}`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.UserVote
			},
			calls: []string{"vote:3"}},
		{name: "a vote with a reason", value: `{"planId":"s","voteValue":"3","comment":"risky"}`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.UserVote
			},
			calls: []string{"vote:3", "comment:risky"}},
		{name: "a vote with its reason cleared", value: `{"planId":"s","voteValue":"3","comment":""}`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.UserVote
			},
			calls: []string{"vote:3", "comment:"}},
		{name: "a vote whose reason is refused", value: `{"planId":"s","voteValue":"3","comment":"x"}`, err: thunderdome.ErrPokerTextTooLong,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.UserVote
			},
			calls: []string{"vote:3", "comment:x"}},
		{name: "finalizing with a reason", value: `{"planId":"s","planPoints":"5","rationale":"the higher"}`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.StoryFinalize
			},
			calls: []string{"finalize:5", "rationale:the higher"}},
		{name: "finalizing without a reason", value: `{"planId":"s","planPoints":"5"}`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.StoryFinalize
			},
			calls: []string{"finalize:5"}},
		{name: "notes", value: `{"planId":"s","notes":"<p>hi</p>"}`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.StoryNotes
			},
			calls: []string{"notes:<p>hi</p>"}},
		{name: "a final reason", value: `{"planId":"s","rationale":"because"}`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.StoryRationale
			},
			calls: []string{"rationale:because"}},
		{name: "a story needing information", value: `{"planId":"s","needsInfo":true,"note":"api spec"}`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.StoryNeedsInfo
			},
			calls: []string{"needsinfo:true:api spec"}},
		{name: "not json", value: `nope`,
			event: func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
				return s.StoryNotes
			},
			err: assert.AnError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &discussionStub{err: tt.err}
			s := &Service{PokerService: stub}

			_, msg, err, _ := tt.event(s)(context.Background(), "g", "u", tt.value)

			if tt.err != nil {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, msg)
			}
			assert.Equal(t, tt.calls, stub.calls)
		})
	}
}
