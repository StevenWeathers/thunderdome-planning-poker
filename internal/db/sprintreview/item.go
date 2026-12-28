package sprintreview

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// openProject is a condition that the user can open thunderdome.project, as site admins can any of them
func openProject(user string) string {
	return `(EXISTS (SELECT 1 FROM thunderdome.users au WHERE au.id = ` + user + ` AND au.type = 'ADMIN') OR ` +
		project.VisibleTo(user) + `)`
}

// openSprint gives the project of a sprint the user can open
func openSprint(ctx context.Context, q querier, sprintID string, userID string) (string, error) {
	var projectID string
	err := q.QueryRowContext(ctx,
		`SELECT project.id FROM thunderdome.project_sprint sp
		JOIN thunderdome.project ON project.id = sp.project_id
		WHERE sp.id = $1 AND `+openProject("$2::uuid"),
		sprintID, userID,
	).Scan(&projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrSprintReviewSprintInvalid
	}
	if err != nil {
		return "", fmt.Errorf("find sprint review sprint error: %w", err)
	}

	return projectID, nil
}

// SprintProjectID is the project of a sprint, whoever asks: the caller confirms they may add to it
func (s *Service) SprintProjectID(ctx context.Context, sprintID string) (string, error) {
	var projectID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT project_id FROM thunderdome.project_sprint WHERE id = $1`, sprintID).Scan(&projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrSprintReviewSprintInvalid
	}
	if err != nil {
		return "", fmt.Errorf("find sprint review sprint project error: %w", err)
	}

	return projectID, nil
}

// copyInto copies the work items the condition selects, after those already in the review and leaving out those that
// are. The condition uses i for the work item and $1 for the review, and its own parameters from $2.
func copyInto(condition string) string {
	return `INSERT INTO thunderdome.sprint_review_item
			(sprint_review_id, project_item_id, item_key, title, item_type, description, position)
		SELECT $1, i.id, i.item_key, LEFT(i.title, 256), COALESCE(t.name, ''), COALESCE(i.description, ''),
			(SELECT COALESCE(MAX(position), 0) FROM thunderdome.sprint_review_item WHERE sprint_review_id = $1)
				+ ROW_NUMBER() OVER (ORDER BY i.rank, i.id)
		FROM thunderdome.project_item i
		LEFT JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE ` + condition + `
			AND NOT EXISTS (SELECT 1 FROM thunderdome.sprint_review_item x
				WHERE x.sprint_review_id = $1 AND x.project_item_id = i.id)
		ORDER BY i.rank, i.id`
}

// copySprintItems copies the finished items of a sprint: those done so far in one that is running, and those recorded
// as done in a completed one. Items closed without being delivered are left out.
func copySprintItems(ctx context.Context, q querier, reviewID string, sprintID string, userID string) error {
	if _, err := openSprint(ctx, q, sprintID, userID); err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, copyInto(`EXISTS (SELECT 1 FROM thunderdome.project_sprint sp
			WHERE sp.id = $2 AND CASE WHEN sp.completed_at IS NULL
				THEN sp.started_at IS NOT NULL AND i.sprint_id = sp.id AND i.archived_at IS NULL
					AND EXISTS (SELECT 1 FROM thunderdome.item_status s
						WHERE s.id = i.status_id AND s.category = $3 AND NOT s.not_delivered)
				ELSE EXISTS (SELECT 1 FROM thunderdome.project_sprint_item r
						WHERE r.sprint_id = sp.id AND r.item_id = i.id AND r.at_end AND r.end_category = $3
							AND NOT r.end_not_delivered)
				END) AND NOT EXISTS (SELECT 1 FROM thunderdome.sprint_review_removed_item x
			WHERE x.sprint_review_id = $1 AND x.project_item_id = i.id)`), reviewID, sprintID, thunderdome.ItemCategoryDone); err != nil {
		return fmt.Errorf("copy sprint review sprint items error: %w", err)
	}

	return nil
}

// copyWorkItems copies the work items picked that are in projects the user can open
func copyWorkItems(ctx context.Context, q querier, reviewID string, userID string, itemIDs []string) error {
	if len(itemIDs) == 0 {
		return nil
	}
	var found int
	if err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_item i JOIN thunderdome.project ON project.id = i.project_id
		WHERE i.id = ANY($1::uuid[]) AND `+openProject("$2::uuid"),
		itemIDs, userID,
	).Scan(&found); err != nil {
		return fmt.Errorf("find sprint review work items error: %w", err)
	}
	if found != len(uniq(itemIDs)) {
		return thunderdome.ErrSprintReviewItemInvalid
	}
	if _, err := q.ExecContext(ctx, copyInto(`i.id = ANY($2::uuid[])`), reviewID, itemIDs); err != nil {
		return fmt.Errorf("copy sprint review work items error: %w", err)
	}

	return nil
}

func uniq(ids []string) map[string]struct{} {
	set := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}

	return set
}

