package storyboard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"sync"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var errInvalidWorkshopEvent = errors.New("STORYBOARD_WORKSHOP_EVENT_INVALID")

// roomState is what the service has to know of a room's workshop to decide on every event and message, kept so
// that it doesn't have to ask the database for each of them
type roomState struct {
	paused bool
	// hidden is set while a brainstorm hides stories, or any are still hidden
	hidden bool
	// voting is set while a round of dot voting is open, when what each person put their dots on is private
	voting bool
}

// roomStates keeps the roomState of the storyboards that have been in use
type roomStates struct {
	mu    sync.RWMutex
	rooms map[string]roomState
}

func newRoomStates() *roomStates {
	return &roomStates{rooms: make(map[string]roomState)}
}

func stateOf(w *thunderdome.StoryboardWorkshop) roomState {
	return roomState{
		paused: w.EditingPaused,
		hidden: w.Brainstorm || w.HiddenCount > 0,
		voting: w.DotState == thunderdome.StoryboardDotStateVoting,
	}
}

// remember keeps the state of the room's workshop
func (s *Service) remember(roomID string, w *thunderdome.StoryboardWorkshop) {
	s.states.mu.Lock()
	defer s.states.mu.Unlock()
	s.states.rooms[roomID] = stateOf(w)
}

// stateFor is the state of the room's workshop, read from the database for a room not seen yet
func (s *Service) stateFor(ctx context.Context, roomID string) roomState {
	s.states.mu.RLock()
	state, ok := s.states.rooms[roomID]
	s.states.mu.RUnlock()
	if ok {
		return state
	}

	w, err := s.StoryboardService.GetStoryboardWorkshop(ctx, roomID, "")
	if err != nil {
		// without knowing, hide what could be hidden
		return roomState{paused: false, hidden: true, voting: true}
	}
	s.remember(roomID, w)

	return stateOf(w)
}

// pauseAllowed are the events that still work while editing is paused: showing where a person is, casting dots and
// the ways of leaving or becoming a facilitator
var pauseAllowed = map[string]struct{}{
	"editing_story":      {},
	"add_dot":            {},
	"remove_dot":         {},
	"abandon_storyboard": {},
	"facilitator_self":   {},
}

// guardEvent refuses what changes the board while the facilitators have paused editing
func (s *Service) guardEvent(ctx context.Context, roomID string, userID string, eventType string) error {
	if _, ok := pauseAllowed[eventType]; ok {
		return nil
	}
	if !s.stateFor(ctx, roomID).paused {
		return nil
	}
	if s.StoryboardService.ConfirmStoryboardFacilitator(roomID, userID) == nil {
		return nil
	}

	return thunderdome.ErrStoryboardEditingPaused
}

// redact is what a person is sent of a message: the stories hidden from them are blank, and the dots of others
// are left out
func (s *Service) redact(roomID string, userID string, data []byte) []byte {
	state := s.stateFor(context.Background(), roomID)
	if !state.hidden && !state.voting {
		return data
	}

	var event wshub.SocketEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return data
	}

	if event.Type == "my_dots_updated" {
		var mine struct {
			UserID string `json:"userId"`
		}
		if json.Unmarshal([]byte(event.Value), &mine) != nil || mine.UserID != userID {
			return nil
		}

		return data
	}

	if !state.hidden || !bytes.Contains(data, []byte(`hidden\":true`)) {
		return data
	}
	var value any
	if err := json.Unmarshal([]byte(event.Value), &value); err != nil {
		return data
	}
	masked, err := json.Marshal(maskHidden(value, userID))
	if err != nil {
		return data
	}
	event.Value = string(masked)
	out, err := json.Marshal(event)
	if err != nil {
		return data
	}

	return out
}

// maskHidden blanks the stories in decoded JSON that are hidden from the viewer, as MaskFor does
func maskHidden(value any, viewerID string) any {
	switch v := value.(type) {
	case []any:
		for i := range v {
			v[i] = maskHidden(v[i], viewerID)
		}
	case map[string]any:
		if hidden, _ := v["hidden"].(bool); hidden {
			if author, _ := v["author_id"].(string); author != viewerID || author == "" {
				for _, key := range []string{"name", "content", "points", "link"} {
					v[key] = ""
				}
				for _, key := range []string{"comments", "notes", "label_ids", "criteria", "depends_on"} {
					v[key] = []any{}
				}
				v["assignee_id"] = nil
				v["due_date"] = nil
				v["author_id"] = nil
				v["attachment_count"] = 0
				v["masked"] = true

				return v
			}
		}
		for key := range v {
			v[key] = maskHidden(v[key], viewerID)
		}
	}

	return value
}

