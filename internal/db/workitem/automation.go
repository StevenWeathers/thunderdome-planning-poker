package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetProjectAutomation gets what a project does on its own, which is nothing for a project that never set it
func (s *Service) GetProjectAutomation(ctx context.Context, projectID string) (thunderdome.ProjectAutomation, error) {
	var automation thunderdome.ProjectAutomation

	var exists bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE id = $1)`, projectID).Scan(&exists); err != nil {
		return automation, fmt.Errorf("get project automation error: %w", err)
	}
	if !exists {
		return automation, thunderdome.ErrProjectNotFound
	}

	var days sql.NullInt32
	err := s.DB.QueryRowContext(ctx,
		`SELECT archive_done_after_days, close_parent_when_done, COALESCE(default_assignee_id::text, '')
		FROM thunderdome.project_setting WHERE project_id = $1`, projectID,
	).Scan(&days, &automation.CloseParentWhenDone, &automation.DefaultAssigneeID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return automation, fmt.Errorf("get project automation error: %w", err)
	}
	if days.Valid {
		value := int(days.Int32)
		automation.ArchiveDoneAfterDays = &value
	}

	return automation, nil
}

// SetProjectAutomation sets what a project does on its own. The automation must be normalized.
func (s *Service) SetProjectAutomation(ctx context.Context, projectID string,
	automation thunderdome.ProjectAutomation,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if automation.DefaultAssigneeID != "" {
			people, err := assignableUsers(ctx, tx, projectID, []string{automation.DefaultAssigneeID})
			if err != nil {
				return err
			}
			if len(people) == 0 {
				return thunderdome.ErrAutomationInvalid
			}
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_setting (project_id, archive_done_after_days, close_parent_when_done,
				default_assignee_id)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid)
			ON CONFLICT (project_id) DO UPDATE SET archive_done_after_days = EXCLUDED.archive_done_after_days,
				close_parent_when_done = EXCLUDED.close_parent_when_done,
				default_assignee_id = EXCLUDED.default_assignee_id, updated_at = NOW()`,
			projectID, automation.ArchiveDoneAfterDays, automation.CloseParentWhenDone, automation.DefaultAssigneeID,
		); err != nil {
			return fmt.Errorf("set project automation error: %w", err)
		}

		return nil
	})
}

// defaultAssignee gets who a new work item goes to when nobody is named, empty when the project has nobody set or
// they can no longer be assigned to its work
func defaultAssignee(ctx context.Context, tx *sql.Tx, projectID string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(default_assignee_id::text, '') FROM thunderdome.project_setting WHERE project_id = $1`,
		projectID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) || id == "" {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get default assignee error: %w", err)
	}

	people, err := assignableUsers(ctx, tx, projectID, []string{id})
	if err != nil || len(people) == 0 {
		return "", err
	}

	return id, nil
}

// keptOpen names, in a context, an item that closing what is under it must not close
type keptOpen struct{}

// closeParentIfDone gives the parent of an item the first done status its workflow allows, when the item has just been
// done and nothing else under the parent is open. The status counts as delivered when anything under the parent was,
// and otherwise doesn't. A parent that the workflow won't let be done is left as it is, and that is put in its history. Giving the parent a status closes the one above it in turn, a project having three levels
// at the most.
func (s *Service) closeParentIfDone(ctx context.Context, tx *sql.Tx, projectID string, itemID string) error {
	var on bool
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT close_parent_when_done FROM thunderdome.project_setting WHERE project_id = $1), false)`,
		projectID,
	).Scan(&on); err != nil {
		return fmt.Errorf("get close parent setting error: %w", err)
	}
	if !on {
		return nil
	}

	var itemKey, parentID, parentStatus string
	var itemDone, parentDone, parentArchived bool
	err := tx.QueryRowContext(ctx,
		`SELECT i.item_key, s.category = 'done', COALESCE(p.id::text, ''), COALESCE(p.status_id::text, ''),
			COALESCE(ps.category = 'done', false), COALESCE(p.archived_at IS NOT NULL, false)
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status s ON s.id = i.status_id
		LEFT JOIN thunderdome.project_item p ON p.id = i.parent_id
		LEFT JOIN thunderdome.item_status ps ON ps.id = p.status_id
		WHERE i.project_id = $1 AND i.id = $2`,
		projectID, itemID,
	).Scan(&itemKey, &itemDone, &parentID, &parentStatus, &parentDone, &parentArchived)
	if err != nil {
		return fmt.Errorf("get item to close parent error: %w", err)
	}
	if !itemDone || parentID == "" || parentDone || parentArchived || ctx.Value(keptOpen{}) == parentID {
		return nil
	}

	var open, delivered bool
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(bool_or(cs.category <> 'done'), FALSE),
			COALESCE(bool_or(cs.category = 'done' AND NOT cs.not_delivered), FALSE)
		FROM thunderdome.project_item c JOIN thunderdome.item_status cs ON cs.id = c.status_id
		WHERE c.parent_id = $1 AND c.archived_at IS NULL`, parentID,
	).Scan(&open, &delivered); err != nil {
		return fmt.Errorf("check open children error: %w", err)
	}
	if open {
		return nil
	}

	lookups, err := s.projectLookups(ctx, tx, projectID)
	if err != nil {
		return err
	}
	input, err := storedInput(ctx, tx, projectID, parentID)
	if err != nil {
		return err
	}
	var first, chosen *thunderdome.ItemLookup
	for _, status := range lookups.Statuses {
		if status.Hidden || status.Category != "done" || status.NotDelivered == delivered {
			continue
		}
		if first == nil {
			first = status
		}
		if err := s.checkWorkflow(ctx, tx, projectID, parentID, parentStatus, status.ID, input); err == nil {
			chosen = status
			break
		}
	}
	if first == nil {
		return nil
	}

	if chosen == nil {
		return addHistorySource(ctx, tx, parentID, "", thunderdome.ItemHistorySourceAutomation,
			thunderdome.ItemHistoryStatusSkipped, []thunderdome.ItemHistoryValue{{Name: itemKey}},
			[]thunderdome.ItemHistoryValue{{ID: first.ID, Name: first.Name, Key: first.Key, IsGlobal: first.IsGlobal}})
	}

	var lastHistory int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(id), 0) FROM thunderdome.project_item_history WHERE item_id = $1`, parentID,
	).Scan(&lastHistory); err != nil {
		return fmt.Errorf("get item history mark error: %w", err)
	}
	if err := s.setStatus(ctx, tx, projectID, parentID, "", chosen.ID, false); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item_history SET source = $3 WHERE item_id = $1 AND id > $2`,
		parentID, lastHistory, thunderdome.ItemHistorySourceAutomation,
	); err != nil {
		return fmt.Errorf("mark item history source error: %w", err)
	}

	return nil
}

// ListAutomationProjects gets the projects that archive done work on their own
func (s *Service) ListAutomationProjects(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT ps.project_id FROM thunderdome.project_setting ps
		JOIN thunderdome.project ON project.id = ps.project_id AND `+project.Active+`
		WHERE ps.archive_done_after_days IS NOT NULL ORDER BY ps.project_id`)
	if err != nil {
		return nil, fmt.Errorf("list automation projects error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan automation project error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list automation projects error: %w", err)
	}

	return ids, nil
}

