package checkin

import (
	"context"
	"encoding/json"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CheckinCreate creates a checkin
func (s *Service) CheckinCreate(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		CheckinDate string `json:"checkinDate"`
		TimeZone    string `json:"timeZone"`
		Yesterday   string `json:"yesterday"`
		Today       string `json:"today"`
		Blockers    string `json:"blockers"`
		Discuss     string `json:"discuss"`
		GoalsMet    bool   `json:"goalsMet"`
		// WorkItems are left out to name none
		WorkItems *thunderdome.CheckinWorkItemRefs `json:"workItems"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinCreate(context.Background(), teamID, userID, c.CheckinDate, c.Yesterday, c.Today, c.Blockers, c.Discuss, c.GoalsMet, c.WorkItems)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("checkin_added", "", "")

	return nil, msg, nil, false
}

// CheckinUpdate updates a checkin
func (s *Service) CheckinUpdate(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		CheckinID string `json:"checkinId"`
		Yesterday string `json:"yesterday"`
		Today     string `json:"today"`
		Blockers  string `json:"blockers"`
		Discuss   string `json:"discuss"`
		GoalsMet  bool   `json:"goalsMet"`
		// WorkItems are left out to keep the ones named
		WorkItems *thunderdome.CheckinWorkItemRefs `json:"workItems"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinUpdate(context.Background(), teamID, userID, c.CheckinID, c.Yesterday, c.Today, c.Blockers, c.Discuss, c.GoalsMet, c.WorkItems)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("checkin_updated", "", "")

	return nil, msg, nil, false
}

// CheckinDelete deletes a checkin
func (s *Service) CheckinDelete(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		CheckinID string `json:"checkinId"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinDelete(context.Background(), teamID, userID, c.CheckinID)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("checkin_deleted", "", "")

	return nil, msg, nil, false
}

// KudoCreate creates a team kudo.
func (s *Service) KudoCreate(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		TargetUserID string `json:"targetUserId"`
		KudosDate    string `json:"kudosDate"`
		Comment      string `json:"comment"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	kudo, err := s.CheckinService.KudoCreate(ctx, teamID, userID, c.TargetUserID, c.KudosDate, c.Comment)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("kudo_added", "", "")

	return kudo, msg, nil, false
}

// CommentCreate creates a checkin comment
func (s *Service) CommentCreate(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	// the author is always the acting user, never one named in the payload
	var c struct {
		CheckinID string `json:"checkinId"`
		Comment   string `json:"comment"`
		// ParentID is the comment this replies to, left out for one that starts a thread
		ParentID string `json:"parentId"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinComment(ctx, teamID, c.CheckinID, userID, c.Comment, c.ParentID)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("comment_added", "", "")

	return nil, msg, nil, false
}

// CommentUpdate updates a checkin comment
func (s *Service) CommentUpdate(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		CommentID string `json:"commentId"`
		Comment   string `json:"comment"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinCommentEdit(ctx, teamID, userID, c.CommentID, c.Comment)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("comment_updated", "", "")

	return nil, msg, nil, false
}

// CommentDelete deletes a checkin comment
func (s *Service) CommentDelete(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		CommentID string `json:"commentId"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinCommentDelete(ctx, teamID, userID, c.CommentID)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("comment_deleted", "", "")

	return nil, msg, nil, false
}

// CommentReactionAdd adds the acting user's reaction to a checkin comment
func (s *Service) CommentReactionAdd(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		CommentID string `json:"commentId"`
		Reaction  string `json:"reaction"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinCommentReactionAdd(ctx, teamID, c.CommentID, userID, c.Reaction)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("comment_updated", "", "")

	return nil, msg, nil, false
}

// CommentReactionDelete removes the acting user's own reaction from a checkin comment
func (s *Service) CommentReactionDelete(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		ReactionID string `json:"reactionId"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinCommentReactionDelete(ctx, teamID, userID, c.ReactionID)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("comment_updated", "", "")

	return nil, msg, nil, false
}

// KudoUpdate updates a team kudo.
func (s *Service) KudoUpdate(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		KudoID       string `json:"kudoId"`
		TargetUserID string `json:"targetUserId"`
		KudosDate    string `json:"kudosDate"`
		Comment      string `json:"comment"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	kudo, err := s.CheckinService.KudoUpdate(ctx, teamID, userID, c.KudoID, c.TargetUserID, c.KudosDate, c.Comment)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("kudo_updated", "", "")

	return kudo, msg, nil, false
}

// KudoDelete deletes a team kudo.
func (s *Service) KudoDelete(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		KudoID string `json:"kudoId"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.KudoDelete(ctx, teamID, userID, c.KudoID)
	if err != nil {
		return nil, nil, err, false
	}

	msg := wshub.CreateSocketEvent("kudo_deleted", "", "")

	return nil, msg, nil, false
}

// ParkingLotCreate parks an item for the team, reported by the acting user
func (s *Service) ParkingLotCreate(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c thunderdome.ParkingLotItemInput
	if err := json.Unmarshal([]byte(eventValue), &c); err != nil {
		return nil, nil, err, false
	}

	item, err := s.CheckinService.ParkingLotCreate(ctx, teamID, userID, c)
	if err != nil {
		return nil, nil, err, false
	}

	return item, wshub.CreateSocketEvent("parking_lot_added", "", ""), nil, false
}

// ParkingLotUpdate changes an item of the team's parking lot
func (s *Service) ParkingLotUpdate(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		ItemID string `json:"itemId"`
		thunderdome.ParkingLotItemInput
	}
	if err := json.Unmarshal([]byte(eventValue), &c); err != nil {
		return nil, nil, err, false
	}

	item, err := s.CheckinService.ParkingLotUpdate(ctx, teamID, userID, c.ItemID, c.ParkingLotItemInput)
	if err != nil {
		return nil, nil, err, false
	}

	return item, wshub.CreateSocketEvent("parking_lot_updated", "", ""), nil, false
}

// ParkingLotStatus resolves or drops an item of the team's parking lot, or opens it again
func (s *Service) ParkingLotStatus(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		ItemID     string `json:"itemId"`
		Status     string `json:"status"`
		Resolution string `json:"resolution"`
	}
	if err := json.Unmarshal([]byte(eventValue), &c); err != nil {
		return nil, nil, err, false
	}

	item, err := s.CheckinService.ParkingLotSetStatus(ctx, teamID, userID, c.ItemID, c.Status, c.Resolution)
	if err != nil {
		return nil, nil, err, false
	}

	return item, wshub.CreateSocketEvent("parking_lot_updated", "", ""), nil, false
}

// ParkingLotDelete deletes an item of the team's parking lot
func (s *Service) ParkingLotDelete(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		ItemID string `json:"itemId"`
	}
	if err := json.Unmarshal([]byte(eventValue), &c); err != nil {
		return nil, nil, err, false
	}

	if err := s.CheckinService.ParkingLotDelete(ctx, teamID, userID, c.ItemID); err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent("parking_lot_deleted", "", ""), nil, false
}

// HelpOffer offers the acting user's help with the blockers of a checkin
func (s *Service) HelpOffer(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		CheckinID string `json:"checkinId"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinHelpOffer(ctx, teamID, c.CheckinID, userID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent("help_updated", "", ""), nil, false
}

// HelpWithdraw takes the acting user's offer of help back
func (s *Service) HelpWithdraw(ctx context.Context, teamID string, userID string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		CheckinID string `json:"checkinId"`
	}
	err := json.Unmarshal([]byte(eventValue), &c)
	if err != nil {
		return nil, nil, err, false
	}

	err = s.CheckinService.CheckinHelpWithdraw(ctx, teamID, c.CheckinID, userID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent("help_updated", "", ""), nil, false
}
