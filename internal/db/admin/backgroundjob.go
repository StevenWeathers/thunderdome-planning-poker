package admin

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// JobStarted records that a run of a background job began
func (d *Service) JobStarted(ctx context.Context, name string) error {
	if _, err := d.DB.ExecContext(ctx, `
		INSERT INTO thunderdome.background_job (name, last_started_at) VALUES ($1, NOW())
		ON CONFLICT (name) DO UPDATE SET last_started_at = NOW()`, name); err != nil {
		return fmt.Errorf("record job start: %w", err)
	}

	return nil
}

// JobFinished records that a run of a background job ended. A run that worked leaves the last error there was.
func (d *Service) JobFinished(ctx context.Context, name string, errText string) error {
	if _, err := d.DB.ExecContext(ctx, `
		INSERT INTO thunderdome.background_job AS j (name, last_finished_at, last_error, last_error_at)
		VALUES ($1, NOW(), $2, CASE WHEN $2 <> '' THEN NOW() END)
		ON CONFLICT (name) DO UPDATE SET
			last_finished_at = NOW(),
			last_error = CASE WHEN $2 <> '' THEN EXCLUDED.last_error ELSE j.last_error END,
			last_error_at = COALESCE(EXCLUDED.last_error_at, j.last_error_at)`, name, errText); err != nil {
		return fmt.Errorf("record job finish: %w", err)
	}

	return nil
}

// JobRuns lists the latest run of each background job that has run
func (d *Service) JobRuns(ctx context.Context) ([]*thunderdome.JobRun, error) {
	rows, err := d.DB.QueryContext(ctx, `
		SELECT name, last_started_at, last_finished_at, last_error, last_error_at
		FROM thunderdome.background_job ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list job runs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	runs := make([]*thunderdome.JobRun, 0)
	for rows.Next() {
		run := &thunderdome.JobRun{}
		if err := rows.Scan(&run.Name, &run.LastStartedAt, &run.LastFinishedAt, &run.LastError, &run.LastErrorAt); err != nil {
			return nil, fmt.Errorf("list job runs: %w", err)
		}
		runs = append(runs, run)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list job runs: %w", err)
	}

	return runs, nil
}
