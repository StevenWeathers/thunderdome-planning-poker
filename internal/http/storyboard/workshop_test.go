package storyboard

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	workshopBoard = "board-1"
	workshopStory = "11111111-1111-4111-8111-111111111111"
)

type workshopStub struct {
	StoryboardDataSvc
	workshop    *thunderdome.StoryboardWorkshop
	calls       []string
	err         error
	facilitator bool
	hidden      bool
	dots        map[string]int
	reads       int
}

func newWorkshopStub() *workshopStub {
	return &workshopStub{workshop: thunderdome.NewStoryboardWorkshop(), dots: map[string]int{workshopStory: 1}}
}

func (s *workshopStub) GetStoryboardWorkshop(context.Context, string, string) (*thunderdome.StoryboardWorkshop, error) {
	s.reads++
	return s.workshop, nil
}

func (s *workshopStub) ConfirmStoryboardFacilitator(string, string) error {
	if s.facilitator {
		return nil
	}

	return errors.New("not a facilitator")
}

func (s *workshopStub) StoryHiddenFrom(context.Context, string, string, string) (bool, error) {
	return s.hidden, nil
}

func (s *workshopStub) StartStoryboardTimer(_ context.Context, _ string, seconds int) error {
	s.calls = append(s.calls, "timer:"+string(rune('0'+seconds/60)))
	return s.err
}

func (s *workshopStub) StopStoryboardTimer(context.Context, string) error {
	s.calls = append(s.calls, "stop")
	return s.err
}

func (s *workshopStub) SetStoryboardEditingPaused(_ context.Context, _ string, paused bool) error {
	s.workshop.EditingPaused = paused
	return s.err
}

func (s *workshopStub) SetStoryboardBrainstorm(_ context.Context, _ string, on bool) error {
	s.workshop.Brainstorm = on
	return s.err
}

func (s *workshopStub) RevealStoryboardStories(context.Context, string) ([]*thunderdome.StoryboardGoal, error) {
	s.workshop.HiddenCount = 0
	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.err
}

func (s *workshopStub) StartStoryboardDotVoting(_ context.Context, _ string, dots int) error {
	s.workshop.DotState = thunderdome.StoryboardDotStateVoting
	s.workshop.DotsPerUser = dots
	return s.err
}

func (s *workshopStub) ChangeStoryboardDot(_ context.Context, _ string, _ string, _ string, add bool) (map[string]int, error) {
	if s.err != nil {
		return nil, s.err
	}
	if add {
		s.dots[workshopStory]++
	}
	return s.dots, nil
}

func decode(t *testing.T, msg []byte) wshub.SocketEvent {
	t.Helper()
	var event wshub.SocketEvent
	require.NoError(t, json.Unmarshal(msg, &event))

	return event
}

