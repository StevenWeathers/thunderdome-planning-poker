package storyboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// maxReactionLength is the longest a reaction may be, in characters, so that an emoji built of several still fits
const maxReactionLength = 32

var defaultCommentPolicy = sanitize.RichTextPolicy()

// mentionPattern finds the people mentioned in sanitized HTML, where text can't pass itself off as a tag
var mentionPattern = regexp.MustCompile(
	`<span[^>]*\sdata-mention="([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})"`)

// commentMentions gets the IDs of the people mentioned in a comment, each once
func commentMentions(content string) []string {
	ids := make([]string, 0)
	for _, match := range mentionPattern.FindAllStringSubmatch(content, -1) {
		id := strings.ToLower(match[1])
		if len(ids) < thunderdome.StoryboardCommentMaxMentions && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	return ids
}

// sanitizeComment cleans the HTML of a comment and checks that something is left to say
func (d *Service) sanitizeComment(comment string) (string, error) {
	policy := d.HTMLSanitizerPolicy
	if policy == nil {
		policy = defaultCommentPolicy
	}
	comment = strings.TrimSpace(policy.Sanitize(comment))
	if comment == "" || comment == "<p></p>" || len(comment) > thunderdome.StoryboardCommentMaxLength {
		return "", thunderdome.ErrStoryboardCommentInvalid
	}

	return comment, nil
}

// AddStoryComment adds a comment to a story, as a reply when it names the comment it is to. A reply goes under a
// comment that started a thread, never under another reply. People it mentions, and the writer of the comment it
// replies to, are notified.
func (d *Service) AddStoryComment(storyboardID string, userID string, storyID string, comment string, parentID string) ([]*thunderdome.StoryboardGoal, error) {
	ctx := context.Background()
	comment, err := d.sanitizeComment(comment)
	if err != nil {
		return nil, err
	}
	if parentID != "" && !isUUID(parentID) {
		return nil, thunderdome.ErrStoryboardCommentParentInvalid
	}

	var commentID string
	var parentUserID sql.NullString
	if parentID != "" {
		if err := d.DB.QueryRowContext(ctx,
			`SELECT c.user_id FROM thunderdome.storyboard_story_comment c
			WHERE c.id = $1 AND c.storyboard_id = $2 AND c.story_id = $3 AND c.parent_id IS NULL;`,
			parentID, storyboardID, storyID,
		).Scan(&parentUserID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, thunderdome.ErrStoryboardCommentParentInvalid
			}

			return nil, fmt.Errorf("storyboard story comment parent query error: %w", err)
		}
	}

	if err := d.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_story_comment (storyboard_id, story_id, user_id, comment, parent_id)
		SELECT s.storyboard_id, s.id, $3::uuid, $4::text, $5::uuid
		FROM thunderdome.storyboard_story s
		WHERE s.storyboard_id = $1 AND s.id = $2
		RETURNING id;`,
		storyboardID, storyID, userID, comment, nullIfEmpty(parentID),
	).Scan(&commentID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrStoryboardCommentInvalid
		}

		return nil, fmt.Errorf("storyboard story comment add query error: %w", err)
	}

	mentioned := commentMentions(comment)
	d.notifyComment(ctx, storyboardID, storyID, userID, thunderdome.NotificationTypeStoryboardMentioned, mentioned)
	if parentUserID.Valid {
		d.notifyComment(ctx, storyboardID, storyID, userID, thunderdome.NotificationTypeStoryboardReply,
			without([]string{strings.ToLower(parentUserID.String)}, mentioned))
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// EditStoryComment edits a story comment, notifying those it newly mentions
func (d *Service) EditStoryComment(storyboardID string, userID string, commentID string, comment string) ([]*thunderdome.StoryboardGoal, error) {
	ctx := context.Background()
	comment, err := d.sanitizeComment(comment)
	if err != nil {
		return nil, err
	}

	var storyID, before string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT story_id, COALESCE(comment, '') FROM thunderdome.storyboard_story_comment
		WHERE id = $1 AND storyboard_id = $2;`,
		commentID, storyboardID,
	).Scan(&storyID, &before); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("storyboard story comment query error: %w", err)
	}

	result, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story_comment c SET comment = $4, updated_date = NOW()
		FROM thunderdome.storyboard s
		WHERE c.id = $1 AND c.storyboard_id = $2 AND s.id = c.storyboard_id AND `+canModerateStoryComment+`;`,
		commentID,
		storyboardID,
		userID,
		comment,
	)
	if err := requireCommentChange(result, err); err != nil {
		return nil, err
	}

	d.notifyComment(ctx, storyboardID, storyID, userID, thunderdome.NotificationTypeStoryboardMentioned,
		without(commentMentions(comment), commentMentions(before)))

	return d.GetStoryboardGoals(storyboardID), nil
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

// notifyComment tells people about a comment on a story. Only registered users who can open the storyboard are told,
// and never the one who wrote it. A newer notice of a kind replaces the last one about the same storyboard. A failure
// is logged and not returned, as the comment is already saved.
func (d *Service) notifyComment(ctx context.Context, storyboardID string, storyID string, actorID string, kind string, userIDs []string) {
	if len(userIDs) == 0 {
		return
	}
	encoded, err := json.Marshal(map[string]string{"actorId": actorID, "storyId": storyID})
	if err != nil {
		d.Logger.Error("encode storyboard notification error", zap.Error(err))
		return
	}

	if _, err := d.DB.ExecContext(ctx,
		// what is emailed is decided here, by who verified an email and what they chose, and sent by the email sender
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, data, email_pending)
		SELECT u.id, $3::text, s.id, $4::jsonb,
			COALESCE(u.email, '') <> '' AND u.verified AND u.disabled IS NOT TRUE AND COALESCE((
				SELECT CASE $6::text WHEN 'mentioned' THEN p.mentioned ELSE p.replies END
				FROM thunderdome.user_item_email_preference p WHERE p.user_id = u.id), true)
		FROM thunderdome.storyboard s
		JOIN thunderdome.users u ON u.id = ANY($5::text[]::uuid[])
		WHERE s.id = $1 AND u.id IS DISTINCT FROM NULLIF($2, '')::uuid AND u.type <> 'GUEST'
			AND (u.type = 'ADMIN' OR COALESCE(s.join_code, '') = '' OR EXISTS (
				SELECT 1 FROM thunderdome.storyboard_user su WHERE su.storyboard_id = s.id AND su.user_id = u.id))
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL,
			email_pending = EXCLUDED.email_pending, email_attempts = 0, email_last_attempt_date = NULL,
			email_last_error = ''`,
		storyboardID, actorID, kind, string(encoded), userIDs, thunderdome.ItemEmailGroup(kind),
	); err != nil {
		d.Logger.Error("notify of storyboard comment error", zap.Error(err), zap.String("storyboard_id", storyboardID))
	}
}