// ArchiveDoneItems archives the work of a project that has been done for as many days as it is set to wait, with what
// is under it. Work only counts when everything under it is done too, and has not changed status for those days. It
// takes at most thunderdome.AutomationArchiveBatch items at a time, each with what is under it, and gives how many
// items it archived in all.
func (s *Service) ArchiveDoneItems(ctx context.Context, projectID string) (int, error) {
	archived := 0
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var days sql.NullInt32
		err := tx.QueryRowContext(ctx,
			`SELECT archive_done_after_days FROM thunderdome.project_setting WHERE project_id = $1`, projectID,
		).Scan(&days)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && !days.Valid) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("get archive days error: %w", err)
		}

		// an item and what is under it, as they stand. What is higher comes first, so that it is archived with what is
		// under it.
		rows, err := tx.QueryContext(ctx,
			`WITH RECURSIVE tree AS (
				SELECT id AS root, id FROM thunderdome.project_item WHERE project_id = $1 AND archived_at IS NULL
				UNION ALL
				SELECT tree.root, child.id FROM tree
				JOIN thunderdome.project_item child ON child.parent_id = tree.id AND child.archived_at IS NULL
			)
			SELECT tree.root FROM tree
			JOIN thunderdome.project_item i ON i.id = tree.id
			JOIN thunderdome.item_status s ON s.id = i.status_id
			JOIN thunderdome.project_item top ON top.id = tree.root
			JOIN thunderdome.item_type top_type ON top_type.id = top.type_id
			GROUP BY tree.root, top_type.hierarchy_level
			HAVING bool_and(s.category = 'done') AND MAX(COALESCE(
				(SELECT MAX(h.created_at) FROM thunderdome.project_item_history h WHERE h.item_id = i.id AND h.field = 'status'),
				i.created_at)) < NOW() - make_interval(days => $2)
			ORDER BY top_type.hierarchy_level, tree.root
			LIMIT $3`,
			projectID, days.Int32, thunderdome.AutomationArchiveBatch)
		if err != nil {
			return fmt.Errorf("find done items error: %w", err)
		}
		defer rows.Close()

		var ids []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return fmt.Errorf("scan done item error: %w", err)
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("find done items error: %w", err)
		}
		rows.Close()

		var lastHistory int64
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(MAX(h.id), 0) FROM thunderdome.project_item_history h
			JOIN thunderdome.project_item i ON i.id = h.item_id WHERE i.project_id = $1`, projectID,
		).Scan(&lastHistory); err != nil {
			return fmt.Errorf("get item history mark error: %w", err)
		}

		for _, id := range ids {
			// an item under one archived a moment ago is archived already
			var active bool
			if err := tx.QueryRowContext(ctx,
				`SELECT archived_at IS NULL FROM thunderdome.project_item WHERE id = $1`, id,
			).Scan(&active); err != nil {
				return fmt.Errorf("get item to archive error: %w", err)
			}
			if !active {
				continue
			}
			if err := archiveItem(ctx, tx, projectID, id, ""); err != nil {
				return err
			}
		}
		if len(ids) == 0 {
			return nil
		}

		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_history h SET source = $3
			FROM thunderdome.project_item i
			WHERE i.id = h.item_id AND i.project_id = $1 AND h.id > $2 AND h.field = $4 AND h.user_id IS NULL`,
			projectID, lastHistory, thunderdome.ItemHistorySourceAutomation, thunderdome.ItemHistoryArchived,
		)
		if err != nil {
			return fmt.Errorf("mark item history source error: %w", err)
		}
		count, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("count archived items error: %w", err)
		}
		archived = int(count)

		return nil
	})
	if err != nil {
		return 0, err
	}

	return archived, nil
}
