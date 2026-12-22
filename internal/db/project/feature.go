package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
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

// cycleWeeks gets how long the project's cycles are
func (s *Service) cycleWeeks(ctx context.Context, projectID string) (int, error) {
	weeks := thunderdome.DefaultCycleWeeks
	err := s.DB.QueryRowContext(ctx,
		`SELECT cycle_weeks FROM thunderdome.project_setting WHERE project_id = $1`, projectID).Scan(&weeks)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("get project cycle length error: %w", err)
	}

	return weeks, nil
}

// SetCycleSettings sets how the project runs its cycles
func (s *Service) SetCycleSettings(ctx context.Context, projectID string, settings thunderdome.CycleSettings) error {
	if !thunderdome.ValidCycleWeeks(settings.CycleWeeks) {
		return thunderdome.ErrCycleSettingsInvalid
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_setting (project_id, cycle_weeks) VALUES ($1, $2)
		ON CONFLICT (project_id) DO UPDATE SET cycle_weeks = EXCLUDED.cycle_weeks, updated_at = NOW()`,
		projectID, settings.CycleWeeks,
	); err != nil {
		return fmt.Errorf("set project cycle settings error: %w", err)
	}

	return nil
}
