package retro

import (
	"context"
	"errors"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/comment"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// moderatesRetroComments is true when the user facilitates the retro or admins its team
var moderatesRetroComments = `(
	EXISTS (SELECT 1 FROM thunderdome.retro_facilitator rf WHERE rf.retro_id = {scope} AND rf.user_id = {user})
	OR ` + db.TeamAdminCondition("(SELECT mr.team_id FROM thunderdome.retro mr WHERE mr.id = {scope})", "{user}") + `)`

var (
	errCommentChangeNotAllowed  = errors.New("COMMENT_CHANGE_NOT_ALLOWED")
	errReactionChangeNotAllowed = errors.New("REACTION_CHANGE_NOT_ALLOWED")
)

// itemComments is the thread of the comments on feedback items. Whoever cannot read an item, as the retro keeps
// someone else's brainstorm feedback hidden, cannot comment on it or react to its comments.
func (d *Service) itemComments() *comment.Thread {
	return comment.New(d.DB, d.HTMLSanitizerPolicy, d.Logger, comment.Surface{
		Comments:  "thunderdome.retro_item_comment",
		Reactions: "thunderdome.retro_item_comment_reaction",
		On:        "item_id",
		Targets:   "thunderdome.retro_item",
		InScope:   "t.retro_id = {scope}",
		MayWrite: `(t.user_id = {user} OR NOT EXISTS (
			SELECT 1 FROM thunderdome.retro vr
			WHERE vr.id = t.retro_id AND vr.phase = 'brainstorm' AND vr.brainstorm_visibility = 'hidden'))`,
		Moderates: moderatesRetroComments,
		Mentioned: thunderdome.NotificationTypeRetroMentioned,
		Replied:   thunderdome.NotificationTypeRetroReply,
		Notice:    retroNotice("itemId"),
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrRetroCommentInvalid,
			comment.ErrParentInvalid:    thunderdome.ErrRetroCommentParentInvalid,
			comment.ErrTargetNotFound:   thunderdome.ErrRetroItemNotAllowed,
			comment.ErrNotAllowed:       thunderdome.ErrRetroItemNotAllowed,
			comment.ErrNotFound:         errors.New("RETRO_ITEM_COMMENT_NOT_FOUND"),
			comment.ErrNotModerator:     errCommentChangeNotAllowed,
			comment.ErrReactionNotFound: errReactionChangeNotAllowed,
		},
	})
}

// actionComments is the thread of the comments on action items
func (d *Service) actionComments() *comment.Thread {
	return comment.New(d.DB, d.HTMLSanitizerPolicy, d.Logger, comment.Surface{
		Comments:  "thunderdome.retro_action_comment",
		Reactions: "thunderdome.retro_action_comment_reaction",
		On:        "action_id",
		Targets:   "thunderdome.retro_action",
		InScope:   "t.retro_id = {scope}",
		Moderates: moderatesRetroComments,
		Mentioned: thunderdome.NotificationTypeRetroMentioned,
		Replied:   thunderdome.NotificationTypeRetroReply,
		Notice:    retroNotice("actionId"),
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrRetroCommentInvalid,
			comment.ErrParentInvalid:    thunderdome.ErrRetroCommentParentInvalid,
			comment.ErrTargetNotFound:   thunderdome.ErrRetroActionNotFound,
			comment.ErrNotFound:         errors.New("RETRO_ACTION_COMMENT_NOT_FOUND"),
			comment.ErrNotModerator:     errors.New("REQUIRES_COMMENT_OWNER"),
			comment.ErrReactionNotFound: errReactionChangeNotAllowed,
		},
	})
}

// retroNotice tells of a comment on a retro's item or action, field naming which, so each keeps its own notice and
// the link can open its comments
func retroNotice(field string) func(ctx context.Context, retroID string, targetID string) (notification.Notice, error) {
	return func(_ context.Context, retroID string, targetID string) (notification.Notice, error) {
		return notification.Notice{ReferenceID: retroID, TargetID: targetID, Data: map[string]string{field: targetID}}, nil
	}
}

// CanModerateComments reports whether the user may edit and delete anyone's comments in the retro, on its items and
// actions alike
func (d *Service) CanModerateComments(ctx context.Context, retroID string, userID string) (bool, error) {
	return d.itemComments().MayModerate(ctx, retroID, userID)
}

