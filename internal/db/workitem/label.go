package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// projectCasing writes each label the way other items of the project already do, so that capitals don't split a label
func projectCasing(ctx context.Context, tx *sql.Tx, projectID string, itemID string, labels []string,
) ([]string, error) {
	result := make([]string, len(labels))
	for i, label := range labels {
		err := tx.QueryRowContext(ctx,
			`SELECT l.label FROM thunderdome.project_item i, unnest(i.labels) AS l(label)
			WHERE i.project_id = $1 AND i.id IS DISTINCT FROM NULLIF($2, '')::uuid AND lower(l.label) = lower($3)
			ORDER BY i.created_at, i.id LIMIT 1`,
			projectID, itemID, label,
		).Scan(&result[i])
		if errors.Is(err, sql.ErrNoRows) {
			result[i] = label
		} else if err != nil {
			return nil, fmt.Errorf("find label casing error: %w", err)
		}
	}

	return result, nil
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
