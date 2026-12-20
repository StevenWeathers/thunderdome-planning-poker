package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// who was mentioned is of no use outside the project, the name stays as text
var mentionAttributes = regexp.MustCompile(` data-mention="[^"]*"`)

// gameItem is what a story is made from
type gameItem struct {
	id, projectID, key, title, description, typeName, typeKey, priorityKey string
	typeIsGlobal                                                           bool
}

// storyType is the Planning Poker story type matching a work item type, custom types keep their name
func storyType(item gameItem) string {
	if item.typeIsGlobal {
		if name, ok := map[string]string{
			"epic": "Epic", "story": "Story", "bug": "Bug", "spike": "Spike", "task": "Task", "sub-task": "Subtask",
		}[item.typeKey]; ok {
			return name
		}
	}

	return item.typeName
}

// storyPriority is the Planning Poker priority matching a work item priority, 99 for none
func storyPriority(priorityKey string) int32 {
	if priority, ok := map[string]int32{
		"blocker": 1, "urgent": 1, "highest": 2, "high": 3, "medium": 4, "low": 5, "lowest": 5,
	}[priorityKey]; ok {
		return priority
	}

	return 99
}

// gameItems gets the active items among those listed that the user can open, in project and rank order, failing unless
// that is all of them
func (s *Service) gameItems(ctx context.Context, userID string, itemIDs []string,
	projectID string,
) ([]gameItem, error) {
	ids := slices.Compact(slices.Sorted(slices.Values(itemIDs)))
	if len(ids) == 0 || len(ids) > thunderdome.GameMaxItems {
		return nil, thunderdome.ErrGameItemInvalid
	}

	var isAdmin bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT type = 'ADMIN' FROM thunderdome.users WHERE id = $1`, userID,
	).Scan(&isAdmin)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrGameItemInvalid
	}
	if err != nil {
		return nil, fmt.Errorf("find game item user error: %w", err)
	}
	viewer := thunderdome.ItemViewer{UserID: userID, IsAdmin: isAdmin}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, i.project_id, i.item_key, i.title, COALESCE(i.description, ''), t.name, t.type_key,
			t.organization_id IS NULL AND t.team_id IS NULL, COALESCE(p.priority_key, '')
		FROM thunderdome.project_item i
		JOIN thunderdome.project ON project.id = i.project_id
		JOIN thunderdome.item_type t ON t.id = i.type_id
		LEFT JOIN thunderdome.item_priority p ON p.id = i.priority_id
		WHERE i.id = ANY($1::text[]::uuid[]) AND i.archived_at IS NULL
			AND ($2 = '' OR i.project_id::text = $2) AND `+project.OpenTo("$3")+` AND `+project.Active+`
		ORDER BY project.name, project.id, i.rank`,
		ids, projectID, viewerParam(viewer),
	)
	if err != nil {
		return nil, fmt.Errorf("list game items error: %w", err)
	}
	defer rows.Close()

	items := make([]gameItem, 0, len(ids))
	for rows.Next() {
		var item gameItem
		if err := rows.Scan(&item.id, &item.projectID, &item.key, &item.title, &item.description, &item.typeName,
			&item.typeKey, &item.typeIsGlobal, &item.priorityKey); err != nil {
			return nil, fmt.Errorf("scan game item error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list game items error: %w", err)
	}
	if len(items) != len(ids) {
		return nil, thunderdome.ErrGameItemInvalid
	}

	return items, nil
}

// CheckGameItems confirms the user can bring all of a project's items into a game
func (s *Service) CheckGameItems(ctx context.Context, projectID string, userID string, itemIDs []string) error {
	_, err := s.gameItems(ctx, userID, itemIDs, projectID)

	return err
}

// AddItemsToGame adds a story to a Planning Poker game for each of the items the user can open that it doesn't have
// yet. The link of each comes from itemLink.
func (s *Service) AddItemsToGame(ctx context.Context, pokerID string, userID string, itemIDs []string,
	itemLink func(projectID string, itemID string) string,
) error {
	items, err := s.gameItems(ctx, userID, itemIDs, "")
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin game items error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// holds the order of the stories while they are placed
	var id string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.poker WHERE id = $1 FOR NO KEY UPDATE`, pokerID,
	).Scan(&id); err != nil {
		return fmt.Errorf("find game for items error: %w", err)
	}

	for _, item := range items {
		var present bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.poker_story_item m
				JOIN thunderdome.poker_story ps ON ps.id = m.story_id
				WHERE ps.poker_id = $1 AND m.item_id = $2)`,
			pokerID, item.id,
		).Scan(&present); err != nil {
			return fmt.Errorf("find game item story error: %w", err)
		}
		if present {
			continue
		}

		// images stay, and are served only to those who can open the project
		description := mentionAttributes.ReplaceAllString(s.sanitize(item.description), "")
		// the acceptance criteria are shown to the players with their state as of now
		criteria, err := listAcceptance(ctx, tx, item.id)
		if err != nil {
			return err
		}
		acceptance := s.sanitize(thunderdome.AcceptanceCriteriaHTML(criteria))
		var storyID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.poker_story (poker_id, name, type, reference_id, link, description,
				acceptance_criteria, priority, position)
			VALUES ($1, $2, $3, $4, $5, $6, $8, $7, (
				COALESCE((SELECT MAX(position) FROM thunderdome.poker_story WHERE poker_id = $1), -1) + 1
			))
			RETURNING id`,
			pokerID, item.title, storyType(item), item.key, itemLink(item.projectID, item.id), description,
			storyPriority(item.priorityKey), acceptance,
		).Scan(&storyID); err != nil {
			return fmt.Errorf("add game item story error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.poker_story_item (story_id, item_id) VALUES ($1, $2)`, storyID, item.id,
		); err != nil {
			return fmt.Errorf("record game item story error: %w", err)
		}
		if err := poker.RecordStoryImages(ctx, tx, storyID, description); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit game items error: %w", err)
	}

	return nil
}

// ApplyEstimate gives the work item a story was made from the points the story was finalized with. Nothing happens for
// other stories, archived items, points that aren't an estimate, or when the user can't open the item's project.
func (s *Service) ApplyEstimate(ctx context.Context, storyID string, userID string, points string) error {
	if slices.Contains(thunderdome.NonEstimates, points) {
		return nil
	}

	var itemID, projectID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT i.id, i.project_id
		FROM thunderdome.poker_story_item m
		JOIN thunderdome.project_item i ON i.id = m.item_id AND i.archived_at IS NULL
		JOIN thunderdome.project ON project.id = i.project_id AND `+project.Active+`
		JOIN thunderdome.users u ON u.id = $2
		WHERE m.story_id = $1 AND (u.type = 'ADMIN' OR `+project.VisibleTo("u.id")+`)`,
		storyID, userID,
	).Scan(&itemID, &projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find estimated item error: %w", err)
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		before, err := readItemState(ctx, tx, itemID)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET story_points = $2, updated_at = NOW()
			WHERE id = $1 AND archived_at IS NULL AND story_points IS DISTINCT FROM $2`,
			itemID, points,
		)
		if err != nil {
			return fmt.Errorf("apply estimate error: %w", err)
		}
		if count, err := result.RowsAffected(); err != nil || count == 0 {
			if err != nil {
				return fmt.Errorf("apply estimate error: %w", err)
			}

			return nil
		}

		return recordChanges(ctx, tx, itemID, userID, before)
	})
}