func (s *Service) insertItem(ctx context.Context, q querier, reviewID string, in thunderdome.SprintReviewItemInput,
) error {
	if err := in.Normalize(); err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx,
		`INSERT INTO thunderdome.sprint_review_item
			(sprint_review_id, item_key, title, item_type, description, link, position)
		SELECT $1, $2, $3, $4, $5, $6, COALESCE(MAX(position), 0) + 1
		FROM thunderdome.sprint_review_item WHERE sprint_review_id = $1`,
		reviewID, in.ItemKey, in.Title, in.Type, s.sanitize(in.Description), in.Link,
	); err != nil {
		return fmt.Errorf("add sprint review item error: %w", err)
	}

	return nil
}

func checkItemCount(ctx context.Context, q querier, reviewID string) error {
	var count int
	if err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.sprint_review_item WHERE sprint_review_id = $1`, reviewID,
	).Scan(&count); err != nil {
		return fmt.Errorf("count sprint review items error: %w", err)
	}
	if count > thunderdome.SprintReviewMaxItems {
		return thunderdome.ErrSprintReviewTooManyItems
	}

	return nil
}

// AddItems adds what a facilitator typed or picked from work items, and with sprint the items of the review's sprint
// finished since they were last copied
func (s *Service) AddItems(ctx context.Context, reviewID string, userID string, in thunderdome.SprintReviewAddItems,
) error {
	return s.change(ctx, reviewID, "add items", func(tx *sql.Tx) error {
		if in.Sprint {
			var sprintID sql.NullString
			if err := tx.QueryRowContext(ctx,
				`SELECT sprint_id FROM thunderdome.sprint_review WHERE id = $1`, reviewID).Scan(&sprintID); err != nil {
				return fmt.Errorf("find sprint review sprint error: %w", err)
			}
			if !sprintID.Valid {
				return thunderdome.ErrSprintReviewSprintInvalid
			}
			if err := copySprintItems(ctx, tx, reviewID, sprintID.String, userID); err != nil {
				return err
			}
		}
		if err := copyWorkItems(ctx, tx, reviewID, userID, in.WorkItemIDs); err != nil {
			return err
		}
		if err := confirmImporter(ctx, tx, userID, in.Items); err != nil {
			return err
		}
		for _, item := range in.Items {
			if err := s.insertItem(ctx, tx, reviewID, item); err != nil {
				return err
			}
		}

		return checkItemCount(ctx, tx, reviewID)
	})
}

// confirmImporter refuses guests items that say where they came from, as only registered users import
func confirmImporter(ctx context.Context, q querier, userID string, items []thunderdome.SprintReviewItemInput) error {
	if !slices.ContainsFunc(items, func(item thunderdome.SprintReviewItemInput) bool { return item.Link != "" }) {
		return nil
	}
	var guest bool
	if err := q.QueryRowContext(ctx,
		`SELECT type = 'GUEST' FROM thunderdome.users WHERE id = $1`, userID).Scan(&guest); err != nil {
		return fmt.Errorf("find sprint review importer error: %w", err)
	}
	if guest {
		return thunderdome.ErrSprintReviewNotAllowed
	}

	return nil
}

// RemoveItem takes an item, and the feedback on it, out of a review
func (s *Service) RemoveItem(ctx context.Context, reviewID string, itemID string) error {
	return s.change(ctx, reviewID, "remove item", func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review SET current_item_started_at = NULL
			WHERE id = $1 AND current_item_id = $2`, reviewID, itemID); err != nil {
			return fmt.Errorf("remove sprint review item error: %w", err)
		}
		// remembered, so that adding the sprint's newly finished items doesn't bring it back
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.sprint_review_removed_item (sprint_review_id, project_item_id)
			SELECT sprint_review_id, project_item_id FROM thunderdome.sprint_review_item
			WHERE sprint_review_id = $1 AND id = $2 AND project_item_id IS NOT NULL
			ON CONFLICT DO NOTHING`, reviewID, itemID); err != nil {
			return fmt.Errorf("remember removed sprint review item error: %w", err)
		}
		result, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.sprint_review_item WHERE sprint_review_id = $1 AND id = $2`, reviewID, itemID)

		return requireRow(result, err, "remove item", thunderdome.ErrSprintReviewItemInvalid)
	})
}

// OrderItems puts the items in the order given, which names every one of them
func (s *Service) OrderItems(ctx context.Context, reviewID string, itemIDs []string) error {
	return s.change(ctx, reviewID, "order items", func(tx *sql.Tx) error {
		var total, named int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*), COUNT(*) FILTER (WHERE id = ANY($2::uuid[]))
			FROM thunderdome.sprint_review_item WHERE sprint_review_id = $1`,
			reviewID, itemIDs,
		).Scan(&total, &named); err != nil {
			return fmt.Errorf("order sprint review items error: %w", err)
		}
		if total != named || total != len(uniq(itemIDs)) || len(itemIDs) != total {
			return thunderdome.ErrSprintReviewItemInvalid
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review_item i SET position = o.position
			FROM unnest($2::uuid[]) WITH ORDINALITY AS o(id, position)
			WHERE i.id = o.id AND i.sprint_review_id = $1`, reviewID, itemIDs); err != nil {
			return fmt.Errorf("order sprint review items error: %w", err)
		}

		return nil
	})
}

