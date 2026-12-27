package storyboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// pokerStory is a storyboard story as it is sent to a game
type pokerStory struct {
	id, name, content string
	criteria          []string
}

// AddStoriesToGame adds a Planning Poker game story for each of the storyboard stories, in the order of the
// storyboard, and remembers which story each came from so that its final points can be written back. Stories the game
// already has from the storyboard are left as they are. Every story must be one of the storyboard that is not hidden
// by a brainstorm. It returns how many stories the game gained.
func (d *Service) AddStoriesToGame(ctx context.Context, storyboardID string, pokerID string, storyIDs []string,
	link string,
) (int, error) {
	ids := slices.Compact(slices.Sorted(slices.Values(storyIDs)))
	if len(ids) == 0 || len(ids) > thunderdome.StoryboardPokerMaxStories {
		return 0, thunderdome.ErrStoryboardPokerStoriesInvalid
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin storyboard poker error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// holds the order of the stories while they are placed
	var lockedID string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.poker WHERE id = $1 FOR NO KEY UPDATE`, pokerID,
	).Scan(&lockedID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, thunderdome.ErrStoryboardPokerGameInvalid
		}

		return 0, fmt.Errorf("find storyboard poker game error: %w", err)
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT ss.id, COALESCE(ss.name, ''), COALESCE(ss.content, ''),
			COALESCE((SELECT json_agg(c.text ORDER BY c.created_date, c.id)
				FROM thunderdome.storyboard_story_criterion c WHERE c.story_id = ss.id), '[]')::text
		FROM thunderdome.storyboard_story ss
		JOIN thunderdome.storyboard_goal g ON g.id = ss.goal_id
		JOIN thunderdome.storyboard_column c ON c.id = ss.column_id
		WHERE ss.storyboard_id = $1 AND ss.id = ANY($2::text[]::uuid[]) AND NOT ss.hidden AND ss.archived_at IS NULL
		ORDER BY g.display_order, c.display_order, ss.display_order`,
		storyboardID, ids,
	)
	if err != nil {
		return 0, fmt.Errorf("list storyboard poker stories error: %w", err)
	}
	defer rows.Close()

	stories := make([]pokerStory, 0, len(ids))
	for rows.Next() {
		var story pokerStory
		var criteria string
		if err := rows.Scan(&story.id, &story.name, &story.content, &criteria); err != nil {
			return 0, fmt.Errorf("scan storyboard poker story error: %w", err)
		}
		story.criteria = criteriaTexts(criteria)
		stories = append(stories, story)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("list storyboard poker stories error: %w", err)
	}
	rows.Close()
	if len(stories) != len(ids) {
		return 0, thunderdome.ErrStoryboardPokerStoriesInvalid
	}

	added := 0
	for _, story := range stories {
		var present bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.poker_story_storyboard
				WHERE poker_id = $1 AND storyboard_story_id = $2)`,
			pokerID, story.id,
		).Scan(&present); err != nil {
			return 0, fmt.Errorf("find storyboard poker story error: %w", err)
		}
		if present {
			continue
		}

		name := strings.TrimSpace(story.name)
		if name == "" {
			name = "Untitled story"
		}
		var pokerStoryID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.poker_story (poker_id, name, type, reference_id, link, description,
				acceptance_criteria, priority, position)
			VALUES ($1, $2, 'Story', '', $3, $4, $5, 99, (
				COALESCE((SELECT MAX(position) FROM thunderdome.poker_story WHERE poker_id = $1), -1) + 1
			))
			RETURNING id`,
			pokerID, name, link, d.HTMLSanitizerPolicy.Sanitize(story.content),
			d.HTMLSanitizerPolicy.Sanitize(criteriaList(story.criteria)),
		).Scan(&pokerStoryID); err != nil {
			return 0, fmt.Errorf("add storyboard poker story error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.poker_story_storyboard (story_id, poker_id, storyboard_id, storyboard_story_id)
			VALUES ($1, $2, $3, $4)`,
			pokerStoryID, pokerID, storyboardID, story.id,
		); err != nil {
			return 0, fmt.Errorf("record storyboard poker story error: %w", err)
		}
		// the game story is then of the same work item, and shows what is on it
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.poker_story_item (story_id, item_id)
			SELECT $1, item_id FROM thunderdome.session_work_item WHERE storyboard_story_id = $2`,
			pokerStoryID, story.id,
		); err != nil {
			return 0, fmt.Errorf("link storyboard poker story item error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.session_link
				(poker_story_id, wiki_page_id, diagram_id, sketchboard_id, created_by, created_at)
			SELECT $1, wiki_page_id, diagram_id, sketchboard_id, created_by, created_at
			FROM thunderdome.session_link WHERE storyboard_story_id = $2`,
			pokerStoryID, story.id,
		); err != nil {
			return 0, fmt.Errorf("copy storyboard poker story links error: %w", err)
		}
		added++
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit storyboard poker error: %w", err)
	}

	return added, nil
}

// ApplyPokerEstimate gives the storyboard story a game story was made from the points the game story was finalized
// with, and returns the storyboard it is in. Nothing happens, and no storyboard is returned, for other stories, points
// that aren't an estimate or that are the story's already.
func (d *Service) ApplyPokerEstimate(ctx context.Context, pokerStoryID string, points string) (string, error) {
	points = strings.TrimSpace(points)
	if slices.Contains(thunderdome.NonEstimates, points) ||
		len([]rune(points)) > thunderdome.StoryboardStoryPointsMaxLength {
		return "", nil
	}

	var storyboardID string
	err := d.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.storyboard_story ss SET points = $2, updated_date = NOW()
		FROM thunderdome.poker_story_storyboard m
		WHERE m.story_id = $1 AND ss.id = m.storyboard_story_id AND ss.points IS DISTINCT FROM $2
		RETURNING ss.storyboard_id`,
		pokerStoryID, points,
	).Scan(&storyboardID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("apply poker estimate error: %w", err)
	}

	return storyboardID, nil
}

// criteriaTexts reads the texts of the criteria from their JSON
func criteriaTexts(raw string) []string {
	var texts []string
	if err := json.Unmarshal([]byte(raw), &texts); err != nil {
		return nil
	}

	return slices.DeleteFunc(texts, func(text string) bool { return strings.TrimSpace(text) == "" })
}

// criteriaList is the acceptance criteria as the HTML list a game story keeps them in
func criteriaList(criteria []string) string {
	if len(criteria) == 0 {
		return ""
	}
	var list strings.Builder
	list.WriteString("<ul>")
	for _, text := range criteria {
		list.WriteString("<li>" + html.EscapeString(text) + "</li>")
	}
	list.WriteString("</ul>")

	return list.String()
}
