package poker

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// WorkItemDataSvc is what a game needs of the work items its stories come from
type WorkItemDataSvc interface {
	// AddItemsToGame adds stories for the items the user can open
	AddItemsToGame(ctx context.Context, pokerID string, userID string, itemIDs []string, subscribedOnly bool,
		itemLink func(projectID string, itemID string) string) error
	// ApplyEstimate writes a story's points back to the item it came from, where the user can open it
	ApplyEstimate(ctx context.Context, storyID string, userID string, points string) error
}

// workItems is how a game reaches work items, empty where projects are off
type workItems struct {
	data           WorkItemDataSvc
	subscribedOnly bool
	itemLink       func(projectID string, itemID string) string
}

// EnableWorkItems lets games take stories from work items and write estimates back to them
func (s *Service) EnableWorkItems(data WorkItemDataSvc, subscribedOnly bool,
	itemLink func(projectID string, itemID string) string,
) {
	s.items = workItems{data: data, subscribedOnly: subscribedOnly, itemLink: itemLink}
}

// StoryAddFromWorkItems adds stories made from work items the facilitator can open
func (s *Service) StoryAddFromWorkItems(ctx context.Context, pokerID string, userID string, eventValue string,
) (any, []byte, error, bool) {
	var p struct {
		ItemIDs []string `json:"itemIds"`
	}
	if err := json.Unmarshal([]byte(eventValue), &p); err != nil {
		return nil, nil, err, false
	}
	if s.items.data == nil || len(p.ItemIDs) == 0 || len(p.ItemIDs) > thunderdome.GameMaxItems ||
		slices.ContainsFunc(p.ItemIDs, func(id string) bool { return uuid.Validate(id) != nil }) {
		return nil, nil, errors.New(thunderdome.ErrGameItemInvalid.Error()), false
	}

	if err := s.items.data.AddItemsToGame(ctx, pokerID, userID, p.ItemIDs, s.items.subscribedOnly,
		s.items.itemLink); err != nil {
		return nil, nil, err, false
	}
	// everyone receives these, so no one's hidden votes are included
	stories, err := json.Marshal(s.PokerService.GetStories(pokerID, ""))
	if err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent("plan_added", string(stories), ""), nil, false
}

// applyEstimate writes a finalized story's points back to its work item. The story keeps its points either way, so a
// failure is only logged.
func (s *Service) applyEstimate(ctx context.Context, storyID string, userID string, points string) {
	if s.items.data == nil {
		return
	}
	if err := s.items.data.ApplyEstimate(ctx, storyID, userID, points); err != nil {
		s.logger.Ctx(ctx).Error("apply estimate error", zap.Error(err), zap.String("story_id", storyID),
			zap.String("session_user_id", userID))
	}
}
