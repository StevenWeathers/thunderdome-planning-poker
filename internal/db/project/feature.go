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

// sprintLengths are how long a project's sprints, cycles and cooldowns are, in weeks
type sprintLengths struct {
	sprint, cycle, cooldown int
}

// sprintLengths gets how long the project's sprints, cycles and the cooldowns after them are
func (s *Service) sprintLengths(ctx context.Context, projectID string) (sprintLengths, error) {
	lengths := sprintLengths{
		sprint:   thunderdome.DefaultSprintWeeks,
		cycle:    thunderdome.DefaultCycleWeeks,
		cooldown: thunderdome.DefaultCooldownWeeks,
	}
	err := s.DB.QueryRowContext(ctx,
		`SELECT sprint_weeks, cycle_weeks, cooldown_weeks FROM thunderdome.project_setting WHERE project_id = $1`,
		projectID,
	).Scan(&lengths.sprint, &lengths.cycle, &lengths.cooldown)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return sprintLengths{}, fmt.Errorf("get project sprint lengths error: %w", err)
	}

	return lengths, nil
}

// SetSprintSettings sets how the project runs its sprints
func (s *Service) SetSprintSettings(ctx context.Context, projectID string, settings thunderdome.SprintSettings) error {
	if !thunderdome.ValidSprintWeeks(settings.SprintWeeks) {
		return thunderdome.ErrSprintSettingsInvalid
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_setting (project_id, sprint_weeks) VALUES ($1, $2)
		ON CONFLICT (project_id) DO UPDATE SET sprint_weeks = EXCLUDED.sprint_weeks, updated_at = NOW()`,
		projectID, settings.SprintWeeks,
	); err != nil {
		return fmt.Errorf("set project sprint settings error: %w", err)
	}

	return nil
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

// appetiteSettings gets how long the appetites of the project's pitches are
func (s *Service) appetiteSettings(ctx context.Context, projectID string) (thunderdome.AppetiteSettings, error) {
	settings := thunderdome.AppetiteSettings{
		BigAppetiteWeeks:   thunderdome.DefaultBigAppetiteWeeks,
		SmallAppetiteWeeks: thunderdome.DefaultSmallAppetiteWeeks,
	}
	err := s.DB.QueryRowContext(ctx,
		`SELECT big_appetite_weeks, small_appetite_weeks FROM thunderdome.project_setting WHERE project_id = $1`,
		projectID,
	).Scan(&settings.BigAppetiteWeeks, &settings.SmallAppetiteWeeks)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return settings, fmt.Errorf("get project appetite settings error: %w", err)
	}

	return settings, nil
}

// SetAppetiteSettings sets how long the appetites of the project's pitches are, answering with both
func (s *Service) SetAppetiteSettings(ctx context.Context, projectID string, settings thunderdome.AppetiteSettings,
) (thunderdome.AppetiteSettings, error) {
	if !settings.Valid() {
		return settings, thunderdome.ErrAppetiteSettingsInvalid
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_setting AS p (project_id, big_appetite_weeks, small_appetite_weeks)
		VALUES ($1, COALESCE(NULLIF($2::int, 0), $4::int), COALESCE(NULLIF($3::int, 0), $5::int))
		ON CONFLICT (project_id) DO UPDATE SET
			big_appetite_weeks = COALESCE(NULLIF($2::int, 0), p.big_appetite_weeks),
			small_appetite_weeks = COALESCE(NULLIF($3::int, 0), p.small_appetite_weeks), updated_at = NOW()`,
		projectID, settings.BigAppetiteWeeks, settings.SmallAppetiteWeeks,
		thunderdome.DefaultBigAppetiteWeeks, thunderdome.DefaultSmallAppetiteWeeks,
	); err != nil {
		return settings, fmt.Errorf("set project appetite settings error: %w", err)
	}

	return s.appetiteSettings(ctx, projectID)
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
