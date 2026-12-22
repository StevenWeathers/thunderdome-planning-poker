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

// cycleSettings gets how long the project's cycles and the cooldowns after them are
func (s *Service) cycleSettings(ctx context.Context, projectID string) (cycleWeeks int, cooldownWeeks int, err error) {
	cycleWeeks, cooldownWeeks = thunderdome.DefaultCycleWeeks, thunderdome.DefaultCooldownWeeks
	err = s.DB.QueryRowContext(ctx,
		`SELECT cycle_weeks, cooldown_weeks FROM thunderdome.project_setting WHERE project_id = $1`, projectID,
	).Scan(&cycleWeeks, &cooldownWeeks)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, 0, fmt.Errorf("get project cycle settings error: %w", err)
	}

	return cycleWeeks, cooldownWeeks, nil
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

// SetCooldownSettings sets the gap the project leaves after each sprint
func (s *Service) SetCooldownSettings(ctx context.Context, projectID string, settings thunderdome.CooldownSettings) error {
	if !thunderdome.ValidCooldownWeeks(settings.CooldownWeeks) {
		return thunderdome.ErrCooldownSettingsInvalid
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_setting (project_id, cooldown_weeks) VALUES ($1, $2)
		ON CONFLICT (project_id) DO UPDATE SET cooldown_weeks = EXCLUDED.cooldown_weeks, updated_at = NOW()`,
		projectID, settings.CooldownWeeks,
	); err != nil {
		return fmt.Errorf("set project cooldown settings error: %w", err)
	}

	return nil
}
