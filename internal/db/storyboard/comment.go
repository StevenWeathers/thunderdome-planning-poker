package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// maxReactionLength is the longest a reaction may be, in characters, so that an emoji built of several still fits
const maxReactionLength = 32

var defaultCommentPolicy = sanitize.RichTextPolicy()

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

	mentioned := notification.Mentioned(comment, thunderdome.StoryboardCommentMaxMentions)
	d.notifyComment(ctx, storyboardID, storyID, userID, thunderdome.NotificationTypeStoryboardMentioned, mentioned)
	if parentUserID.Valid {
		d.notifyComment(ctx, storyboardID, storyID, userID, thunderdome.NotificationTypeStoryboardReply,
			notification.Without([]string{strings.ToLower(parentUserID.String)}, mentioned))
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
		notification.NewlyMentioned(comment, before, thunderdome.StoryboardCommentMaxMentions))

	return d.GetStoryboardGoals(storyboardID), nil
}

// notifyComment tells people about a comment on a story. Each story keeps its own notice, and the link opens its
// comments. A failure is logged and not returned, as the comment is already saved.
func (d *Service) notifyComment(ctx context.Context, storyboardID string, storyID string, actorID string, kind string, userIDs []string) {
	if err := notification.Notify(ctx, d.DB, notification.Notice{
		Type: kind, ReferenceID: storyboardID, TargetID: storyID, ActorID: actorID,
		Data: map[string]string{"storyId": storyID},
	}, userIDs); err != nil {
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