func TestWorkshopEvents(t *testing.T) {
	ctx := context.Background()

	t.Run("a timer is started and everyone is given the workshop", func(t *testing.T) {
		stub := newWorkshopStub()
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, msg, err, _ := s.StartTimer(ctx, workshopBoard, "user", `{"seconds":300}`)

		require.NoError(t, err)
		assert.Equal(t, []string{"timer:5"}, stub.calls)
		assert.Equal(t, "workshop_updated", decode(t, msg).Type)
	})

	t.Run("a timer that the data service refuses is not announced", func(t *testing.T) {
		stub := newWorkshopStub()
		stub.err = thunderdome.ErrStoryboardTimerInvalid
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, msg, err, _ := s.StartTimer(ctx, workshopBoard, "user", `{"seconds":1}`)

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardTimerInvalid)
		assert.Nil(t, msg)
	})

	t.Run("invalid input is refused", func(t *testing.T) {
		s := &Service{StoryboardService: newWorkshopStub(), states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		for _, call := range []func() error{
			func() error { _, _, err, _ := s.StartTimer(ctx, workshopBoard, "u", "nope"); return err },
			func() error { _, _, err, _ := s.SetEditingPaused(ctx, workshopBoard, "u", "nope"); return err },
			func() error { _, _, err, _ := s.SetBrainstorm(ctx, workshopBoard, "u", "nope"); return err },
			func() error { _, _, err, _ := s.StartDotVoting(ctx, workshopBoard, "u", "nope"); return err },
			func() error { _, _, err, _ := s.ShareView(ctx, workshopBoard, "u", "nope"); return err },
			func() error { _, _, err, _ := s.EditingStory(ctx, workshopBoard, "u", "nope"); return err },
			func() error { _, _, err, _ := s.DraggingStory(ctx, workshopBoard, "u", "nope"); return err },
		} {
			assert.Error(t, call())
		}
	})

	t.Run("pausing editing and brainstorming are kept for the guard and the redactor", func(t *testing.T) {
		stub := newWorkshopStub()
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, _, err, _ := s.SetEditingPaused(ctx, workshopBoard, "u", `{"paused":true}`)
		require.NoError(t, err)
		_, _, err, _ = s.SetBrainstorm(ctx, workshopBoard, "u", `{"enabled":true}`)
		require.NoError(t, err)

		state := s.stateFor(ctx, workshopBoard)
		assert.True(t, state.paused)
		assert.True(t, state.hidden)
		assert.Zero(t, stub.reads-2, "the state is remembered, not read again for each event")
	})

	t.Run("revealing sends the goals with the workshop", func(t *testing.T) {
		stub := newWorkshopStub()
		stub.workshop.HiddenCount = 3
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, msg, err, _ := s.RevealStories(ctx, workshopBoard, "u", "")

		require.NoError(t, err)
		event := decode(t, msg)
		assert.Equal(t, "stories_revealed", event.Type)
		assert.Contains(t, event.Value, `"goals"`)
		assert.False(t, s.stateFor(ctx, workshopBoard).hidden)
	})

	t.Run("dots are told to the person who cast them, and only them", func(t *testing.T) {
		s := &Service{StoryboardService: newWorkshopStub(), states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		result, msg, err, _ := s.AddDot(ctx, workshopBoard, "caster", workshopStory)

		require.NoError(t, err)
		assert.Equal(t, map[string]int{workshopStory: 2}, result)
		event := decode(t, msg)
		assert.Equal(t, "my_dots_updated", event.Type)
		assert.JSONEq(t, `{"userId":"caster","myDots":{"`+workshopStory+`":2}}`, event.Value)
	})

	t.Run("a dot the data service refuses is not announced", func(t *testing.T) {
		stub := newWorkshopStub()
		stub.err = thunderdome.ErrStoryboardNoDotsLeft
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, msg, err, _ := s.AddDot(ctx, workshopBoard, "caster", workshopStory)

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNoDotsLeft)
		assert.Nil(t, msg)
	})

	t.Run("a shared view is kept in range and passed on with who shared it", func(t *testing.T) {
		s := &Service{StoryboardService: newWorkshopStub(), states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, msg, err, _ := s.ShareView(ctx, workshopBoard, "facilitator", `{"x":2,"y":-1,"scale":50}`)

		require.NoError(t, err)
		event := decode(t, msg)
		assert.Equal(t, "view_shared", event.Type)
		assert.Equal(t, "facilitator", event.UserID)
		assert.JSONEq(t, `{"x":1,"y":0,"scale":5,"board":"","filter":null}`, event.Value)
	})

	t.Run("a shared view carries the view of the board, goals or releases, and nothing else", func(t *testing.T) {
		s := &Service{StoryboardService: newWorkshopStub(), states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, msg, err, _ := s.ShareView(ctx, workshopBoard, "facilitator", `{"x":0,"y":0,"scale":1,"board":"releases","filter":"q=a"}`)
		require.NoError(t, err)
		assert.JSONEq(t, `{"x":0,"y":0,"scale":1,"board":"releases","filter":"q=a"}`, decode(t, msg).Value)

		_, _, err, _ = s.ShareView(ctx, workshopBoard, "facilitator", `{"x":0,"y":0,"scale":1,"board":"<script>"}`)
		assert.Error(t, err)
	})

	t.Run("editing is passed on for a story the person can see", func(t *testing.T) {
		s := &Service{StoryboardService: newWorkshopStub(), states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, msg, err, _ := s.EditingStory(ctx, workshopBoard, "editor", `{"storyId":"`+workshopStory+`","editing":true}`)

		require.NoError(t, err)
		event := decode(t, msg)
		assert.Equal(t, "story_editing", event.Type)
		assert.Equal(t, "editor", event.UserID)
	})

	t.Run("editing is not passed on for a story hidden from the person, or one that is no ID", func(t *testing.T) {
		stub := newWorkshopStub()
		stub.hidden = true
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, _, err, _ := s.EditingStory(ctx, workshopBoard, "editor", `{"storyId":"`+workshopStory+`","editing":true}`)
		assert.Error(t, err)

		stub.hidden = false
		_, _, err, _ = s.EditingStory(ctx, workshopBoard, "editor", `{"storyId":"not-an-id","editing":true}`)
		assert.Error(t, err)
	})
}

func TestDraggingStory(t *testing.T) {
	ctx := context.Background()

	t.Run("dragging is passed on for a story the person can see", func(t *testing.T) {
		s := &Service{StoryboardService: newWorkshopStub(), states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, msg, err, _ := s.DraggingStory(ctx, workshopBoard, "mover", `{"storyId":"`+workshopStory+`","dragging":true}`)

		require.NoError(t, err)
		event := decode(t, msg)
		assert.Equal(t, "story_dragging", event.Type)
		assert.Equal(t, "mover", event.UserID)
	})

	t.Run("dragging is not passed on for a hidden story or one that is no ID", func(t *testing.T) {
		stub := newWorkshopStub()
		stub.hidden = true
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

		_, _, err, _ := s.DraggingStory(ctx, workshopBoard, "mover", `{"storyId":"`+workshopStory+`","dragging":true}`)
		assert.Error(t, err)

		stub.hidden = false
		_, _, err, _ = s.DraggingStory(ctx, workshopBoard, "mover", `{"storyId":"not-an-id","dragging":true}`)
		assert.Error(t, err)
	})
}

func TestGuardEvent(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		paused      bool
		facilitator bool
		event       string
		wantErr     bool
	}{
		{name: "edits are allowed while editing is not paused", event: "update_story_name"},
		{name: "edits are refused while it is paused", paused: true, event: "update_story_name", wantErr: true},
		{name: "adding stories is refused as well", paused: true, event: "add_story", wantErr: true},
		{name: "facilitators still edit", paused: true, facilitator: true, event: "update_story_name"},
		{name: "dots are cast while it is paused", paused: true, event: "add_dot"},
		{name: "showing who edits still works", paused: true, event: "editing_story"},
		{name: "leaving still works", paused: true, event: "abandon_storyboard"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := newWorkshopStub()
			stub.workshop.EditingPaused = tt.paused
			stub.facilitator = tt.facilitator
			s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}

			err := s.guardEvent(ctx, workshopBoard, "user", tt.event)

			if tt.wantErr {
				assert.ErrorIs(t, err, thunderdome.ErrStoryboardEditingPaused)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func goalsMessage(t *testing.T) []byte {
	t.Helper()
	author := "author"
	stories := []*thunderdome.StoryboardStory{
		{ID: "mine", Name: "Mine", Hidden: true, AuthorID: &author},
		{ID: "theirs", Name: "Theirs", Hidden: true, AuthorID: strPtr("other")},
		{ID: "open", Name: "Open"},
	}
	goals := []*thunderdome.StoryboardGoal{{Columns: []*thunderdome.StoryboardColumn{{Stories: stories}}}}

	return storiesUpdated(goals)
}

func strPtr(s string) *string { return &s }

func storyNames(t *testing.T, msg []byte) map[string]string {
	t.Helper()
	var goals []struct {
		Columns []struct {
			Stories []struct {
				ID     string `json:"id"`
				Name   string `json:"name"`
				Masked bool   `json:"masked"`
			} `json:"stories"`
		} `json:"columns"`
	}
	require.NoError(t, json.Unmarshal([]byte(decode(t, msg).Value), &goals))
	names := map[string]string{}
	for _, story := range goals[0].Columns[0].Stories {
		names[story.ID] = story.Name
		if story.Masked {
			names[story.ID] += "(masked)"
		}
	}

	return names
}

func TestRedact(t *testing.T) {
	brainstorm := func() *Service {
		stub := newWorkshopStub()
		stub.workshop.Brainstorm = true
		return &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}
	}

	t.Run("a brainstorm hides the stories of others from a person, and nothing else", func(t *testing.T) {
		msg := goalsMessage(t)

		got := storyNames(t, brainstorm().redact(workshopBoard, "author", msg))

		assert.Equal(t, map[string]string{"mine": "Mine", "theirs": "(masked)", "open": "Open"}, got)
	})

	t.Run("a reader that is nobody's author sees every hidden story blank", func(t *testing.T) {
		got := storyNames(t, brainstorm().redact(workshopBoard, "facilitator", goalsMessage(t)))

		assert.Equal(t, map[string]string{"mine": "(masked)", "theirs": "(masked)", "open": "Open"}, got)
	})

	t.Run("leaves the message alone when nothing is hidden", func(t *testing.T) {
		s := &Service{StoryboardService: newWorkshopStub(), states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}
		msg := goalsMessage(t)

		assert.Equal(t, msg, s.redact(workshopBoard, "other", msg))
	})

	t.Run("masks the same as the story does for the storyboard it is sent in full", func(t *testing.T) {
		author := "author"
		story := &thunderdome.StoryboardStory{
			ID: "s", Name: "Secret", Content: "c", Hidden: true, AuthorID: &author, LabelIDs: []string{"l"},
		}
		board := &thunderdome.Storyboard{Goals: []*thunderdome.StoryboardGoal{{Columns: []*thunderdome.StoryboardColumn{{
			Stories: []*thunderdome.StoryboardStory{story},
		}}}}}
		viaJSON, _ := json.Marshal(board.Goals)
		out := brainstorm().redact(workshopBoard, "viewer", wshub.CreateSocketEvent("story_updated", string(viaJSON), ""))

		board.MaskHiddenStories("viewer")
		viaStruct, _ := json.Marshal(board.Goals)

		assert.JSONEq(t, string(viaStruct), decode(t, out).Value)
	})

	t.Run("a person's dots are for them alone", func(t *testing.T) {
		stub := newWorkshopStub()
		stub.workshop.DotState = thunderdome.StoryboardDotStateVoting
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}
		msg := wshub.CreateSocketEvent("my_dots_updated", `{"userId":"caster","myDots":{"s":2}}`, "caster")

		assert.Equal(t, msg, s.redact(workshopBoard, "caster", msg))
		assert.Nil(t, s.redact(workshopBoard, "someone-else", msg))
	})
}
