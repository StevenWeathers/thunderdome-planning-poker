package storyboard

import (
	"context"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// historyMergeSeconds is how long a person's repeated change of the same kind to the same story is one event
const historyMergeSeconds = 60

// RecordStoryboardEvent notes that someone did something on a storyboard. Edits of the same story by the same person,
// like each save of a description, are kept as one event until a minute has gone by without one.
func (d *Service) RecordStoryboardEvent(ctx context.Context, storyboardID string, userID string, eventType string, storyID string, subject string, detail string) error {
	subject = truncateRunes(subject, 255)
	detail = truncateRunes(detail, 255)
	if !isUUID(userID) {
		userID = ""
	}
	if !isUUID(storyID) {
		storyID = ""
	}

	if storyID != "" && userID != "" && strings.HasPrefix(eventType, "update_") {
		result, err := d.DB.ExecContext(ctx,
			`UPDATE thunderdome.storyboard_event SET created_at = CURRENT_TIMESTAMP, subject = $5, detail = $6
			WHERE id = (
				SELECT id FROM thunderdome.storyboard_event
				WHERE storyboard_id = $1 AND user_id = $2 AND type = $3 AND story_id = $4
					AND created_at > CURRENT_TIMESTAMP - make_interval(secs => $7)
				ORDER BY created_at DESC LIMIT 1
			);`,
			storyboardID, userID, eventType, storyID, subject, detail, historyMergeSeconds,
		)
		if err != nil {
			return fmt.Errorf("record storyboard event merge error: %w", err)
		}
		if count, err := result.RowsAffected(); err == nil && count > 0 {
			return nil
		}
	}

	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.storyboard_event (storyboard_id, user_id, type, story_id, subject, detail)
		VALUES ($1, NULLIF($2, '')::uuid, $3, NULLIF($4, '')::uuid, $5, $6);`,
		storyboardID, userID, eventType, storyID, subject, detail,
	); err != nil {
		return fmt.Errorf("record storyboard event error: %w", err)
	}

	return nil
}

// PruneStoryboardEvents forgets the events of a storyboard that are older than the days
func (d *Service) PruneStoryboardEvents(ctx context.Context, storyboardID string, days int) error {
	if days <= 0 {
		return nil
	}
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_event
		WHERE storyboard_id = $1 AND created_at < CURRENT_TIMESTAMP - make_interval(days => $2);`,
		storyboardID, days,
	); err != nil {
		return fmt.Errorf("prune storyboard events error: %w", err)
	}

	return nil
}

// StoryboardStoryName is the name of a story, empty when there is none
func (d *Service) StoryboardStoryName(ctx context.Context, storyboardID string, storyID string) string {
	if !isUUID(storyID) {
		return ""
	}
	var name string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT CASE WHEN hidden THEN '' ELSE COALESCE(name, '') END FROM thunderdome.storyboard_story
		WHERE storyboard_id = $1 AND id = $2;`,
		storyboardID, storyID,
	).Scan(&name); err != nil {
		return ""
	}

	return name
}

// GetStoryboardEvents lists what happened on a storyboard, the latest first. The names of stories a brainstorm still
// hides from the viewer are left out.
func (d *Service) GetStoryboardEvents(ctx context.Context, storyboardID string, viewerID string, limit int, offset int) ([]*thunderdome.StoryboardEvent, error) {
	if limit <= 0 || limit > thunderdome.StoryboardHistoryMaxLimit {
		limit = thunderdome.StoryboardHistoryMaxLimit
	}
	if offset < 0 {
		offset = 0
	}
	if !isUUID(viewerID) {
		viewerID = ""
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT e.id, COALESCE(e.user_id::text, ''), COALESCE(u.name, ''), e.type, COALESCE(e.story_id::text, ''),
			CASE WHEN s.id IS NULL THEN e.subject
				WHEN s.hidden AND s.author_id IS DISTINCT FROM NULLIF($2, '')::uuid THEN ''
				ELSE COALESCE(s.name, '') END,
			CASE WHEN s.hidden AND s.author_id IS DISTINCT FROM NULLIF($2, '')::uuid THEN '' ELSE e.detail END,
			e.created_at
		FROM thunderdome.storyboard_event e
		LEFT JOIN thunderdome.users u ON u.id = e.user_id
		LEFT JOIN thunderdome.storyboard_story s ON s.id = e.story_id
		WHERE e.storyboard_id = $1
		ORDER BY e.created_at DESC, e.id DESC
		LIMIT $3 OFFSET $4;`,
		storyboardID, viewerID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("get storyboard events query error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	events := make([]*thunderdome.StoryboardEvent, 0)
	for rows.Next() {
		e := &thunderdome.StoryboardEvent{}
		if err := rows.Scan(&e.ID, &e.UserID, &e.UserName, &e.Type, &e.StoryID, &e.Subject, &e.Detail, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("get storyboard events scan error: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard events rows error: %w", err)
	}

	return events, nil
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}

	return string(runes[:limit])
}
