package poker

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type affinityPokerStub struct {
	PokerDataSvc
	err       error
	hidden    bool
	phase     string
	moves     int
	estimates []thunderdome.AffinityEstimate
}

func (s *affinityPokerStub) SetAffinityPhase(_ context.Context, _ string, phase string) error {
	s.phase = phase
	return s.err
}

func (s *affinityPokerStub) CheckAffinityMove(_ context.Context, _ string, _ string, _ string) (bool, error) {
	return s.hidden, s.err
}

func (s *affinityPokerStub) MoveAffinityCard(_ context.Context, _ string, userID string, storyID string, column string) (*thunderdome.AffinityCard, error) {
	if s.err != nil {
		return nil, s.err
	}
	s.moves++
	card := &thunderdome.AffinityCard{StoryID: storyID, Column: column, MovedBy: userID}
	if s.hidden {
		card.MovedBy = ""
	}

	return card, nil
}

func (s *affinityPokerStub) ConfirmAffinityEstimates(_ context.Context, _ string) ([]thunderdome.AffinityEstimate, error) {
	s.phase = thunderdome.PokerAffinityPhaseConfirmed
	return s.estimates, s.err
}

func (s *affinityPokerStub) GetGameByID(_ string, _ string) (*thunderdome.Poker, error) {
	return &thunderdome.Poker{
		AffinityPhase:   &s.phase,
		FacilitatorCode: "secret",
		Stories:         []*thunderdome.Story{{ID: "story"}},
	}, nil
}

type boardQueueStub struct{ queued []string }

func (q *boardQueueStub) QueueEstimate(_ context.Context, _ string, _ string, storyID string) error {
	q.queued = append(q.queued, storyID)
	return nil
}

type boardStoryboardStub struct{ applied map[string]string }

func (s *boardStoryboardStub) ApplyPokerEstimate(_ context.Context, storyID string, points string) (string, error) {
	s.applied[storyID] = points
	return "storyboard", nil
}

func (s *affinityPokerStub) PassAffinityTurn(_ context.Context, _ string, userID string) (*thunderdome.AffinityTurn, error) {
	if userID != "alice" {
		return nil, thunderdome.ErrPokerNotYourTurn
	}
	return &thunderdome.AffinityTurn{Style: "turns", UserID: "bob"}, nil
}

func (s *affinityPokerStub) SetAffinityStyle(_ context.Context, _ string, style string) (*thunderdome.AffinityTurn, error) {
	return &thunderdome.AffinityTurn{Style: style}, nil
}

func (s *affinityPokerStub) SkipAffinityTurn(_ context.Context, _ string, userID string) (*thunderdome.AffinityTurn, error) {
	return &thunderdome.AffinityTurn{Style: "turns", UserID: "after " + userID}, nil
}

func (s *affinityPokerStub) StartAffinityVote(_ context.Context, _ string, storyID string) ([]*thunderdome.Story, error) {
	return []*thunderdome.Story{{ID: storyID, Active: true}}, nil
}

func (s *affinityPokerStub) MoveAffinityVoteCard(_ context.Context, _ string, storyID string, column string) (*thunderdome.AffinityCard, error) {
	if column == "" {
		return nil, thunderdome.ErrPokerColumnInvalid
	}
	return &thunderdome.AffinityCard{StoryID: storyID, Column: column}, nil
}

const affinityStoryID = "6dc12b35-5a4d-4b1e-8b0a-6e0c4a0f0a11"

func affinityService(stub *affinityPokerStub) *Service {
	return &Service{PokerService: stub, cards: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrPokerCardHeld, nil)}
}

func decodeEvent(t *testing.T, msg []byte) wshub.SocketEvent {
	t.Helper()
	var event wshub.SocketEvent
	require.NoError(t, json.Unmarshal(msg, &event))

	return event
}

