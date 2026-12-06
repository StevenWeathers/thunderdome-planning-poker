package storyboard

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func allUUIDs(ids []string) bool {
	for _, id := range ids {
		if !isUUID(id) {
			return false
		}
	}

	return len(ids) > 0
}

// ArchiveStoryboardStories hides stories from the board until they are restored. It returns the goals that are left.
func (d *Service) ArchiveStoryboardStories(ctx context.Context, storyboardID string, userID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error) {
	if !allUUIDs(storyIDs) || len(storyIDs) > thunderdome.StoryboardStoryBulkMaxStories {
		return nil, thunderdome.ErrStoryboardStoriesInvalid
	}
	if !isUUID(userID) {
		userID = ""
	}

	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story
		SET archived_at = CURRENT_TIMESTAMP, archived_by = NULLIF($3, '')::uuid, updated_date = CURRENT_TIMESTAMP
		WHERE storyboard_id = $1 AND id = ANY($2::uuid[]) AND archived_at IS NULL;`,
		storyboardID, storyIDs, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("archive storyboard stories error: %w", err)
	}
	if count, err := result.RowsAffected(); err == nil && count == 0 {
		return nil, thunderdome.ErrStoryboardStoriesInvalid
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// RestoreStoryboardStories puts archived stories back on the board, where they were. It returns the goals.
func (d *Service) RestoreStoryboardStories(ctx context.Context, storyboardID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error) {
	if !allUUIDs(storyIDs) || len(storyIDs) > thunderdome.StoryboardStoryBulkMaxStories {
		return nil, thunderdome.ErrStoryboardStoriesInvalid
	}

	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story
		SET archived_at = NULL, archived_by = NULL, updated_date = CURRENT_TIMESTAMP
		WHERE storyboard_id = $1 AND id = ANY($2::uuid[]) AND archived_at IS NOT NULL;`,
		storyboardID, storyIDs,
	)
	if err != nil {
		return nil, fmt.Errorf("restore storyboard stories error: %w", err)
	}
	if count, err := result.RowsAffected(); err == nil && count == 0 {
		return nil, thunderdome.ErrStoryboardStoriesInvalid
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// GetStoryboardArchive lists the archived stories of a storyboard, the latest archived first. Names of stories a
// brainstorm still hides from the viewer are left out.
func (d *Service) GetStoryboardArchive(ctx context.Context, storyboardID string, viewerID string) ([]*thunderdome.StoryboardArchivedStory, error) {
	if !isUUID(viewerID) {
		viewerID = ""
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT s.id,
			CASE WHEN s.hidden AND s.author_id IS DISTINCT FROM NULLIF($2, '')::uuid THEN '' ELSE COALESCE(s.name, '') END,
			COALESCE(g.name, ''), COALESCE(c.name, ''), COALESCE(s.archived_by::text, ''), COALESCE(u.name, ''), s.archived_at
		FROM thunderdome.storyboard_story s
		LEFT JOIN thunderdome.storyboard_goal g ON g.id = s.goal_id
		LEFT JOIN thunderdome.storyboard_column c ON c.id = s.column_id
		LEFT JOIN thunderdome.users u ON u.id = s.archived_by
		WHERE s.storyboard_id = $1 AND s.archived_at IS NOT NULL
		ORDER BY s.archived_at DESC, s.id;`,
		storyboardID, viewerID,
	)
	if err != nil {
		return nil, fmt.Errorf("get storyboard archive query error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	stories := make([]*thunderdome.StoryboardArchivedStory, 0)
	for rows.Next() {
		a := &thunderdome.StoryboardArchivedStory{}
		if err := rows.Scan(&a.ID, &a.Name, &a.GoalName, &a.ColumnName, &a.ArchivedBy, &a.ArchivedByName, &a.ArchivedAt); err != nil {
			return nil, fmt.Errorf("get storyboard archive scan error: %w", err)
		}
		stories = append(stories, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard archive rows error: %w", err)
	}

	return stories, nil
}