// StoryCommentReactionAdd adds the user's reaction to a story comment, ignoring one they already made
func (d *Service) StoryCommentReactionAdd(storyboardID string, commentID string, userID string, reaction string) ([]*thunderdome.StoryboardGoal, error) {
	reaction = strings.TrimSpace(reaction)
	if reaction == "" || utf8.RuneCountInString(reaction) > maxReactionLength {
		return nil, thunderdome.ErrStoryboardCommentInvalid
	}

	result, err := d.DB.Exec(
		`INSERT INTO thunderdome.storyboard_story_comment_reaction (comment_id, user_id, reaction)
		SELECT c.id, $3::uuid, $4
		FROM thunderdome.storyboard_story_comment c
		WHERE c.id = $1 AND c.storyboard_id = $2
		ON CONFLICT (user_id, comment_id, reaction) DO NOTHING;`,
		commentID, storyboardID, userID, reaction,
	)
	if err != nil {
		return nil, fmt.Errorf("storyboard story comment reaction add query error: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("storyboard story comment reaction add rows affected error: %w", err)
	}
	if rows == 0 {
		// nothing was added, either because the user already reacted that way or the comment is not there
		var exists bool
		if err := d.DB.QueryRow(
			`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_story_comment WHERE id = $1 AND storyboard_id = $2);`,
			commentID, storyboardID,
		).Scan(&exists); err != nil {
			return nil, fmt.Errorf("storyboard story comment lookup query error: %w", err)
		}
		if !exists {
			return nil, thunderdome.ErrStoryboardCommentNotFound
		}
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// StoryCommentReactionDelete removes the user's own reaction from a story comment
func (d *Service) StoryCommentReactionDelete(storyboardID string, userID string, reactionID string) ([]*thunderdome.StoryboardGoal, error) {
	result, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard_story_comment_reaction r
		USING thunderdome.storyboard_story_comment c
		WHERE r.id = $1 AND c.id = r.comment_id AND c.storyboard_id = $2 AND r.user_id = $3;`,
		reactionID, storyboardID, userID,
	)
	if err := requireCommentChange(result, err); err != nil {
		return nil, err
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// GetStoryboardMentionable gets the people who can be mentioned in a storyboard's comments: those who joined it, and,
// when it has no join code, the members of its team and project, as they can all open it
func (d *Service) GetStoryboardMentionable(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardMentionable, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name FROM thunderdome.users u
		WHERE u.type <> 'GUEST' AND u.disabled IS NOT TRUE AND (
			EXISTS (SELECT 1 FROM thunderdome.storyboard_user su WHERE su.storyboard_id = $1 AND su.user_id = u.id)
			OR EXISTS (
				SELECT 1 FROM thunderdome.storyboard s
				WHERE s.id = $1 AND COALESCE(s.join_code, '') = '' AND (
					EXISTS (SELECT 1 FROM thunderdome.team_user tu WHERE tu.team_id = s.team_id AND tu.user_id = u.id)
					OR EXISTS (
						SELECT 1 FROM thunderdome.project_storyboard ps
						JOIN thunderdome.project_user pu ON pu.project_id = ps.project_id
						WHERE ps.storyboard_id = s.id AND pu.user_id = u.id))))
		ORDER BY u.name, u.id LIMIT 500;`,
		storyboardID,
	)
	if err != nil {
		return nil, fmt.Errorf("get storyboard mentionable query error: %w", err)
	}
	defer rows.Close()

	people := make([]*thunderdome.StoryboardMentionable, 0)
	for rows.Next() {
		person := &thunderdome.StoryboardMentionable{}
		if err := rows.Scan(&person.ID, &person.Name); err != nil {
			return nil, fmt.Errorf("scan storyboard mentionable error: %w", err)
		}
		people = append(people, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard mentionable rows error: %w", err)
	}

	return people, nil
}
