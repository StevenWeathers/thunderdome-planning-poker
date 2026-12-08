package team

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// maxReactionLength is the longest a reaction may be, in characters, so that an emoji built of several still fits
const maxReactionLength = 32

// commentPolicy is what a check-in comment may contain, which keeps the mentions the rich text editor writes. It is
// not the policy of the check-in's own fields.
var commentPolicy = sanitize.RichTextPolicy()

// isUUID reports whether the value could be an ID, which keeps what isn't from reaching the database as one
func isUUID(value string) bool {
	_, err := uuid.Parse(value)

	return err == nil
}

// nullIfEmpty gives NULL for an empty ID
func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}

	return value
}

// sanitizeCheckinComment cleans the HTML of a comment and checks that something is left to say
func sanitizeCheckinComment(comment string) (string, error) {
	comment = strings.TrimSpace(commentPolicy.Sanitize(comment))
	if comment == "" || comment == "<p></p>" || len(comment) > thunderdome.CheckinCommentMaxLength {
		return "", thunderdome.ErrCheckinCommentInvalid
	}

	return comment, nil
}

// without gets what is in ids and not in the others
func without(ids []string, others []string) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if !slices.Contains(others, id) {
			result = append(result, id)
		}
	}

	return result
}

// notifyComment tells people about a comment on a team's check-ins. Only registered users on the team are told, and
// never the one who wrote it. A newer notice of a kind replaces the last one about the same team. A failure is logged
// and not returned, as the comment is already saved. The check-in and its day are kept so the link can open its comments.
func (d *CheckinService) notifyComment(ctx context.Context, teamID string, actorID string, kind string, userIDs []string,
	checkinID string,
) {
	if len(userIDs) == 0 {
		return
	}

	if _, err := d.DB.ExecContext(ctx,
		// what is emailed is decided here, by who verified an email and what they chose, and sent by the email sender
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, target_id, data, email_pending)
		SELECT u.id, $3::text, t.id, $6::uuid,
			jsonb_build_object('actorId', $2::text, 'teamId', t.id::text,
				'departmentId', COALESCE(t.department_id::text, ''), 'organizationId', COALESCE(t.organization_id::text, ''),
					'checkinId', $6::text, 'checkinDate', COALESCE((
						SELECT to_char(c.checkin_date, 'YYYY-MM-DD') FROM thunderdome.team_checkin c
						WHERE c.id = $6::uuid AND c.team_id = t.id), '')),
			COALESCE(u.email, '') <> '' AND u.verified AND u.disabled IS NOT TRUE AND COALESCE((
				SELECT CASE $5::text WHEN 'mentioned' THEN p.mentioned ELSE p.replies END
				FROM thunderdome.user_item_email_preference p WHERE p.user_id = u.id), true)
		FROM thunderdome.team t
		JOIN thunderdome.users u ON u.id = ANY($4::text[]::uuid[])
		WHERE t.id = $1 AND u.id IS DISTINCT FROM NULLIF($2, '')::uuid AND u.type <> 'GUEST'
			AND EXISTS (SELECT 1 FROM thunderdome.team_user tu WHERE tu.team_id = t.id AND tu.user_id = u.id)
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL,
			email_pending = EXCLUDED.email_pending, email_attempts = 0, email_last_attempt_date = NULL,
			email_last_error = ''`,
		teamID, actorID, kind, userIDs, thunderdome.ItemEmailGroup(kind), checkinID,
	); err != nil {
		d.Logger.Ctx(ctx).Error("notify of checkin comment error", zap.Error(err), zap.String("team_id", teamID))
	}
}

// CheckinCommentReactionAdd adds the user's reaction to a check-in comment, ignoring one they already made
func (d *CheckinService) CheckinCommentReactionAdd(
	ctx context.Context, teamID string, commentID string, userID string, reaction string,
) error {
	reaction = strings.TrimSpace(reaction)
	if reaction == "" || utf8.RuneCountInString(reaction) > maxReactionLength {
		return thunderdome.ErrCheckinCommentInvalid
	}
	if err := d.requireTeamWriter(ctx, teamID, userID); err != nil {
		return err
	}

	result, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.team_checkin_comment_reaction (comment_id, user_id, reaction)
		SELECT cc.id, $3::uuid, $4
		FROM thunderdome.team_checkin_comment cc
		JOIN thunderdome.team_checkin c ON c.id = cc.checkin_id
		WHERE cc.id = $1 AND c.team_id = $2
		ON CONFLICT (user_id, comment_id, reaction) DO NOTHING;`,
		commentID, teamID, userID, reaction,
	)
	if err != nil {
		return fmt.Errorf("checkin comment reaction add query error: %v", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checkin comment reaction add rows affected error: %v", err)
	}
	if rows > 0 {
		return nil
	}

	// nothing was added, either because the user already reacted that way or the comment is not there
	var exists bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM thunderdome.team_checkin_comment cc
			JOIN thunderdome.team_checkin c ON c.id = cc.checkin_id
			WHERE cc.id = $1 AND c.team_id = $2);`,
		commentID, teamID,
	).Scan(&exists); err != nil {
		return fmt.Errorf("checkin comment lookup query error: %v", err)
	}
	if !exists {
		return errors.New(errCheckinCommentNotFound)
	}

	return nil
}

// CheckinCommentReactionDelete removes the user's own reaction from a check-in comment
func (d *CheckinService) CheckinCommentReactionDelete(
	ctx context.Context, teamID string, userID string, reactionID string,
) error {
	if !isUUID(reactionID) {
		return errors.New(errCheckinCommentNotFound)
	}
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.team_checkin_comment_reaction r
		USING thunderdome.team_checkin_comment cc, thunderdome.team_checkin c
		WHERE r.id = $1 AND cc.id = r.comment_id AND c.id = cc.checkin_id AND c.team_id = $2 AND r.user_id = $3;`,
		reactionID, teamID, userID,
	)
	if err != nil {
		return fmt.Errorf("checkin comment reaction delete query error: %v", err)
	}

	return requireRow(result, errCheckinCommentNotFound)
}

// requireTeamWriter checks that the user is on the team and may write to it, which viewers may not
func (d *CheckinService) requireTeamWriter(ctx context.Context, teamID string, userID string) error {
	var writer bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2 AND role <> 'VIEWER');`,
		teamID, userID,
	).Scan(&writer); err != nil {
		return fmt.Errorf("checkin team user query error: %v", err)
	}
	if !writer {
		return errors.New("REQUIRES_TEAM_USER")
	}

	return nil
}
