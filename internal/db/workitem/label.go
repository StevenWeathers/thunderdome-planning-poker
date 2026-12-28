package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// managedLabels writes each label the way the project's managed label of that name is, making one with the default
// color for a name the project doesn't have yet, so that typing a label on an item keeps working
func managedLabels(ctx context.Context, tx *sql.Tx, projectID string, labels []string) ([]string, error) {
	result := make([]string, len(labels))
	for i, label := range labels {
		name, err := managedLabel(ctx, tx, projectID, label)
		if err != nil {
			return nil, err
		}
		result[i] = name
	}

	return result, nil
}

func managedLabel(ctx context.Context, tx *sql.Tx, projectID string, label string) (string, error) {
	const find = `SELECT name FROM thunderdome.project_label WHERE project_id = $1 AND lower(name) = lower($2)`

	var name string
	err := tx.QueryRowContext(ctx, find, projectID, label).Scan(&name)
	if err == nil {
		return name, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("find managed label error: %w", err)
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_label WHERE project_id = $1`, projectID,
	).Scan(&count); err != nil {
		return "", fmt.Errorf("count managed labels error: %w", err)
	}
	if count >= thunderdome.ProjectLabelsMax {
		return "", thunderdome.ErrProjectLabelLimitReached
	}

	// a label made at the same moment by another request is the one found after
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_label (project_id, name) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		projectID, label,
	); err != nil {
		return "", fmt.Errorf("create managed label error: %w", err)
	}
	if err := tx.QueryRowContext(ctx, find, projectID, label).Scan(&name); err != nil {
		return "", fmt.Errorf("find managed label error: %w", err)
	}

	return name, nil
}

// ListItemLabels gets the labels the project's active items use
func (s *Service) ListItemLabels(ctx context.Context, projectID string) ([]string, error) {
	labels := make([]string, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT label FROM (
			SELECT DISTINCT ON (lower(l.label)) l.label
			FROM thunderdome.project_item i, unnest(i.labels) AS l(label)
			WHERE i.project_id = $1 AND i.archived_at IS NULL
			ORDER BY lower(l.label), i.created_at, i.id
		) used ORDER BY lower(label)`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("list item labels error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var label string
		if err := rows.Scan(&label); err != nil {
			return nil, fmt.Errorf("scan item label error: %w", err)
		}
		labels = append(labels, label)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item labels error: %w", err)
	}

	return labels, nil
}

const projectLabelColumns = `l.id, l.name, l.color, l.created_at`

// ListProjectLabels gets the managed labels of a project by name, with how many items have each
func (s *Service) ListProjectLabels(ctx context.Context, projectID string) ([]*thunderdome.ProjectLabel, error) {
	labels := make([]*thunderdome.ProjectLabel, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+projectLabelColumns+`, COALESCE(used.item_count, 0)
		FROM thunderdome.project_label l
		LEFT JOIN (
			SELECT lower(u.label) AS label, COUNT(DISTINCT i.id) AS item_count
			FROM thunderdome.project_item i, unnest(i.labels) AS u(label)
			WHERE i.project_id = $1
			GROUP BY lower(u.label)
		) used ON used.label = lower(l.name)
		WHERE l.project_id = $1
		ORDER BY lower(l.name), l.id`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("list project labels error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		label := &thunderdome.ProjectLabel{}
		if err := rows.Scan(&label.ID, &label.Name, &label.Color, &label.CreatedAt, &label.ItemCount); err != nil {
			return nil, fmt.Errorf("scan project label error: %w", err)
		}
		labels = append(labels, label)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list project labels error: %w", err)
	}

	return labels, nil
}

func labelWriteError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrProjectLabelNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrProjectLabelExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// getProjectLabel reads a managed label of the project
func getProjectLabel(ctx context.Context, q querier, projectID string, labelID string) (*thunderdome.ProjectLabel, error) {
	label := &thunderdome.ProjectLabel{}
	err := q.QueryRowContext(ctx,
		`SELECT `+projectLabelColumns+` FROM thunderdome.project_label l WHERE l.project_id = $1 AND l.id = $2`,
		projectID, labelID,
	).Scan(&label.ID, &label.Name, &label.Color, &label.CreatedAt)
	if err != nil {
		return nil, labelWriteError("get project label", err)
	}

	return label, nil
}

// CreateProjectLabel adds a managed label to a project
func (s *Service) CreateProjectLabel(ctx context.Context, projectID string, input thunderdome.ProjectLabelInput,
) (*thunderdome.ProjectLabel, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	var created *thunderdome.ProjectLabel
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_label WHERE project_id = $1`, projectID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count project labels error: %w", err)
		}
		if count >= thunderdome.ProjectLabelsMax {
			return thunderdome.ErrProjectLabelLimitReached
		}

		label := &thunderdome.ProjectLabel{}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_label (project_id, name, color) VALUES ($1, $2, $3)
			RETURNING id, name, color, created_at`,
			projectID, input.Name, input.Color,
		).Scan(&label.ID, &label.Name, &label.Color, &label.CreatedAt); err != nil {
			return labelWriteError("create project label", err)
		}
		created = label

		return nil
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

// UpdateProjectLabel changes the name and color of a managed label, giving the new name to the items that have it
func (s *Service) UpdateProjectLabel(ctx context.Context, projectID string, labelID string, userID string,
	input thunderdome.ProjectLabelInput,
) (*thunderdome.ProjectLabel, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		stored, err := getProjectLabel(ctx, tx, projectID, labelID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_label SET name = $3, color = $4, updated_at = NOW()
			WHERE project_id = $1 AND id = $2`,
			projectID, labelID, input.Name, input.Color,
		); err != nil {
			return labelWriteError("update project label", err)
		}
		if stored.Name == input.Name {
			return nil
		}

		return relabelItems(ctx, tx, projectID, userID, []string{stored.Name}, input.Name)
	})
	if err != nil {
		return nil, err
	}

	labels, err := s.ListProjectLabels(ctx, projectID)
	if err != nil {
		return nil, err
	}
	for _, label := range labels {
		if label.ID == labelID {
			return label, nil
		}
	}

	return nil, thunderdome.ErrProjectLabelNotFound
}

// DeleteProjectLabel removes a managed label from the project and from the items that have it
func (s *Service) DeleteProjectLabel(ctx context.Context, projectID string, labelID string, userID string) error {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		stored, err := getProjectLabel(ctx, tx, projectID, labelID)
		if err != nil {
			return err
		}
		if err := relabelItems(ctx, tx, projectID, userID, []string{stored.Name}, ""); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_label WHERE project_id = $1 AND id = $2`, projectID, labelID,
		); err != nil {
			return fmt.Errorf("delete project label error: %w", err)
		}

		return nil
	})

	return err
}