func TestAffinityPhase(t *testing.T) {
	stub := &affinityPokerStub{}
	_, msg, err, _ := affinityService(stub).AffinityPhase(context.Background(), "game", "user", `{"phase":"sorting"}`)
	require.NoError(t, err)

	event := decodeEvent(t, msg)
	assert.Equal(t, "affinity_updated", event.Type)
	assert.Contains(t, event.Value, `"affinityPhase":"sorting"`)
	assert.Contains(t, event.Value, `"id":"story"`)
	assert.NotContains(t, event.Value, "secret")

	stub.err = thunderdome.ErrPokerPhaseInvalid
	_, msg, err, _ = affinityService(stub).AffinityPhase(context.Background(), "game", "user", `{"phase":"setup"}`)
	assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
	assert.Nil(t, msg)
}

func TestCardMove(t *testing.T) {
	ctx := context.Background()
	move := `{"planId":"` + affinityStoryID + `","column":"5"}`
	hold := `{"planId":"` + affinityStoryID + `"}`

	t.Run("everyone is told where the card went and who moved it", func(t *testing.T) {
		_, msg, err, _ := affinityService(&affinityPokerStub{}).CardMove(ctx, "game", "alice", move)
		require.NoError(t, err)

		event := decodeEvent(t, msg)
		assert.Equal(t, "card_moved", event.Type)
		assert.Equal(t, "alice", event.UserID)
		assert.JSONEq(t, `{"planId":"`+affinityStoryID+`","column":"5","contested":false}`, event.Value)
	})

	t.Run("a held card can't be moved or held by anyone else until it is let go", func(t *testing.T) {
		stub := &affinityPokerStub{}
		s := affinityService(stub)

		_, msg, err, _ := s.CardHold(ctx, "game", "alice", hold)
		require.NoError(t, err)
		assert.Equal(t, "card_held", decodeEvent(t, msg).Type)

		_, _, err, _ = s.CardHold(ctx, "game", "bob", hold)
		assert.ErrorIs(t, err, thunderdome.ErrPokerCardHeld)
		_, _, err, _ = s.CardMove(ctx, "game", "bob", move)
		assert.ErrorIs(t, err, thunderdome.ErrPokerCardHeld)
		assert.Zero(t, stub.moves)

		// moving the card lets go of it
		_, _, err, _ = s.CardMove(ctx, "game", "alice", move)
		require.NoError(t, err)
		_, _, err, _ = s.CardMove(ctx, "game", "bob", move)
		assert.NoError(t, err)
	})

	t.Run("letting go tells the others only when the card was held", func(t *testing.T) {
		s := affinityService(&affinityPokerStub{})

		_, msg, err, _ := s.CardRelease(ctx, "game", "alice", hold)
		require.NoError(t, err)
		assert.Nil(t, msg)

		_, _, _, _ = s.CardHold(ctx, "game", "alice", hold)
		_, msg, err, _ = s.CardRelease(ctx, "game", "alice", hold)
		require.NoError(t, err)
		assert.Equal(t, "card_released", decodeEvent(t, msg).Type)
	})

	t.Run("someone who may not move a card can't hold it", func(t *testing.T) {
		s := affinityService(&affinityPokerStub{err: thunderdome.ErrPokerSpectatorMove})

		_, msg, err, _ := s.CardHold(ctx, "game", "watcher", hold)
		assert.ErrorIs(t, err, thunderdome.ErrPokerSpectatorMove)
		assert.Nil(t, msg)
	})

	t.Run("hidden identity leaves out who holds and moves cards", func(t *testing.T) {
		s := affinityService(&affinityPokerStub{hidden: true})

		for _, handle := range []func() ([]byte, error){
			func() ([]byte, error) { _, msg, err, _ := s.CardHold(ctx, "game", "alice", hold); return msg, err },
			func() ([]byte, error) { _, msg, err, _ := s.CardRelease(ctx, "game", "alice", hold); return msg, err },
			func() ([]byte, error) { _, msg, err, _ := s.CardMove(ctx, "game", "alice", move); return msg, err },
		} {
			msg, err := handle()
			require.NoError(t, err)
			assert.NotContains(t, string(msg), "alice")
		}
	})

	t.Run("a card id that isn't one is refused", func(t *testing.T) {
		s := affinityService(&affinityPokerStub{})

		_, _, err, _ := s.CardHold(ctx, "game", "alice", `{"planId":"nope"}`)
		assert.Error(t, err)
		_, _, err, _ = s.CardMove(ctx, "game", "alice", `{"planId":"nope","column":"5"}`)
		assert.Error(t, err)
	})
}