// ItemCommentAdd adds a comment to a retro item, parentID being the comment it replies to, empty for one that starts
// a thread
func (d *Service) ItemCommentAdd(retroID string, itemID string, userID string, comment string, parentID string) ([]*thunderdome.RetroItem, error) {
	if err := d.itemComments().Add(context.Background(), retroID, itemID, userID, comment, parentID); err != nil {
		return nil, err
	}

	return d.GetRetroItems(retroID), nil
}

// ItemCommentEdit edits a retro item comment for its writer, a facilitator or a team admin
func (d *Service) ItemCommentEdit(retroID string, userID string, commentID string, comment string) ([]*thunderdome.RetroItem, error) {
	if err := d.itemComments().Edit(context.Background(), retroID, userID, commentID, comment); err != nil {
		return nil, err
	}

	return d.GetRetroItems(retroID), nil
}

// ItemCommentDelete deletes a retro item comment for its writer, a facilitator or a team admin
func (d *Service) ItemCommentDelete(retroID string, userID string, commentID string) ([]*thunderdome.RetroItem, error) {
	if err := d.itemComments().Delete(context.Background(), retroID, userID, commentID); err != nil {
		return nil, err
	}

	return d.GetRetroItems(retroID), nil
}

// ItemCommentReactionAdd adds the user's reaction to a retro item comment, ignoring one they already made
func (d *Service) ItemCommentReactionAdd(retroID string, commentID string, userID string, reaction string) ([]*thunderdome.RetroItem, error) {
	if err := d.itemComments().React(context.Background(), retroID, userID, commentID, reaction); err != nil {
		return nil, err
	}

	return d.GetRetroItems(retroID), nil
}

// ItemCommentReactionDelete removes the user's own reaction from a retro item comment
func (d *Service) ItemCommentReactionDelete(retroID string, userID string, reactionID string) ([]*thunderdome.RetroItem, error) {
	if err := d.itemComments().Unreact(context.Background(), retroID, userID, reactionID); err != nil {
		return nil, err
	}

	return d.GetRetroItems(retroID), nil
}

// RetroActionCommentAdd adds a comment to a retro action, parentID being the comment it replies to, empty for one
// that starts a thread
func (d *Service) RetroActionCommentAdd(retroID string, actionID string, userID string, comment string, parentID string) ([]*thunderdome.RetroAction, error) {
	if err := d.actionComments().Add(context.Background(), retroID, actionID, userID, comment, parentID); err != nil {
		return nil, err
	}

	return d.GetRetroActions(retroID), nil
}

// RetroActionCommentEdit edits a retro action comment for its writer, a facilitator or a team admin
func (d *Service) RetroActionCommentEdit(retroID string, actionID string, commentID string, userID string, comment string) ([]*thunderdome.RetroAction, error) {
	if err := d.actionComments().Edit(context.Background(), retroID, userID, commentID, comment); err != nil {
		return nil, err
	}

	return d.GetRetroActions(retroID), nil
}

// RetroActionCommentDelete deletes a retro action comment for its writer, a facilitator or a team admin
func (d *Service) RetroActionCommentDelete(retroID string, actionID string, commentID string, userID string) ([]*thunderdome.RetroAction, error) {
	if err := d.actionComments().Delete(context.Background(), retroID, userID, commentID); err != nil {
		return nil, err
	}

	return d.GetRetroActions(retroID), nil
}

// RetroActionCommentReactionAdd adds the user's reaction to a retro action comment, ignoring one they already made
func (d *Service) RetroActionCommentReactionAdd(retroID string, actionID string, commentID string, userID string, reaction string) ([]*thunderdome.RetroAction, error) {
	if err := d.actionComments().React(context.Background(), retroID, userID, commentID, reaction); err != nil {
		return nil, err
	}

	return d.GetRetroActions(retroID), nil
}

// RetroActionCommentReactionDelete removes the user's own reaction from a retro action comment
func (d *Service) RetroActionCommentReactionDelete(retroID string, actionID string, commentID string, reactionID string, userID string) ([]*thunderdome.RetroAction, error) {
	if err := d.actionComments().Unreact(context.Background(), retroID, userID, reactionID); err != nil {
		return nil, err
	}

	return d.GetRetroActions(retroID), nil
}
