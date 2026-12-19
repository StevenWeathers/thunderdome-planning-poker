package team

import (
	"context"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/comment"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// commentPolicy is what a check-in comment may contain, which keeps the mentions the rich text editor writes. It is
// not the policy of the check-in's own fields.
var commentPolicy = sanitize.RichTextPolicy()

// comments is the thread of the comments on a team's check-ins. Those on the team who may write to it, which viewers
// may not, comment and react; the admins of the team moderate.
func (d *CheckinService) comments() *comment.Thread {
	return comment.New(d.DB, commentPolicy, d.Logger, comment.Surface{
		Comments:  "thunderdome.team_checkin_comment",
		Reactions: "thunderdome.team_checkin_comment_reaction",
		On:        "checkin_id",
		Targets:   "thunderdome.team_checkin",
		InScope:   "t.team_id = {scope}",
		MayWrite: `EXISTS (SELECT 1 FROM thunderdome.active_team_user wtu
			WHERE wtu.team_id = {scope} AND wtu.user_id = {user} AND wtu.role <> 'VIEWER')`,
		Moderates: db.TeamAdminCondition("{scope}", "{user}"),
		Mentioned: thunderdome.NotificationTypeCheckinMentioned,
		Replied:   thunderdome.NotificationTypeCheckinReply,
		Notice:    d.commentNotice,
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrCheckinCommentInvalid,
			comment.ErrParentInvalid:    thunderdome.ErrCheckinCommentParentInvalid,
			comment.ErrTargetNotFound:   errors.New(errCheckinNotFound),
			comment.ErrNotAllowed:       errors.New("REQUIRES_TEAM_USER"),
			comment.ErrNotFound:         errors.New(errCheckinCommentNotFound),
			comment.ErrNotModerator:     errors.New("REQUIRES_COMMENT_OWNER"),
			comment.ErrReactionNotFound: errors.New(errCheckinCommentNotFound),
		},
	})
}

// commentNotice tells of a comment on a team's check-in. The team, its owners and the check-in's day are kept so the
// link can open its comments.
func (d *CheckinService) commentNotice(ctx context.Context, teamID string, checkinID string) (notification.Notice, error) {
	var departmentID, organizationID, checkinDate string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(t.department_id::text, ''), COALESCE(t.organization_id::text, ''), COALESCE((
			SELECT to_char(c.checkin_date, 'YYYY-MM-DD') FROM thunderdome.team_checkin c
			WHERE c.id = $2 AND c.team_id = t.id), '')
		FROM thunderdome.team t WHERE t.id = $1`,
		teamID, checkinID,
	).Scan(&departmentID, &organizationID, &checkinDate); err != nil {
		return notification.Notice{}, fmt.Errorf("checkin comment notice query error: %w", err)
	}

	return notification.Notice{ReferenceID: teamID, TargetID: checkinID, Data: map[string]string{
		"teamId": teamID, "checkinId": checkinID, "departmentId": departmentID, "organizationId": organizationID,
		"checkinDate": checkinDate,
	}}, nil
}

// CheckinComment comments on a team checkin, as a reply when it names the comment it is to
func (d *CheckinService) CheckinComment(
	ctx context.Context, teamID string, checkinID string, userID string, comment string, parentID string,
) error {
	return d.comments().Add(ctx, teamID, checkinID, userID, comment, parentID)
}

// CheckinCommentEdit edits a team checkin comment for its writer or an admin
func (d *CheckinService) CheckinCommentEdit(ctx context.Context, teamID string, userID string, commentID string, comment string) error {
	return d.comments().Edit(ctx, teamID, userID, commentID, comment)
}

// CheckinCommentDelete deletes a team checkin comment, and its replies, for its writer or an admin
func (d *CheckinService) CheckinCommentDelete(ctx context.Context, teamID string, userID string, commentID string) error {
	return d.comments().Delete(ctx, teamID, userID, commentID)
}

// CheckinCommentReactionAdd adds the user's reaction to a check-in comment, ignoring one they already made
func (d *CheckinService) CheckinCommentReactionAdd(
	ctx context.Context, teamID string, commentID string, userID string, reaction string,
) error {
	return d.comments().React(ctx, teamID, userID, commentID, reaction)
}

// CheckinCommentReactionDelete removes the user's own reaction from a check-in comment
func (d *CheckinService) CheckinCommentReactionDelete(
	ctx context.Context, teamID string, userID string, reactionID string,
) error {
	return d.comments().Unreact(ctx, teamID, userID, reactionID)
}
