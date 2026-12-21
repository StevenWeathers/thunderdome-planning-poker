package storyboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

type eventHandler = func(ctx context.Context, roomID string, userID string, value string) (any, []byte, error, bool)

// loggedEvents are the events that change the storyboard, which its history is made of
var loggedEvents = map[string]struct{}{
	"add_goal": {}, "revise_goal": {}, "delete_goal": {}, "move_goal": {},
	"add_column": {}, "revise_column": {}, "delete_column": {}, "delete_columns": {}, "move_column": {},
	"column_persona_add": {}, "column_persona_remove": {},
	"add_activity": {}, "revise_activity": {}, "delete_activity": {}, "move_activity": {}, "set_column_activity": {},
	"add_story": {}, "update_story_name": {}, "update_story_content": {}, "update_story_color": {},
	"update_story_points": {}, "update_story_closed": {}, "update_story_status": {}, "update_story_link": {},
	"move_story": {}, "delete_story": {}, "delete_stories": {}, "bulk_update_stories": {},
	"archive_stories": {}, "restore_stories": {},
	"add_release": {}, "revise_release": {}, "delete_release": {}, "move_release": {}, "assign_story_release": {},
	"update_story_assignee": {}, "update_story_due_date": {}, "update_story_labels": {},
	"add_label": {}, "revise_label": {}, "delete_label": {},
	"add_story_note": {}, "add_story_criterion": {}, "add_story_dependency": {},
	"add_persona": {}, "update_persona": {}, "delete_persona": {}, "load_persona_template": {},
	"revise_color_legend": {}, "set_journey_enabled": {}, "update_journey_cell": {},
	"edit_storyboard": {},
}

// unloggedChanges are the changes people make to a storyboard that its history leaves out
var unloggedChanges = map[string]struct{}{
	"add_story_comment": {}, "edit_story_comment": {}, "delete_story_comment": {},
	"story_comment_reaction_add": {}, "story_comment_reaction_delete": {},
	"delete_story_note": {}, "edit_story_criterion": {}, "toggle_story_criterion": {}, "delete_story_criterion": {},
	"delete_story_dependency": {}, "add_dot": {}, "remove_dot": {}, "set_story_template": {},
}

// pruneEvery is how often the events of a storyboard that are too old are forgotten
const pruneEvery = time.Hour

type pruned struct {
	mu   sync.Mutex
	last map[string]time.Time
}

// due reports whether the storyboard's old events should be forgotten now, and notes that they are
func (p *pruned) due(storyboardID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last == nil {
		p.last = make(map[string]time.Time)
	}
	if time.Since(p.last[storyboardID]) < pruneEvery {
		return false
	}
	p.last[storyboardID] = time.Now()

	return true
}

// withActivity has a storyboard marked as updated when a handler that changes it succeeds, whether or not its history
// is kept
func (s *Service) withActivity(eventType string, handler eventHandler) eventHandler {
	_, logged := loggedEvents[eventType]
	if _, unlogged := unloggedChanges[eventType]; !logged && !unlogged {
		return handler
	}

	return func(ctx context.Context, roomID string, userID string, value string) (any, []byte, error, bool) {
		result, msg, err, flag := handler(ctx, roomID, userID, value)
		if err == nil {
			// the person's request may be over by the time this finishes
			if err := s.StoryboardService.TouchStoryboard(context.WithoutCancel(ctx), roomID); err != nil {
				s.logger.Error("touch storyboard error", zap.Error(err), zap.String("storyboard_id", roomID),
					zap.String("event_type", eventType))
			}
		}

		return result, msg, err, flag
	}
}

// withHistory has what a handler does noted in the history of the storyboard when it succeeds
func (s *Service) withHistory(eventType string, handler eventHandler) eventHandler {
	if _, ok := loggedEvents[eventType]; !ok || s.config.HistoryDays <= 0 {
		return handler
	}

	return func(ctx context.Context, roomID string, userID string, value string) (any, []byte, error, bool) {
		subject := ""
		if eventType == "delete_story" {
			// once it is deleted the story has no name to look up
			subject = s.StoryboardService.StoryboardStoryName(ctx, roomID, value)
		}

		result, msg, err, flag := handler(ctx, roomID, userID, value)
		if err == nil {
			s.recordHistory(ctx, roomID, userID, eventType, value, subject)
		}

		return result, msg, err, flag
	}
}

// RecordHistory notes something done outside of the websocket events, like restoring a snapshot
func (s *Service) RecordHistory(ctx context.Context, storyboardID string, userID string, eventType string, subject string) {
	if s.config.HistoryDays <= 0 {
		return
	}
	s.note(ctx, storyboardID, userID, eventType, "", subject, "")
}

func (s *Service) recordHistory(ctx context.Context, roomID string, userID string, eventType string, value string, subject string) {
	storyID, name, detail := describeEvent(eventType, value)
	if subject == "" {
		subject = name
	}
	s.note(ctx, roomID, userID, eventType, storyID, subject, detail)
}

