package sprintreview

import (
	"context"
	"encoding/json"
	"errors"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *Service) events(facilitators wshub.Facilitation) (events, facilitatorEvents map[string]wshub.Handler) {
	return map[string]wshub.Handler{
		"feedback_add":     s.feedbackAdd,
		"feedback_edit":    s.feedbackEdit,
		"feedback_delete":  s.feedbackDelete,
		"reaction_add":     s.reactionAdd,
		"reaction_remove":  s.reactionRemove,
		"self_facilitator": facilitators.PromoteSelf,
		"abandon_review":   s.abandon,
	}, map[string]wshub.Handler{
		"current_item":       s.currentItem,
		"item_add":           s.itemAdd,
		"item_remove":        s.itemRemove,
		"item_order":         s.itemOrder,
		"item_details":       s.itemDetails,
		"item_status":        s.itemStatus,
		"notes_update":       s.notesUpdate,
		"complete_review":    s.complete,
		"reopen_review":      s.reopen,
		"edit_review":        s.edit,
		"delete_review":      s.delete,
		"add_facilitator":    facilitators.Promote,
		"remove_facilitator": facilitators.Demote,
	}
}

// eventValue is what an event names, each using its own fields
type eventValue struct {
	ItemID     string   `json:"itemId"`
	ItemIDs    []string `json:"itemIds"`
	FeedbackID string   `json:"feedbackId"`
	ReactionID string   `json:"reactionId"`
	Reaction   string   `json:"reaction"`
	Content    string   `json:"content"`
	ParentID   string   `json:"parentId"`
	Status     string   `json:"status"`
	Notes      string   `json:"notes"`
}

func parse(value string) (eventValue, error) {
	var v eventValue
	err := json.Unmarshal([]byte(value), &v)

	return v, err
}

// updated runs a change and tells the room how the review stands afterwards
func (s *Service) updated(ctx context.Context, reviewID string, err error) (any, []byte, error, bool) {
	if err != nil {
		return nil, nil, err, false
	}
	// read without a user, so what only facilitators may see is left out
	review, err := s.data.Get(ctx, reviewID, "")
	if err != nil {
		return nil, nil, err, false
	}
	value, _ := json.Marshal(review)

	return nil, wshub.CreateSocketEvent("review_updated", string(value), ""), nil, false
}

func (s *Service) feedbackAdd(ctx context.Context, reviewID string, userID string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.AddFeedback(ctx, reviewID, v.ItemID, userID, v.Content, v.ParentID)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) feedbackEdit(ctx context.Context, reviewID string, userID string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.EditFeedback(ctx, reviewID, v.FeedbackID, userID, v.Content)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) feedbackDelete(ctx context.Context, reviewID string, userID string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.DeleteFeedback(ctx, reviewID, v.FeedbackID, userID)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) reactionAdd(ctx context.Context, reviewID string, userID string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.AddReaction(ctx, reviewID, v.FeedbackID, userID, v.Reaction)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) reactionRemove(ctx context.Context, reviewID string, userID string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.RemoveReaction(ctx, reviewID, v.ReactionID, userID)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) abandon(ctx context.Context, reviewID string, userID string, _ string) (any, []byte, error, bool) {
	if err := s.data.RetreatUser(ctx, reviewID, userID, true); err != nil {
		return nil, nil, err, false
	}

	return nil, nil, errors.New("ABANDONED_SPRINT_REVIEW"), true
}

func (s *Service) currentItem(ctx context.Context, reviewID string, _ string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.SetCurrentItem(ctx, reviewID, v.ItemID)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) itemAdd(ctx context.Context, reviewID string, userID string, value string,
) (any, []byte, error, bool) {
	var in thunderdome.SprintReviewAddItems
	err := json.Unmarshal([]byte(value), &in)
	if err == nil {
		err = s.data.AddItems(ctx, reviewID, userID, in)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) itemRemove(ctx context.Context, reviewID string, _ string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.RemoveItem(ctx, reviewID, v.ItemID)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) itemOrder(ctx context.Context, reviewID string, _ string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.OrderItems(ctx, reviewID, v.ItemIDs)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) itemDetails(ctx context.Context, reviewID string, _ string, value string,
) (any, []byte, error, bool) {
	var in struct {
		ItemID string `json:"itemId"`
		thunderdome.SprintReviewItemDetails
	}
	err := json.Unmarshal([]byte(value), &in)
	if err == nil {
		err = s.data.SetItemDetails(ctx, reviewID, in.ItemID, in.SprintReviewItemDetails)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) itemStatus(ctx context.Context, reviewID string, _ string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.SetItemStatus(ctx, reviewID, v.ItemID, v.Status)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) notesUpdate(ctx context.Context, reviewID string, userID string, value string,
) (any, []byte, error, bool) {
	v, err := parse(value)
	if err == nil {
		err = s.data.SetNotes(ctx, reviewID, userID, v.Notes)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) complete(ctx context.Context, reviewID string, _ string, _ string) (any, []byte, error, bool) {
	err := s.data.Complete(ctx, reviewID)
	result, msg, err, closed := s.updated(ctx, reviewID, err)
	if err == nil && s.email != nil {
		go s.sendSummary(reviewID)
	}

	return result, msg, err, closed
}

// sendSummary emails the registered people who were there what was shown and said
func (s *Service) sendSummary(reviewID string) {
	ctx := context.Background()
	users, err := s.data.CompletedEmailUsers(ctx, reviewID)
	if err != nil {
		s.logger.Error("get sprint review email recipients error", zap.Error(err))
		return
	}
	if len(users) == 0 {
		return
	}
	review, err := s.data.Get(ctx, reviewID, "")
	if err != nil {
		s.logger.Error("get sprint review for email error", zap.Error(err))
		return
	}
	for _, user := range users {
		if err := s.email.SendSprintReviewSummary(review, user.Name, user.Email); err != nil {
			s.logger.Error("send sprint review summary error", zap.Error(err))
		}
	}
}

func (s *Service) reopen(ctx context.Context, reviewID string, _ string, _ string) (any, []byte, error, bool) {
	return s.updated(ctx, reviewID, s.data.Reopen(ctx, reviewID))
}

func (s *Service) edit(ctx context.Context, reviewID string, _ string, value string) (any, []byte, error, bool) {
	var in struct {
		Name            string `json:"name"`
		JoinCode        string `json:"joinCode"`
		FacilitatorCode string `json:"facilitatorCode"`
	}
	err := json.Unmarshal([]byte(value), &in)
	if err == nil {
		in.Name, err = thunderdome.ParseSprintReviewName(in.Name)
	}
	if err == nil {
		err = s.data.Edit(ctx, reviewID, in.Name, in.JoinCode, in.FacilitatorCode)
	}

	return s.updated(ctx, reviewID, err)
}

func (s *Service) delete(ctx context.Context, reviewID string, _ string, _ string) (any, []byte, error, bool) {
	if err := s.data.Delete(ctx, reviewID); err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent("conceded", "", ""), nil, false
}
