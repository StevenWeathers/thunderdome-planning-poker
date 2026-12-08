package retro

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// CreateItem creates a retro item
func (s *Service) CreateItem(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		Type    string `json:"type"`
		Content string `json:"content"`
		Phase   string `json:"phase"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	if err := s.requirePhase(ctx, RetroID, UserID, "brainstorm"); err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.CreateRetroItem(RetroID, UserID, rs.Type, rs.Content)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemCommentAdd creates a retro item comment
func (s *Service) ItemCommentAdd(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ItemID   string `json:"item_id"`
		Comment  string `json:"comment"`
		ParentID string `json:"parent_id"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.ItemCommentAdd(RetroID, rs.ItemID, UserID, rs.Comment, rs.ParentID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemCommentEdit updates a retro item comment
func (s *Service) ItemCommentEdit(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		CommentID string `json:"comment_id"`
		Comment   string `json:"comment"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.ItemCommentEdit(RetroID, UserID, rs.CommentID, rs.Comment)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemCommentDelete deletes a retro item comment
func (s *Service) ItemCommentDelete(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		CommentID string `json:"comment_id"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.ItemCommentDelete(RetroID, UserID, rs.CommentID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemCommentReactionAdd creates a retro item comment reaction
func (s *Service) ItemCommentReactionAdd(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		CommentID string `json:"comment_id"`
		Reaction  string `json:"reaction"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	reaction := strings.TrimSpace(rs.Reaction)
	if reaction == "" || len(reaction) > 32 {
		return nil, nil, errors.New("INVALID_REACTION"), false
	}

	items, err := s.RetroService.ItemCommentReactionAdd(RetroID, rs.CommentID, UserID, reaction)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemCommentReactionDelete deletes the user's own retro item comment reaction
func (s *Service) ItemCommentReactionDelete(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ReactionID string `json:"reaction_id"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.ItemCommentReactionDelete(RetroID, UserID, rs.ReactionID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemReactionAdd creates a retro item reaction
func (s *Service) ItemReactionAdd(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ItemID   string `json:"item_id"`
		Reaction string `json:"reaction"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.ItemReactionAdd(RetroID, rs.ItemID, UserID, rs.Reaction)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemReactionDelete deletes a retro item reaction
func (s *Service) ItemReactionDelete(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ReactionID string `json:"reaction_id"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.ItemReactionDelete(RetroID, UserID, rs.ReactionID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemTagAdd adds a tag to a retro item
func (s *Service) ItemTagAdd(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ItemID string `json:"item_id"`
		Tag    string `json:"tag"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	tag, err := thunderdome.NormalizeRetroTag(rs.Tag)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.ItemTagAdd(RetroID, rs.ItemID, tag)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ItemTagRemove removes a tag from a retro item
func (s *Service) ItemTagRemove(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ItemID string `json:"item_id"`
		Tag    string `json:"tag"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.ItemTagRemove(RetroID, rs.ItemID, rs.Tag)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// UserMarkReady marks a user as ready to advance to next phase
func (s *Service) UserMarkReady(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	readyUsers, err := s.RetroService.MarkUserReady(RetroID, UserID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedReadyUsers, _ := json.Marshal(readyUsers)
	msg := wshub.CreateSocketEvent("user_marked_ready", string(updatedReadyUsers), UserID)

	return nil, msg, nil, false
}

// UserUnMarkReady unsets a user from ready to advance to next phase
func (s *Service) UserUnMarkReady(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	readyUsers, err := s.RetroService.UnmarkUserReady(RetroID, UserID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedReadyUsers, _ := json.Marshal(readyUsers)
	msg := wshub.CreateSocketEvent("user_marked_unready", string(updatedReadyUsers), UserID)

	return nil, msg, nil, false
}

// GroupItem changes a retro item's group_id
func (s *Service) GroupItem(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ItemID    string   `json:"itemId"`
		GroupID   string   `json:"groupId"`
		Assignees []string `json:"assignees"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	if err := s.requirePhase(ctx, RetroID, UserID, "group"); err != nil {
		return nil, nil, err, false
	}

	// someone else is mid drag with this card, their drop would be overwritten
	if err := s.claims.check(RetroID, claimItem, rs.ItemID, UserID); err != nil {
		return nil, nil, err, false
	}

	move, err := s.RetroService.GroupRetroItem(RetroID, rs.ItemID, rs.GroupID)
	if err != nil {
		return nil, nil, err, false
	}
	s.claims.release(RetroID, claimItem, rs.ItemID, UserID)

	// a group made or removed by the move goes along with the card
	if move.GroupsChanged {
		regrouped, _ := json.Marshal(struct {
			Item   thunderdome.RetroItem     `json:"item"`
			Groups []*thunderdome.RetroGroup `json:"groups"`
		}{move.Item, move.Groups})

		return nil, wshub.CreateSocketEvent("item_regrouped", string(regrouped), ""), nil, false
	}

	updatedItem, _ := json.Marshal(move.Item)
	msg := wshub.CreateSocketEvent("item_moved", string(updatedItem), "")

	return nil, msg, nil, false
}

// regroupedMessage tells everyone the cards and groups as they are after groups were merged or taken apart
func regroupedMessage(items []*thunderdome.RetroItem, groups []*thunderdome.RetroGroup) []byte {
	regrouped, _ := json.Marshal(struct {
		Items  []*thunderdome.RetroItem  `json:"items"`
		Groups []*thunderdome.RetroGroup `json:"groups"`
	}{items, groups})

	return wshub.CreateSocketEvent("groups_regrouped", string(regrouped), "")
}

// MergeGroups moves all the cards of a group into another
func (s *Service) MergeGroups(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		FromGroupID string `json:"fromGroupId"`
		IntoGroupID string `json:"intoGroupId"`
	}
	if err := json.Unmarshal([]byte(EventValue), &rs); err != nil {
		return nil, nil, err, false
	}

	if err := s.requirePhase(ctx, RetroID, UserID, "group"); err != nil {
		return nil, nil, err, false
	}
	for _, id := range []string{rs.FromGroupID, rs.IntoGroupID} {
		if err := s.claims.check(RetroID, claimGroup, id, UserID); err != nil {
			return nil, nil, err, false
		}
	}

	items, groups, err := s.RetroService.RetroMergeGroups(RetroID, rs.FromGroupID, rs.IntoGroupID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, regroupedMessage(items, groups), nil, false
}

// Ungroup gives each card of a group but the first a group of its own
func (s *Service) Ungroup(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		GroupID string `json:"groupId"`
	}
	if err := json.Unmarshal([]byte(EventValue), &rs); err != nil {
		return nil, nil, err, false
	}

	if err := s.requirePhase(ctx, RetroID, UserID, "group"); err != nil {
		return nil, nil, err, false
	}
	if err := s.claims.check(RetroID, claimGroup, rs.GroupID, UserID); err != nil {
		return nil, nil, err, false
	}

	items, groups, err := s.RetroService.RetroUngroup(RetroID, rs.GroupID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, regroupedMessage(items, groups), nil, false
}

// DeleteItem deletes a retro item
func (s *Service) DeleteItem(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ItemID string `json:"id"`
		Phase  string `json:"phase"`
		Type   string `json:"type"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	anyAuthor, err := s.itemEditAccess(ctx, RetroID, UserID)
	if err != nil {
		return nil, nil, err, false
	}

	var items []*thunderdome.RetroItem
	if anyAuthor {
		items, err = s.RetroService.DeleteRetroItemAsFacilitator(RetroID, rs.ItemID)
	} else {
		items, err = s.RetroService.DeleteRetroItem(RetroID, UserID, rs.Type, rs.ItemID)
	}
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// UpdateItem changes the content of a retro item
func (s *Service) UpdateItem(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ItemID  string `json:"id"`
		Content string `json:"content"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	content := strings.TrimSpace(rs.Content)
	if content == "" || rs.ItemID == "" {
		return nil, nil, thunderdome.ErrRetroItemInvalid, false
	}

	anyAuthor, err := s.itemEditAccess(ctx, RetroID, UserID)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.UpdateRetroItem(RetroID, rs.ItemID, UserID, anyAuthor, content)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("items_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// requirePhase refuses an action outside the phase it belongs to
func (s *Service) requirePhase(ctx context.Context, retroID string, userID string, phases ...string) error {
	guard, err := s.RetroService.GetRetroPhaseGuard(ctx, retroID, userID)
	if err != nil {
		return err
	}
	if !slices.Contains(phases, guard.Phase) {
		return thunderdome.ErrRetroPhaseLocked
	}

	return nil
}

// itemEditAccess decides who may edit or delete items. During brainstorm that is each author for their own,
// once it is over only facilitators can, for any item, so what people voted on is not rewritten by its author.
// anyAuthor reports whether the user may change items they did not write.
func (s *Service) itemEditAccess(ctx context.Context, retroID string, userID string) (bool, error) {
	guard, err := s.RetroService.GetRetroPhaseGuard(ctx, retroID, userID)
	if err != nil {
		return false, err
	}

	switch guard.Phase {
	case "brainstorm":
		return false, nil
	case "group", "vote", "discuss", "action":
		if guard.IsFacilitator {
			return true, nil
		}
	}

	return false, thunderdome.ErrRetroItemNotAllowed
}

// GroupNameChange changes a retro group's name
func (s *Service) GroupNameChange(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		GroupID   string   `json:"groupId"`
		Assignees []string `json:"assignees"`
		Name      string   `json:"name"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	if err := s.claims.check(RetroID, claimGroup, rs.GroupID, UserID); err != nil {
		return nil, nil, err, false
	}

	group, err := s.RetroService.GroupNameChange(RetroID, rs.GroupID, rs.Name)
	if err != nil {
		return nil, nil, err, false
	}
	s.claims.release(RetroID, claimGroup, rs.GroupID, UserID)

	updatedGroup, _ := json.Marshal(group)
	msg := wshub.CreateSocketEvent("group_name_updated", string(updatedGroup), "")

	return nil, msg, nil, false
}

// GroupUserVote handles a users vote for an item group
func (s *Service) GroupUserVote(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		GroupID   string   `json:"groupId"`
		Assignees []string `json:"assignees"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	votes, err := s.RetroService.GroupUserVote(RetroID, rs.GroupID, UserID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedVotes, _ := json.Marshal(votes)
	msg := wshub.CreateSocketEvent("votes_updated", string(updatedVotes), "")

	return nil, msg, nil, false
}

// GroupUserSubtractVote handles removing a users vote from an item group
func (s *Service) GroupUserSubtractVote(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		GroupID   string   `json:"groupId"`
		Assignees []string `json:"assignees"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	votes, err := s.RetroService.GroupUserSubtractVote(RetroID, rs.GroupID, UserID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedVotes, _ := json.Marshal(votes)
	msg := wshub.CreateSocketEvent("votes_updated", string(updatedVotes), "")

	return nil, msg, nil, false
}

// CreateAction creates a retro action
func (s *Service) CreateAction(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		Content   string   `json:"content"`
		DueDate   string   `json:"dueDate"`
		GroupID   string   `json:"groupId"`
		Assignees []string `json:"assignees"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.CreateRetroAction(RetroID, UserID, strings.TrimSpace(rs.Content), rs.DueDate, rs.GroupID, rs.Assignees)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("action_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// UpdateAction updates a retro action
func (s *Service) UpdateAction(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ActionID  string  `json:"id"`
		Completed bool    `json:"completed"`
		Content   string  `json:"content"`
		DueDate   *string `json:"dueDate"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.UpdateRetroAction(RetroID, rs.ActionID, rs.Content, rs.Completed, rs.DueDate)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("action_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ActionAddAssignee adds a retro action assignee
func (s *Service) ActionAddAssignee(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ActionID string `json:"id"`
		UserID   string `json:"user_id"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.RetroActionAssigneeAdd(RetroID, rs.ActionID, rs.UserID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("action_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// ActionRemoveAssignee removes a retro action assignee
func (s *Service) ActionRemoveAssignee(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ActionID string `json:"id"`
		UserID   string `json:"user_id"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.RetroActionAssigneeDelete(RetroID, rs.ActionID, rs.UserID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("action_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// DeleteAction deletes a retro action
func (s *Service) DeleteAction(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		ActionID string `json:"id"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	items, err := s.RetroService.DeleteRetroAction(RetroID, UserID, rs.ActionID)
	if err != nil {
		return nil, nil, err, false
	}

	updatedItems, _ := json.Marshal(items)
	msg := wshub.CreateSocketEvent("action_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// AdvancePhase updates a retro phase
func (s *Service) AdvancePhase(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		Phase string `json:"phase"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	return s.advancePhase(RetroID, rs.Phase, s.RetroService.RetroAdvancePhase)
}

// advancePhase moves the retro to the phase and builds the event telling everyone, shared by the manual, timeout and
// all-ready advances so each of them sends the completion email
func (s *Service) advancePhase(
	RetroID string, phase string, advance func(retroID string, phase string) (*thunderdome.Retro, error),
) (any, []byte, error, bool) {
	retro, err := advance(RetroID, phase)
	if err != nil {
		return nil, nil, err, false
	}

	// the redactor reads the phase this event is about
	s.views.set(RetroID, retro.View())

	updatedItems, _ := json.Marshal(retro)
	msg := wshub.CreateSocketEvent("phase_updated", string(updatedItems), "")

	// if retro is completed send retro email to attendees
	if phase == "completed" {
		go s.SendCompletedEmails(retro)
	}

	return nil, msg, nil, false
}

// PhaseTimeout advances a retro phase after time countdown
func (s *Service) PhaseTimeout(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		Phase string `json:"phase"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	return s.advancePhase(RetroID, rs.Phase, s.RetroService.RetroAutoAdvancePhase)
}

// PhaseTimeExtend gives the current retro phase more time
func (s *Service) PhaseTimeExtend(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		Minutes int `json:"minutes"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}
	if rs.Minutes < 1 || rs.Minutes > thunderdome.RetroMaxPhaseExtensionMin {
		return nil, nil, thunderdome.ErrRetroInvalidPhaseExtension, false
	}

	phaseTimeStart, err := s.RetroService.RetroExtendPhaseTime(ctx, RetroID, rs.Minutes)
	if err != nil {
		return nil, nil, err, false
	}

	updatedTimeStart, _ := json.Marshal(phaseTimeStart)
	msg := wshub.CreateSocketEvent("phase_time_updated", string(updatedTimeStart), "")

	return nil, msg, nil, false
}

// PhaseAllReady advances a retro phase after all users are ready
func (s *Service) PhaseAllReady(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		Phase string `json:"phase"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	return s.advancePhase(RetroID, rs.Phase, s.RetroService.RetroAutoAdvancePhase)
}

// FacilitatorAdd adds a user as facilitator of the retro
func (s *Service) FacilitatorAdd(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		UserID string `json:"userId"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	facilitators, err := s.RetroService.RetroFacilitatorAdd(RetroID, rs.UserID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedFacilitators, _ := json.Marshal(facilitators)

	msg := wshub.CreateSocketEvent("facilitators_updated", string(updatedFacilitators), "")

	return nil, msg, nil, false
}

// FacilitatorRemove removes a retro facilitator
func (s *Service) FacilitatorRemove(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		UserID string `json:"userId"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	facilitators, err := s.RetroService.RetroFacilitatorRemove(RetroID, rs.UserID)
	if err != nil {
		return nil, nil, err, false
	}
	updatedFacilitators, _ := json.Marshal(facilitators)

	msg := wshub.CreateSocketEvent("facilitators_updated", string(updatedFacilitators), "")

	return nil, msg, nil, false
}

// FacilitatorSelf handles self-promoting a user to a facilitator
func (s *Service) FacilitatorSelf(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	facilitatorCode, err := s.RetroService.GetRetroFacilitatorCode(RetroID)
	if err != nil {
		return nil, nil, err, false
	}

	if EventValue == facilitatorCode {
		facilitators, err := s.RetroService.RetroFacilitatorAdd(RetroID, UserID)
		if err != nil {
			return nil, nil, err, false
		}
		updatedFacilitators, _ := json.Marshal(facilitators)

		msg := wshub.CreateSocketEvent("facilitators_updated", string(updatedFacilitators), "")

		return nil, msg, nil, false
	} else {
		return nil, nil, errors.New("INCORRECT_FACILITATOR_CODE"), false
	}
}

// EditRetro handles editing the retro settings
func (s *Service) EditRetro(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rb struct {
		Name                  string `json:"retroName"`
		JoinCode              string `json:"joinCode"`
		FacilitatorCode       string `json:"facilitatorCode"`
		MaxVotes              int    `json:"maxVotes"`
		BrainstormVisibility  string `json:"brainstormVisibility"`
		PhaseAutoAdvance      bool   `json:"phase_auto_advance"`
		HideVotesDuringVoting bool   `json:"hideVotesDuringVoting"`
		AllowCumulativeVoting *bool  `json:"allowCumulativeVoting"`
		AnonymousItems        *bool  `json:"anonymousItems"`
		DiscussionPhase       *bool  `json:"discussionPhase"`
		// Items are not taken from the editor, they go to everyone as the retro has them after the edit
		Items []*thunderdome.RetroItem `json:"items,omitempty"`
		// PhaseTimeLimitMin is the brainstorm limit of clients that don't send PhaseTimeLimits
		PhaseTimeLimitMin int                           `json:"phaseTimeLimitMin"`
		PhaseTimeLimits   *thunderdome.RetroPhaseLimits `json:"phaseTimeLimits"`
	}
	err := json.Unmarshal([]byte(EventValue), &rb)
	if err != nil {
		return nil, nil, err, false
	}

	limits := thunderdome.LimitsOrLegacy(rb.PhaseTimeLimits, rb.PhaseTimeLimitMin)
	if !limits.Valid() {
		return nil, nil, thunderdome.ErrRetroInvalidPhaseTimeLimit, false
	}

	err = s.RetroService.EditRetro(
		RetroID,
		rb.Name,
		rb.JoinCode,
		rb.FacilitatorCode,
		rb.MaxVotes,
		thunderdome.NormalizeBrainstormVisibility(rb.BrainstormVisibility),
		rb.PhaseAutoAdvance,
		rb.HideVotesDuringVoting,
		thunderdome.RetroFlowSettings{
			PhaseLimits:           limits,
			AllowCumulativeVoting: rb.AllowCumulativeVoting,
			AnonymousItems:        rb.AnonymousItems,
			DiscussionPhase:       rb.DiscussionPhase,
		},
	)
	if err != nil {
		return nil, nil, err, false
	}

	// the visibility or anonymity may have changed, so everyone gets the items again as they are now shown
	rb.Items = nil
	if edited, getErr := s.RetroService.RetroGetByID(RetroID, UserID); getErr != nil {
		s.views.forget(RetroID)
		s.logger.Ctx(ctx).Error("error reading retro after edit", zap.Error(getErr), zap.String("retro_id", RetroID))
	} else {
		s.views.set(RetroID, edited.View())
		rb.AnonymousItems = &edited.AnonymousItems
		rb.DiscussionPhase = &edited.DiscussionPhase
		rb.Items = edited.Items
	}

	// this is broadcast to every participant, only facilitators may know the code
	rb.FacilitatorCode = ""

	// everyone gets the limits that were saved, whichever form the editor sent
	rb.PhaseTimeLimits = &limits
	rb.PhaseTimeLimitMin = limits.Brainstorm

	updatedRetro, _ := json.Marshal(rb)
	msg := wshub.CreateSocketEvent("retro_edited", string(updatedRetro), "")

	return nil, msg, nil, false
}

// Delete handles deleting the retro
func (s *Service) Delete(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	err := s.RetroService.RetroDelete(RetroID)
	if err != nil {
		return nil, nil, err, false
	}
	msg := wshub.CreateSocketEvent("conceded", "", "")

	return nil, msg, nil, false
}

// Abandon handles setting abandoned true so retro doesn't show up in users retro list, then leaves retro
func (s *Service) Abandon(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	_, err := s.RetroService.RetroAbandon(RetroID, UserID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, nil, errors.New("ABANDONED_RETRO"), true
}

// SendCompletedEmails sends an email to attendees with the retro items and actions
func (s *Service) SendCompletedEmails(retro *thunderdome.Retro) {
	ctx := context.Background()
	// guests have no email, and who turned retro emails off are left out
	users, err := s.RetroService.RetroGetCompletedEmailUsers(ctx, retro.ID)
	if err != nil {
		s.logger.Error("Error getting retro email recipients", zap.Error(err))
		return
	}
	if len(users) == 0 {
		return
	}

	template, err := s.TemplateService.GetTemplateByID(ctx, retro.TemplateID)
	if err != nil {
		s.logger.Error("Error getting template", zap.Error(err))
		return
	}

	for _, user := range users {
		if err := s.EmailService.SendRetroOverview(retro, template, user.Name, user.Email); err != nil {
			s.logger.Error("Error sending retro overview email", zap.Error(err))
		}
	}
}

// claimEvent reads the target id of a drag or edit event and checks it looks like an id
func claimEvent(eventValue string, field string) (string, error) {
	var rs map[string]string
	if err := json.Unmarshal([]byte(eventValue), &rs); err != nil {
		return "", err
	}
	id := rs[field]
	if err := uuid.Validate(id); err != nil {
		return "", errors.New("INVALID_ID")
	}

	return id, nil
}

// claimStarted claims the target for the user, and tells everyone it is claimed. Clients send it again every few
// seconds while they hold the claim, which keeps it alive for the others watching.
func (s *Service) claimStarted(
	RetroID string, UserID string, EventValue string, kind string, field string, event string,
) (any, []byte, error, bool) {
	id, err := claimEvent(EventValue, field)
	if err != nil {
		return nil, nil, err, false
	}
	if err := s.claims.acquire(RetroID, kind, id, UserID); err != nil {
		return nil, nil, err, false
	}

	value, _ := json.Marshal(map[string]string{field: id})
	msg := wshub.CreateSocketEvent(event, string(value), UserID)

	return nil, msg, nil, false
}

// claimEnded lets go of the user's claim, and tells everyone when there was one
func (s *Service) claimEnded(
	RetroID string, UserID string, EventValue string, kind string, field string, event string,
) (any, []byte, error, bool) {
	id, err := claimEvent(EventValue, field)
	if err != nil {
		return nil, nil, err, false
	}
	if !s.claims.release(RetroID, kind, id, UserID) {
		// nothing was held, there is nothing to tell
		return nil, nil, nil, false
	}

	value, _ := json.Marshal(map[string]string{field: id})
	msg := wshub.CreateSocketEvent(event, string(value), UserID)

	return nil, msg, nil, false
}

// ItemDragStart claims a retro item while the user drags it to another group
func (s *Service) ItemDragStart(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	return s.claimStarted(RetroID, UserID, EventValue, claimItem, "itemId", "item_drag_started")
}

// ItemDragEnd lets go of the claim on a retro item
func (s *Service) ItemDragEnd(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	return s.claimEnded(RetroID, UserID, EventValue, claimItem, "itemId", "item_drag_ended")
}

// GroupEditStart claims a retro group while the user renames it
func (s *Service) GroupEditStart(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	return s.claimStarted(RetroID, UserID, EventValue, claimGroup, "groupId", "group_edit_started")
}

// GroupEditEnd lets go of the claim on a retro group
func (s *Service) GroupEditEnd(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	return s.claimEnded(RetroID, UserID, EventValue, claimGroup, "groupId", "group_edit_ended")
}

// FocusGroup has everyone look at a group while the retro is discussing, and starts the group's time over
func (s *Service) FocusGroup(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		GroupID   string   `json:"groupId"`
		Assignees []string `json:"assignees"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	phaseTimeStart, err := s.RetroService.RetroFocusGroup(ctx, RetroID, rs.GroupID)
	if err != nil {
		return nil, nil, err, false
	}

	focus, _ := json.Marshal(struct {
		GroupID        string    `json:"groupId"`
		PhaseTimeStart time.Time `json:"phaseTimeStart"`
	}{rs.GroupID, phaseTimeStart})
	msg := wshub.CreateSocketEvent("focus_updated", string(focus), "")

	return nil, msg, nil, false
}

// GroupDiscussed marks a group as talked through, or not, while the retro is discussing
func (s *Service) GroupDiscussed(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		GroupID   string `json:"groupId"`
		Discussed bool   `json:"discussed"`
	}
	err := json.Unmarshal([]byte(EventValue), &rs)
	if err != nil {
		return nil, nil, err, false
	}

	if err := s.RetroService.RetroGroupDiscussed(ctx, RetroID, rs.GroupID, rs.Discussed); err != nil {
		return nil, nil, err, false
	}

	discussed, _ := json.Marshal(rs)
	msg := wshub.CreateSocketEvent("group_discussed", string(discussed), "")

	return nil, msg, nil, false
}

// ActionsRefresh sends everyone the retro's actions as they are now, after a change made outside the socket such
// as an action comment
func (s *Service) ActionsRefresh(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	updatedItems, _ := json.Marshal(s.RetroService.GetRetroActions(RetroID))
	msg := wshub.CreateSocketEvent("action_updated", string(updatedItems), "")

	return nil, msg, nil, false
}

// SubmitRoti keeps the score the user gave a completed retro, and tells everyone how the scores add up. Each person
// is told only their own score, with their copy of the retro, so nobody is sent who scored what.
func (s *Service) SubmitRoti(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		Score int `json:"score"`
	}
	if err := json.Unmarshal([]byte(EventValue), &rs); err != nil {
		return nil, nil, err, false
	}

	if err := s.requirePhase(ctx, RetroID, UserID, "completed"); err != nil {
		return nil, nil, err, false
	}
	if err := s.RetroService.RetroSubmitRoti(ctx, RetroID, UserID, rs.Score); err != nil {
		return nil, nil, err, false
	}

	roti, err := s.RetroService.GetRetroRoti(ctx, RetroID, "")
	if err != nil {
		return nil, nil, err, false
	}
	counts, _ := json.Marshal(struct {
		Counts []int `json:"counts"`
	}{roti.Counts})

	return nil, wshub.CreateSocketEvent("roti_updated", string(counts), ""), nil, false
}

// ShowIcebreaker shows everyone an icebreaker question while the retro is being introduced, or takes it away with an
// index of -1. The questions are in the interface, so only which one is sent, and nothing is kept.
func (s *Service) ShowIcebreaker(ctx context.Context, RetroID string, UserID string, EventValue string) (any, []byte, error, bool) {
	var rs struct {
		Index int `json:"index"`
	}
	if err := json.Unmarshal([]byte(EventValue), &rs); err != nil {
		return nil, nil, err, false
	}
	if rs.Index < -1 || rs.Index >= thunderdome.RetroIcebreakerCount {
		return nil, nil, thunderdome.ErrRetroIcebreakerInvalid, false
	}

	if err := s.requirePhase(ctx, RetroID, UserID, "intro"); err != nil {
		return nil, nil, err, false
	}

	shown, _ := json.Marshal(rs)

	return nil, wshub.CreateSocketEvent("icebreaker_shown", string(shown), ""), nil, false
}