// workshopUpdated is the message that gives everyone the state of the workshop
func workshopUpdated(w *thunderdome.StoryboardWorkshop) []byte {
	state, _ := json.Marshal(w)

	return wshub.CreateSocketEvent("workshop_updated", string(state), "")
}

// publicWorkshop reads the state of the workshop as everyone may see it, and keeps what the service has to know of it
func (s *Service) publicWorkshop(ctx context.Context, storyboardID string) (*thunderdome.StoryboardWorkshop, error) {
	w, err := s.StoryboardService.GetStoryboardWorkshop(ctx, storyboardID, "")
	if err != nil {
		return nil, err
	}
	s.remember(storyboardID, w)
	s.workshopChanged(storyboardID)

	return w, nil
}

// changeWorkshop makes a change to the workshop and gives everyone its state
func (s *Service) changeWorkshop(ctx context.Context, storyboardID string, change func() error) (any, []byte, error, bool) {
	if err := change(); err != nil {
		return nil, nil, err, false
	}
	w, err := s.publicWorkshop(ctx, storyboardID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, workshopUpdated(w), nil, false
}

// StartTimer handles starting a countdown for everyone
func (s *Service) StartTimer(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Seconds int `json:"seconds"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	return s.changeWorkshop(ctx, storyboardID, func() error {
		return s.StoryboardService.StartStoryboardTimer(ctx, storyboardID, input.Seconds)
	})
}

// StopTimer handles ending the countdown
func (s *Service) StopTimer(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	return s.changeWorkshop(ctx, storyboardID, func() error {
		return s.StoryboardService.StopStoryboardTimer(ctx, storyboardID)
	})
}

// SetEditingPaused handles pausing or resuming editing for everyone but the facilitators
func (s *Service) SetEditingPaused(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Paused bool `json:"paused"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	return s.changeWorkshop(ctx, storyboardID, func() error {
		return s.StoryboardService.SetStoryboardEditingPaused(ctx, storyboardID, input.Paused)
	})
}

// SetBrainstorm handles turning brainstorm mode on or off
func (s *Service) SetBrainstorm(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	return s.changeWorkshop(ctx, storyboardID, func() error {
		return s.StoryboardService.SetStoryboardBrainstorm(ctx, storyboardID, input.Enabled)
	})
}

// RevealStories handles showing the hidden stories to everyone
func (s *Service) RevealStories(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	goals, err := s.StoryboardService.RevealStoryboardStories(ctx, storyboardID)
	if err != nil {
		return nil, nil, err, false
	}
	w, err := s.publicWorkshop(ctx, storyboardID)
	if err != nil {
		return nil, nil, err, false
	}
	revealed, _ := json.Marshal(map[string]any{"goals": goals, "workshop": w})

	return nil, wshub.CreateSocketEvent("stories_revealed", string(revealed), ""), nil, false
}

// StartDotVoting handles opening a round of dot voting
func (s *Service) StartDotVoting(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Dots int `json:"dots"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}

	return s.changeWorkshop(ctx, storyboardID, func() error {
		return s.StoryboardService.StartStoryboardDotVoting(ctx, storyboardID, input.Dots)
	})
}

// RevealDots handles showing everyone how many dots each story got
func (s *Service) RevealDots(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	return s.changeWorkshop(ctx, storyboardID, func() error {
		return s.StoryboardService.RevealStoryboardDots(ctx, storyboardID)
	})
}

// EndDotVoting handles clearing the dots and turning dot voting off
func (s *Service) EndDotVoting(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	return s.changeWorkshop(ctx, storyboardID, func() error {
		return s.StoryboardService.EndStoryboardDotVoting(ctx, storyboardID)
	})
}

// changeDot puts a dot on a story or takes one back, and tells the person, and only them, how they have them
func (s *Service) changeDot(ctx context.Context, storyboardID string, userID string, storyID string, add bool) (any, []byte, error, bool) {
	mine, err := s.StoryboardService.ChangeStoryboardDot(ctx, storyboardID, userID, storyID, add)
	if err != nil {
		return nil, nil, err, false
	}
	state, _ := json.Marshal(map[string]any{"userId": userID, "myDots": mine})

	return mine, wshub.CreateSocketEvent("my_dots_updated", string(state), userID), nil, false
}

// AddDot handles putting a dot on a story
func (s *Service) AddDot(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	return s.changeDot(ctx, storyboardID, userID, eventValue, true)
}

// RemoveDot handles taking a dot back from a story
func (s *Service) RemoveDot(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	return s.changeDot(ctx, storyboardID, userID, eventValue, false)
}

// maxSharedFilterLength limits the filters and search a facilitator shares
const maxSharedFilterLength = 2000

// ShareView handles a facilitator showing where they are looking on the board, which the others may follow. It is
// passed on and never kept.
func (s *Service) ShareView(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		X     float64 `json:"x"`
		Y     float64 `json:"y"`
		Scale float64 `json:"scale"`
		// Board is the view of the board, goals or releases, and is left as it was when empty
		Board string `json:"board"`
		// Filter is the filters and search as the query of the page address, left as it was when absent
		Filter *string `json:"filter"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	for _, n := range []float64{input.X, input.Y, input.Scale} {
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, nil, errInvalidWorkshopEvent, false
		}
	}
	if input.Board != "" && input.Board != "goals" && input.Board != "releases" {
		return nil, nil, errInvalidWorkshopEvent, false
	}
	if input.Filter != nil && len(*input.Filter) > maxSharedFilterLength {
		return nil, nil, errInvalidWorkshopEvent, false
	}
	shared, _ := json.Marshal(map[string]any{
		"x": math.Min(math.Max(input.X, 0), 1), "y": math.Min(math.Max(input.Y, 0), 1),
		"scale": math.Min(math.Max(input.Scale, 0.1), 5), "board": input.Board, "filter": input.Filter,
	})

	return nil, wshub.CreateSocketEvent("view_shared", string(shared), userID), nil, false
}

