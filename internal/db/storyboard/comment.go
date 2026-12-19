package storyboard

import (
	"context"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/comment"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var errCommentChangeNotAllowed = errors.New("COMMENT_CHANGE_NOT_ALLOWED")

// storyComments is the thread of the comments on stories, moderated by the storyboard's facilitators and the admins
// of its team
func (d *Service) storyComments() *comment.Thread {
	return comment.New(d.DB, d.HTMLSanitizerPolicy, d.Logger, comment.Surface{
		Comments:  "thunderdome.storyboard_story_comment",
		Reactions: "thunderdome.storyboard_story_comment_reaction",
		On:        "story_id",
		Targets:   "thunderdome.storyboard_story",
		Carry:     []string{"storyboard_id"},
		InScope:   "t.storyboard_id = {scope}",
		Moderates: `(
			EXISTS (SELECT 1 FROM thunderdome.storyboard_facilitator sf WHERE sf.storyboard_id = {scope} AND sf.user_id = {user})
			OR ` + db.TeamAdminCondition("(SELECT ms.team_id FROM thunderdome.storyboard ms WHERE ms.id = {scope})", "{user}") + `)`,
		Mentioned: thunderdome.NotificationTypeStoryboardMentioned,
		Replied:   thunderdome.NotificationTypeStoryboardReply,
		// each story keeps its own notice, and the link opens its comments
		Notice: func(_ context.Context, storyboardID string, storyID string) (notification.Notice, error) {
			return notification.Notice{
				ReferenceID: storyboardID, TargetID: storyID, Data: map[string]string{"storyId": storyID},
			}, nil
		},
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrStoryboardCommentInvalid,
			comment.ErrParentInvalid:    thunderdome.ErrStoryboardCommentParentInvalid,
			comment.ErrTargetNotFound:   thunderdome.ErrStoryboardCommentInvalid,
			comment.ErrNotFound:         thunderdome.ErrStoryboardCommentNotFound,
			comment.ErrNotModerator:     errCommentChangeNotAllowed,
			comment.ErrReactionNotFound: errCommentChangeNotAllowed,
		},
	})
}

// CanModerateComments reports whether the user may edit and delete anyone's story comments in the storyboard
func (d *Service) CanModerateComments(ctx context.Context, storyboardID string, userID string) (bool, error) {
	return d.storyComments().MayModerate(ctx, storyboardID, userID)
}

// AddStoryComment adds a comment to a story, as a reply when it names the comment it is to
func (d *Service) AddStoryComment(storyboardID string, userID string, storyID string, comment string, parentID string) ([]*thunderdome.StoryboardGoal, error) {
	if err := d.storyComments().Add(context.Background(), storyboardID, storyID, userID, comment, parentID); err != nil {
		return nil, err
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// EditStoryComment edits a story comment for its writer, a facilitator or a team admin
func (d *Service) EditStoryComment(storyboardID string, userID string, commentID string, comment string) ([]*thunderdome.StoryboardGoal, error) {
	if err := d.storyComments().Edit(context.Background(), storyboardID, userID, commentID, comment); err != nil {
		return nil, err
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// DeleteStoryComment deletes a story comment, and its replies, for its writer, a facilitator or a team admin
func (d *Service) DeleteStoryComment(storyboardID string, userID string, commentID string) ([]*thunderdome.StoryboardGoal, error) {
	if err := d.storyComments().Delete(context.Background(), storyboardID, userID, commentID); err != nil {
		return nil, err
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// StoryCommentReactionAdd adds the user's reaction to a story comment, ignoring one they already made
func (d *Service) StoryCommentReactionAdd(storyboardID string, commentID string, userID string, reaction string) ([]*thunderdome.StoryboardGoal, error) {
	if err := d.storyComments().React(context.Background(), storyboardID, userID, commentID, reaction); err != nil {
		return nil, err
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// StoryCommentReactionDelete removes the user's own reaction from a story comment
func (d *Service) StoryCommentReactionDelete(storyboardID string, userID string, reactionID string) ([]*thunderdome.StoryboardGoal, error) {
	if err := d.storyComments().Unreact(context.Background(), storyboardID, userID, reactionID); err != nil {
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
					EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = s.team_id AND tu.user_id = u.id)
					OR EXISTS (
						SELECT 1 FROM thunderdome.project_storyboard ps
						JOIN thunderdome.active_project_user pu ON pu.project_id = ps.project_id
						WHERE ps.storyboard_id = s.id AND pu.user_id = u.id))))
		AND NOT EXISTS (SELECT 1 FROM thunderdome.storyboard dr WHERE dr.id = $1 AND `+db.SessionDisabled("storyboard", "dr", "u.id")+`)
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
