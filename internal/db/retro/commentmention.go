package retro

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// nullIfEmpty makes an empty string a null, for an optional uuid column
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}

	return s
}

// commentParentAuthor gets who wrote the comment a reply is to, the query taking the parent comment, the item or
// action it is on and the retro. A reply to nothing, or to a reply, is refused. No parent has no author.
func (d *Service) commentParentAuthor(query string, parentID string, scopeID string, retroID string) (string, error) {
	if parentID == "" {
		return "", nil
	}
	if _, err := uuid.Parse(parentID); err != nil {
		return "", thunderdome.ErrRetroCommentParentInvalid
	}

	var author string
	if err := d.DB.QueryRow(query, parentID, scopeID, retroID).Scan(&author); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", thunderdome.ErrRetroCommentParentInvalid
		}

		return "", fmt.Errorf("retro comment parent query error: %w", err)
	}

	return author, nil
}

// mentionedIn gets the IDs of the people mentioned in a sanitized comment
func mentionedIn(comment string) []string {
	return sanitize.MentionedUserIDs(comment, thunderdome.RetroCommentMaxMentions)
}

// newlyMentioned gets the people a comment mentions that the comment before it didn't
func newlyMentioned(comment string, before string) []string {
	already := mentionedIn(before)
	mentioned := make([]string, 0)
	for _, id := range mentionedIn(comment) {
		if !slices.Contains(already, id) {
			mentioned = append(mentioned, id)
		}
	}

	return mentioned
}

// notifyMentioned tells people they were mentioned in a comment of the retro. Only registered users who are in the
// retro or on its team are told, and never the one who wrote it. A newer notice replaces the last one about the same
// retro. field is "itemId" or "actionId" and target the one commented on, so the link can open its comments. A failure
// is logged and not returned, as the comment is already saved.
func (d *Service) notifyComment(ctx context.Context, retroID string, actorID string, kind string, userIDs []string,
	field string, target string,
) {
	if len(userIDs) == 0 {
		return
	}
	encoded, err := json.Marshal(map[string]string{"actorId": actorID, field: target})
	if err != nil {
		d.Logger.Error("encode retro notification error", zap.Error(err))
		return
	}

	if _, err := d.DB.ExecContext(ctx,
		// what is emailed is decided here, by who verified an email and what they chose, and sent by the email sender
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, target_id, data, email_pending)
		SELECT u.id, $3::text, r.id, $7::uuid, $4::jsonb,
			COALESCE(u.email, '') <> '' AND u.verified AND u.disabled IS NOT TRUE AND COALESCE((
				SELECT CASE $6::text WHEN 'mentioned' THEN p.mentioned ELSE p.replies END
				FROM thunderdome.user_item_email_preference p WHERE p.user_id = u.id), true)
		FROM thunderdome.retro r
		JOIN thunderdome.users u ON u.id = ANY($5::text[]::uuid[])
		WHERE r.id = $1 AND u.id IS DISTINCT FROM NULLIF($2, '')::uuid AND u.type <> 'GUEST'
			AND (u.type = 'ADMIN' OR r.owner_id = u.id
				OR EXISTS (SELECT 1 FROM thunderdome.retro_user ru WHERE ru.retro_id = r.id AND ru.user_id = u.id)
				OR EXISTS (SELECT 1 FROM thunderdome.team_user tu WHERE tu.team_id = r.team_id AND tu.user_id = u.id))
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL,
			email_pending = EXCLUDED.email_pending, email_attempts = 0, email_last_attempt_date = NULL,
			email_last_error = ''`,
		retroID, actorID, kind, string(encoded), userIDs, thunderdome.ItemEmailGroup(kind), target,
	); err != nil {
		d.Logger.Error("notify of retro comment error", zap.Error(err), zap.String("retro_id", retroID))
	}
}

// notifyOfComment tells those a comment newly mentions, and the author of the comment it replies to, when it isn't
// one of them. before is the comment as it was when this is an edit.
func (d *Service) notifyOfComment(ctx context.Context, retroID string, actorID string, comment string, before string,
	replyToUserID string, field string, target string,
) {
	mentioned := newlyMentioned(comment, before)
	d.notifyComment(ctx, retroID, actorID, thunderdome.NotificationTypeRetroMentioned, mentioned, field, target)
	if replyToUserID != "" && !slices.Contains(mentioned, replyToUserID) {
		d.notifyComment(ctx, retroID, actorID, thunderdome.NotificationTypeRetroReply, []string{replyToUserID},
			field, target)
	}
}

// GetRetroMentionable gets the people who can be mentioned in the comments of a retro: everyone who has joined it,
// whether they are there now or not, and the members of its team when it has one
func (d *Service) GetRetroMentionable(ctx context.Context, retroID string) ([]*thunderdome.RetroMentionable, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name FROM thunderdome.users u
		WHERE u.type <> 'GUEST' AND u.disabled IS NOT TRUE AND (
			EXISTS (SELECT 1 FROM thunderdome.retro_user ru WHERE ru.retro_id = $1 AND ru.user_id = u.id)
			OR EXISTS (SELECT 1 FROM thunderdome.retro r WHERE r.id = $1 AND r.owner_id = u.id)
			OR EXISTS (
				SELECT 1 FROM thunderdome.retro r
				JOIN thunderdome.team_user tu ON tu.team_id = r.team_id
				WHERE r.id = $1 AND tu.user_id = u.id))
		ORDER BY u.name, u.id LIMIT 500;`,
		retroID,
	)
	if err != nil {
		return nil, fmt.Errorf("get retro mentionable query error: %w", err)
	}
	defer rows.Close()

	people := make([]*thunderdome.RetroMentionable, 0)
	for rows.Next() {
		person := &thunderdome.RetroMentionable{}
		if err := rows.Scan(&person.ID, &person.Name); err != nil {
			return nil, fmt.Errorf("scan retro mentionable error: %w", err)
		}
		people = append(people, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get retro mentionable rows error: %w", err)
	}

	return people, nil
}