// EditingStory handles a person showing that they have a story open to change, or that they have stopped. It is
// passed on and never kept.
func (s *Service) EditingStory(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID string `json:"storyId"`
		Editing bool   `json:"editing"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	if _, err := uuid.Parse(input.StoryID); err != nil {
		return nil, nil, errInvalidWorkshopEvent, false
	}
	// a story hidden from the person isn't theirs to be seen editing
	if hidden, err := s.StoryboardService.StoryHiddenFrom(ctx, storyboardID, input.StoryID, userID); err != nil || hidden {
		return nil, nil, errInvalidWorkshopEvent, false
	}
	editing, _ := json.Marshal(input)

	return nil, wshub.CreateSocketEvent("story_editing", string(editing), userID), nil, false
}

// DraggingStory handles a person showing that they are dragging a story to another place, or that they have let go.
// It is passed on and only remembered in memory as a claim, which others can't move the story under. The move itself
// is saved by move_story or assign_story_release when it is dropped.
func (s *Service) DraggingStory(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		StoryID  string `json:"storyId"`
		Dragging bool   `json:"dragging"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	if _, err := uuid.Parse(input.StoryID); err != nil {
		return nil, nil, errInvalidWorkshopEvent, false
	}
	// a story hidden from the person isn't theirs to be seen moving
	if hidden, err := s.StoryboardService.StoryHiddenFrom(ctx, storyboardID, input.StoryID, userID); err != nil || hidden {
		return nil, nil, errInvalidWorkshopEvent, false
	}
	if input.Dragging {
		// clients send it again every few seconds while they hold the story, which keeps the claim alive
		if err := s.claims.Claim(storyboardID, "", input.StoryID, userID); err != nil {
			return nil, nil, err, false
		}
	} else if !s.claims.Release(storyboardID, "", input.StoryID, userID) {
		// nothing was held, there is nothing to tell
		return nil, nil, nil, false
	}
	dragging, _ := json.Marshal(input)

	return nil, wshub.CreateSocketEvent("story_dragging", string(dragging), userID), nil, false
}

// forget drops what is remembered of the room's workshop, to be read again when next needed
func (s *Service) forget(roomID string) {
	s.states.mu.Lock()
	defer s.states.mu.Unlock()
	delete(s.states.rooms, roomID)
}

// workshopChanged tells the other nodes that the state of the room's workshop has changed
func (s *Service) workshopChanged(roomID string) {
	if s.hub != nil {
		s.hub.Invalidate(roomID, "workshop")
	}
}