// MergeProjectLabels moves the items of the source labels to the target label and removes the sources, an item that
// had several of them keeping the target once
func (s *Service) MergeProjectLabels(ctx context.Context, projectID string, targetID string, sourceIDs []string,
	userID string,
) (*thunderdome.ProjectLabel, error) {
	sourceIDs = slices.Compact(slices.Sorted(slices.Values(sourceIDs)))
	if len(sourceIDs) == 0 || slices.Contains(sourceIDs, targetID) {
		return nil, thunderdome.ErrProjectLabelInvalid
	}

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		target, err := getProjectLabel(ctx, tx, projectID, targetID)
		if err != nil {
			return err
		}
		names := make([]string, 0, len(sourceIDs))
		for _, id := range sourceIDs {
			source, err := getProjectLabel(ctx, tx, projectID, id)
			if err != nil {
				return err
			}
			names = append(names, source.Name)
		}

		if err := relabelItems(ctx, tx, projectID, userID, names, target.Name); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_label WHERE project_id = $1 AND id = ANY($2::text[]::uuid[])`,
			projectID, sourceIDs,
		); err != nil {
			return fmt.Errorf("delete merged project labels error: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	labels, err := s.ListProjectLabels(ctx, projectID)
	if err != nil {
		return nil, err
	}
	for _, label := range labels {
		if label.ID == targetID {
			return label, nil
		}
	}

	return nil, thunderdome.ErrProjectLabelNotFound
}

// relabelItems changes the labels of the project's items, archived ones included, from any of the names to the one
// given, or takes them off when it is empty. Each item keeps the place of the first label it had, has the new one
// once, and has the change recorded in its history as made by the user.
func relabelItems(ctx context.Context, tx *sql.Tx, projectID string, userID string, from []string, to string) error {
	lowered := make([]string, len(from))
	for i, name := range from {
		lowered[i] = strings.ToLower(name)
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT i.id FROM thunderdome.project_item i
		WHERE i.project_id = $1 AND EXISTS (SELECT 1 FROM unnest(i.labels) AS l(label) WHERE lower(l.label) = ANY($2::text[]))
		ORDER BY i.id`,
		projectID, lowered,
	)
	if err != nil {
		return fmt.Errorf("list items to relabel error: %w", err)
	}
	var itemIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan item to relabel error: %w", err)
		}
		itemIDs = append(itemIDs, id)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return fmt.Errorf("list items to relabel error: %w", err)
	}

	for _, itemID := range itemIDs {
		stored, err := labelsOf(ctx, tx, itemID)
		if err != nil {
			return err
		}
		labels := relabelled(stored, lowered, to)

		before, err := readItemState(ctx, tx, itemID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET labels = $2::text[], updated_at = NOW() WHERE id = $1`,
			itemID, labels,
		); err != nil {
			return fmt.Errorf("relabel item error: %w", err)
		}
		if err := recordChanges(ctx, tx, itemID, userID, before); err != nil {
			return err
		}
	}

	return relabelTestCases(ctx, tx, projectID, lowered, to)
}

// relabelled is a list of labels with any of the lowered names changed to another, or taken off when that is empty.
// The new one keeps the place of the first it replaces and is there once.
func relabelled(stored []string, lowered []string, to string) []string {
	labels := make([]string, 0, len(stored))
	for _, label := range stored {
		if slices.Contains(lowered, strings.ToLower(label)) {
			if to == "" || slices.ContainsFunc(labels, func(kept string) bool { return strings.EqualFold(kept, to) }) {
				continue
			}
			label = to
		}
		labels = append(labels, label)
	}

	return labels
}

// relabelTestCases is relabelItems for the project's test cases, which hold label names the same way
func relabelTestCases(ctx context.Context, tx *sql.Tx, projectID string, lowered []string, to string) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT c.id, array_to_json(c.labels) FROM thunderdome.test_case c
		WHERE c.project_id = $1 AND EXISTS (SELECT 1 FROM unnest(c.labels) AS l(label) WHERE lower(l.label) = ANY($2::text[]))`,
		projectID, lowered,
	)
	if err != nil {
		return fmt.Errorf("list test cases to relabel error: %w", err)
	}
	defer rows.Close()

	stored := map[string][]string{}
	for rows.Next() {
		var id, list string
		if err := rows.Scan(&id, &list); err != nil {
			return fmt.Errorf("scan test case to relabel error: %w", err)
		}
		var labels []string
		if err := json.Unmarshal([]byte(list), &labels); err != nil {
			return fmt.Errorf("read test case labels error: %w", err)
		}
		stored[id] = labels
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list test cases to relabel error: %w", err)
	}

	for id, labels := range stored {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.test_case SET labels = $2::text[], updated_at = NOW() WHERE id = $1`,
			id, relabelled(labels, lowered, to),
		); err != nil {
			return fmt.Errorf("relabel test case error: %w", err)
		}
	}

	return nil
}