// SetItemDetails sets who presents an item and its time box
func (s *Service) SetItemDetails(ctx context.Context, reviewID string, itemID string,
	in thunderdome.SprintReviewItemDetails,
) error {
	if err := in.Normalize(); err != nil {
		return err
	}

	return s.change(ctx, reviewID, "item details", func(tx *sql.Tx) error {
		if in.PresenterID != "" {
			err := tx.QueryRowContext(ctx,
				`SELECT u.name FROM thunderdome.sprint_review_user ru JOIN thunderdome.users u ON u.id = ru.user_id
				WHERE ru.sprint_review_id = $1 AND ru.user_id = $2`, reviewID, in.PresenterID,
			).Scan(&in.PresenterName)
			if errors.Is(err, sql.ErrNoRows) {
				return thunderdome.ErrSprintReviewPresenterInvalid
			}
			if err != nil {
				return fmt.Errorf("find sprint review presenter error: %w", err)
			}
		}
		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review_item
			SET presenter_id = NULLIF($3, '')::uuid, presenter_name = LEFT($4, 100), timebox_minutes = $5
			WHERE sprint_review_id = $1 AND id = $2`,
			reviewID, itemID, in.PresenterID, in.PresenterName, in.TimeboxMinutes)

		return requireRow(result, err, "item details", thunderdome.ErrSprintReviewItemInvalid)
	})
}

// SetItemStatus marks an item as shown, skipped or neither
func (s *Service) SetItemStatus(ctx context.Context, reviewID string, itemID string, status string) error {
	if !thunderdome.IsSprintReviewItemStatus(status) {
		return thunderdome.ErrSprintReviewItemInvalid
	}

	return s.change(ctx, reviewID, "item status", func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review_item SET status = $3 WHERE sprint_review_id = $1 AND id = $2`,
			reviewID, itemID, status)

		return requireRow(result, err, "item status", thunderdome.ErrSprintReviewItemInvalid)
	})
}

// SetCurrentItem is the item the facilitator is showing, which is then shown, or none when itemID is empty. Its time
// box starts again.
func (s *Service) SetCurrentItem(ctx context.Context, reviewID string, itemID string) error {
	return s.change(ctx, reviewID, "current item", func(tx *sql.Tx) error {
		if itemID != "" {
			result, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.sprint_review_item SET status = $3 WHERE sprint_review_id = $1 AND id = $2`,
				reviewID, itemID, thunderdome.SprintReviewItemShown)
			if err := requireRow(result, err, "current item", thunderdome.ErrSprintReviewItemInvalid); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review SET current_item_id = NULLIF($2, '')::uuid,
				current_item_started_at = CASE WHEN $2 = '' THEN NULL ELSE NOW() END
			WHERE id = $1`, reviewID, itemID); err != nil {
			return fmt.Errorf("sprint review current item error: %w", err)
		}

		return nil
	})
}

func (s *Service) items(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewItem, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, i.item_key, i.title, i.item_type, i.description, i.link, COALESCE(i.presenter_id::text, ''),
			i.presenter_name, i.timebox_minutes, i.status
		FROM thunderdome.sprint_review_item i WHERE i.sprint_review_id = $1 ORDER BY i.position, i.id`, reviewID)
	if err != nil {
		return nil, fmt.Errorf("list sprint review items error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.SprintReviewItem, 0)
	for rows.Next() {
		item := &thunderdome.SprintReviewItem{}
		if err := rows.Scan(&item.ID, &item.ItemKey, &item.Title, &item.Type, &item.Description, &item.Link,
			&item.PresenterID,
			&item.PresenterName, &item.TimeboxMinutes, &item.Status); err != nil {
			return nil, fmt.Errorf("scan sprint review item error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review items error: %w", err)
	}

	return items, nil
}

// ItemLinks are where the work items of a review's items are, only for those the user can open
func (s *Service) ItemLinks(ctx context.Context, reviewID string, userID string,
) ([]*thunderdome.SprintReviewItemLink, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT x.id, i.project_id, i.id FROM thunderdome.sprint_review_item x
		JOIN thunderdome.project_item i ON i.id = x.project_item_id
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE x.sprint_review_id = $1 AND `+openProject("$2::uuid"),
		reviewID, userID)
	if err != nil {
		return nil, fmt.Errorf("list sprint review item links error: %w", err)
	}
	defer rows.Close()

	links := make([]*thunderdome.SprintReviewItemLink, 0)
	for rows.Next() {
		link := &thunderdome.SprintReviewItemLink{}
		if err := rows.Scan(&link.ItemID, &link.ProjectID, &link.ProjectItemID); err != nil {
			return nil, fmt.Errorf("scan sprint review item link error: %w", err)
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review item links error: %w", err)
	}

	return links, nil
}