func TestAffinityConfirm(t *testing.T) {
	stub := &affinityPokerStub{estimates: []thunderdome.AffinityEstimate{{StoryID: "a", Points: "3"}, {StoryID: "b", Points: "5"}}}
	s := affinityService(stub)
	queue := &boardQueueStub{}
	s.EnableEstimatePush(queue)
	boards := &boardStoryboardStub{applied: map[string]string{}}
	changed := 0
	s.EnableStoryboardEstimates(boards, func(string) { changed++ })

	_, msg, err, _ := s.AffinityConfirm(context.Background(), "game", "user", "")
	require.NoError(t, err)

	event := decodeEvent(t, msg)
	assert.Equal(t, "affinity_updated", event.Type)
	assert.Contains(t, event.Value, `"affinityPhase":"confirmed"`)
	assert.Equal(t, []string{"a", "b"}, queue.queued)
	assert.Equal(t, map[string]string{"a": "3", "b": "5"}, boards.applied)
	assert.Equal(t, 1, changed, "a storyboard is refreshed once however many of its stories changed")
}

func TestAffinityTurns(t *testing.T) {
	ctx := context.Background()
	s := affinityService(&affinityPokerStub{hidden: true})
	turn := func(t *testing.T, msg []byte) thunderdome.AffinityTurn {
		t.Helper()
		event := decodeEvent(t, msg)
		assert.Equal(t, "affinity_turn", event.Type)
		var value thunderdome.AffinityTurn
		require.NoError(t, json.Unmarshal([]byte(event.Value), &value))

		return value
	}

	_, msg, err, _ := s.AffinityStyle(ctx, "game", "facilitator", `{"style":"turns"}`)
	require.NoError(t, err)
	assert.Equal(t, "turns", turn(t, msg).Style)

	// whose turn it is is told even when voter identities are hidden
	_, msg, err, _ = s.AffinityPass(ctx, "game", "alice", "")
	require.NoError(t, err)
	assert.Equal(t, "bob", turn(t, msg).UserID)

	_, msg, err, _ = s.AffinitySkip(ctx, "game", "facilitator", `{"userId":"bob"}`)
	require.NoError(t, err)
	assert.Equal(t, "after bob", turn(t, msg).UserID)

	_, _, err, _ = s.AffinityPass(ctx, "game", "bob", "")
	assert.ErrorIs(t, err, thunderdome.ErrPokerNotYourTurn)
}

func TestAffinityVote(t *testing.T) {
	ctx := context.Background()
	s := affinityService(&affinityPokerStub{})

	_, msg, err, _ := s.AffinityVote(ctx, "game", "facilitator", affinityStoryID)
	require.NoError(t, err)
	assert.Equal(t, "plan_activated", decodeEvent(t, msg).Type)

	_, msg, err, _ = s.AffinityVoteColumn(ctx, "game", "facilitator", `{"planId":"`+affinityStoryID+`","column":"3"}`)
	require.NoError(t, err)
	assert.Equal(t, "affinity_updated", decodeEvent(t, msg).Type)

	_, _, err, _ = s.AffinityVoteColumn(ctx, "game", "facilitator", `{"planId":"`+affinityStoryID+`","column":""}`)
	assert.ErrorIs(t, err, thunderdome.ErrPokerColumnInvalid)
}