func (s *Service) note(ctx context.Context, storyboardID string, userID string, eventType string, storyID string, subject string, detail string) {
	// the person's request may be over by the time this finishes
	ctx = context.WithoutCancel(ctx)
	if err := s.StoryboardService.RecordStoryboardEvent(ctx, storyboardID, userID, eventType, storyID, subject, detail); err != nil {
		s.logger.Error("record storyboard event error", zap.Error(err), zap.String("storyboard_id", storyboardID),
			zap.String("event_type", eventType))

		return
	}
	if s.pruning.due(storyboardID) {
		if err := s.StoryboardService.PruneStoryboardEvents(ctx, storyboardID, s.config.HistoryDays); err != nil {
			s.logger.Error("prune storyboard events error", zap.Error(err), zap.String("storyboard_id", storyboardID))
		}
	}
}

// describeEvent takes from the value of an event what the history says about it: the story, a name and a short detail.
// Content, comments and other long text are never kept.
func describeEvent(eventType string, value string) (storyID string, name string, detail string) {
	if _, err := uuid.Parse(value); err == nil {
		return value, "", ""
	}

	var p struct {
		StoryID   string   `json:"storyId"`
		StoryIDs  []string `json:"storyIds"`
		ColumnIDs []string `json:"columnIds"`
		Name      string   `json:"name"`
		Color     string   `json:"color"`
		Status    string   `json:"status"`
		Points    string   `json:"points"`
		Link      string   `json:"link"`
		Closed    *bool    `json:"closed"`
		DueDate   string   `json:"dueDate"`
		Enabled   *bool    `json:"enabled"`
	}
	if err := json.Unmarshal([]byte(value), &p); err != nil {
		return "", "", ""
	}

	switch {
	case len(p.StoryIDs) > 1:
		detail = fmt.Sprintf("%d", len(p.StoryIDs))
	case len(p.StoryIDs) == 1:
		storyID = p.StoryIDs[0]
	case len(p.ColumnIDs) > 1:
		detail = fmt.Sprintf("%d", len(p.ColumnIDs))
	}
	if storyID == "" {
		storyID = p.StoryID
	}

	// what an edit changed a story to, when that is short
	switch eventType {
	case "update_story_color":
		detail = p.Color
	case "update_story_status":
		detail = p.Status
	case "update_story_points":
		detail = p.Points
	case "update_story_link":
		detail = p.Link
	case "update_story_due_date":
		detail = p.DueDate
	case "update_story_closed":
		if p.Closed != nil {
			detail = fmt.Sprintf("%t", *p.Closed)
		}
	case "set_journey_enabled":
		if p.Enabled != nil {
			detail = fmt.Sprintf("%t", *p.Enabled)
		}
	}

	// a name tells what a goal, column, release, label or persona is, not what a story is called
	if !strings.HasPrefix(eventType, "update_story") {
		name = p.Name
	}

	return storyID, name, detail
}

// ArchiveStories handles taking stories off the board until they are restored
func (s *Service) ArchiveStories(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	ids, err := storyIDsOf(eventValue)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.ArchiveStoryboardStories(ctx, storyboardID, userID, ids)
	if err != nil {
		return nil, nil, err, false
	}
	updated, _ := json.Marshal(goals)

	return nil, wshub.CreateSocketEvent("stories_archived", string(updated), ""), nil, false
}

// RestoreStories handles putting archived stories back on the board
func (s *Service) RestoreStories(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	ids, err := storyIDsOf(eventValue)
	if err != nil {
		return nil, nil, err, false
	}

	goals, err := s.StoryboardService.RestoreStoryboardStories(ctx, storyboardID, ids)
	if err != nil {
		return nil, nil, err, false
	}
	updated, _ := json.Marshal(goals)

	return nil, wshub.CreateSocketEvent("stories_restored", string(updated), ""), nil, false
}

func storyIDsOf(eventValue string) ([]string, error) {
	var input struct {
		StoryIDs []string `json:"storyIds"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, err
	}
	if len(input.StoryIDs) == 0 {
		return nil, errors.New("NO_STORIES_SELECTED")
	}

	return input.StoryIDs, nil
}

// ShareLinkChanged tells everyone on the storyboard whether anyone with its share link can read it
func (s *Service) ShareLinkChanged(storyboardID string, enabled bool) {
	value, _ := json.Marshal(map[string]bool{"enabled": enabled})
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("share_link_changed", string(value), ""), Room: storyboardID})
}

// BoardRestored gives everyone the storyboard as a restored snapshot has it
func (s *Service) BoardRestored(ctx context.Context, storyboardID string) error {
	board, err := s.StoryboardService.GetStoryboardByID(storyboardID, "")
	if err != nil {
		return err
	}
	value, err := json.Marshal(board)
	if err != nil {
		return err
	}
	if board.Workshop != nil {
		s.remember(storyboardID, board.Workshop)
		s.workshopChanged(storyboardID)
	}
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("storyboard_updated", string(value), ""), Room: storyboardID})

	return nil
}
