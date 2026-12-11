package project

import (
	"context"
	"fmt"
)

// disabledFeatures lists the features the project has turned off
func (s *Service) disabledFeatures(ctx context.Context, projectID string) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT feature FROM thunderdome.project_disabled_feature WHERE project_id = $1 ORDER BY feature`, projectID)
	if err != nil {
		return nil, fmt.Errorf("get project features error: %w", err)
	}
	defer rows.Close()

	disabled := make([]string, 0)
	for rows.Next() {
		var feature string
		if err := rows.Scan(&feature); err != nil {
			return nil, fmt.Errorf("get project features scan error: %w", err)
		}
		disabled = append(disabled, feature)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get project features error: %w", err)
	}

	return disabled, nil
}

// SetProjectFeatures replaces which features the project has turned off
func (s *Service) SetProjectFeatures(ctx context.Context, projectID string, disabled []string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set project features begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// holding the project keeps two saves from mixing their lists
	if _, err := tx.ExecContext(ctx,
		`SELECT 1 FROM thunderdome.project WHERE id = $1 FOR UPDATE`, projectID); err != nil {
		return fmt.Errorf("set project features lock error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1`, projectID); err != nil {
		return fmt.Errorf("set project features clear error: %w", err)
	}
	for _, feature := range disabled {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, $2)`,
			projectID, feature); err != nil {
			return fmt.Errorf("set project features error: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set project features commit error: %w", err)
	}

	return nil
}
