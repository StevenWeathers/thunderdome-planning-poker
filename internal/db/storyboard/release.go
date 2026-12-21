package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// nullIfEmpty gives the NULL a database stores for an empty string
func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}

	return value
}

// GetStoryboardReleases gets the releases of a storyboard in order
func (d *Service) GetStoryboardReleases(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardRelease, error) {
	releases := make([]*thunderdome.StoryboardRelease, 0)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT id, name, description, COALESCE(to_char(target_date, 'YYYY-MM-DD'), ''), display_order
		FROM thunderdome.storyboard_release
		WHERE storyboard_id = $1
		ORDER BY display_order;`,
		storyboardID,
	)
	if err != nil {
		return nil, fmt.Errorf("get storyboard releases error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		release := &thunderdome.StoryboardRelease{}
		if err := rows.Scan(&release.ID, &release.Name, &release.Description, &release.TargetDate, &release.SortOrder); err != nil {
			return nil, fmt.Errorf("scan storyboard release error: %w", err)
		}
		releases = append(releases, release)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard releases error: %w", err)
	}

	return releases, nil
}

// CreateStoryboardRelease adds a release after the last one of a storyboard
func (d *Service) CreateStoryboardRelease(ctx context.Context, storyboardID string, userID string, name string, description string, targetDate string) (*thunderdome.StoryboardRelease, error) {
	name, description, targetDate, err := thunderdome.NormalizeStoryboardRelease(name, description, targetDate)
	if err != nil {
		return nil, err
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create storyboard release error: %w", err)
	}
	defer tx.Rollback()

	var last sql.NullString
	if err := tx.QueryRowContext(ctx,
		`SELECT MAX(display_order) FROM thunderdome.storyboard_release WHERE storyboard_id = $1;`, storyboardID,
	).Scan(&last); err != nil {
		return nil, fmt.Errorf("get last storyboard release error: %w", err)
	}
	displayOrder, err := fracdex.KeyBetween(last.String, "")
	if err != nil {
		return nil, fmt.Errorf("create storyboard release order error: %w", err)
	}

	release := &thunderdome.StoryboardRelease{Name: name, Description: description, TargetDate: targetDate, SortOrder: displayOrder}
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_release (storyboard_id, name, description, target_date, display_order)
		VALUES ($1, $2, $3, $4::date, $5) RETURNING id;`,
		storyboardID, name, description, nullIfEmpty(targetDate), displayOrder,
	).Scan(&release.ID); err != nil {
		return nil, fmt.Errorf("create storyboard release error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create storyboard release error: %w", err)
	}

	return release, nil
}

// ReviseStoryboardRelease updates the name, description and target date of a release
func (d *Service) ReviseStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string, name string, description string, targetDate string) ([]*thunderdome.StoryboardRelease, error) {
	name, description, targetDate, err := thunderdome.NormalizeStoryboardRelease(name, description, targetDate)
	if err != nil {
		return nil, err
	}

	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_release
		SET name = $3, description = $4, target_date = $5::date, updated_date = NOW()
		WHERE id = $1 AND storyboard_id = $2;`,
		releaseID, storyboardID, name, description, nullIfEmpty(targetDate),
	)
	if err := requireRelease(result, err, "update"); err != nil {
		return nil, err
	}

	return d.GetStoryboardReleases(ctx, storyboardID)
}

// DeleteStoryboardRelease removes a release, which returns its stories to unscheduled
func (d *Service) DeleteStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string) ([]*thunderdome.StoryboardRelease, []*thunderdome.StoryboardGoal, error) {
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_release WHERE id = $1 AND storyboard_id = $2;`, releaseID, storyboardID,
	)
	if err := requireRelease(result, err, "delete"); err != nil {
		return nil, nil, err
	}

	releases, err := d.GetStoryboardReleases(ctx, storyboardID)
	if err != nil {
		return nil, nil, err
	}

	return releases, d.GetStoryboardGoals(storyboardID), nil
}

// MoveStoryboardRelease repositions a release, an empty placeBeforeID moves it to the end
func (d *Service) MoveStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string, placeBeforeID string) ([]*thunderdome.StoryboardRelease, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("move storyboard release error: %w", err)
	}
	defer tx.Rollback()

	var before, after sql.NullString
	if placeBeforeID == "" {
		if err := tx.QueryRowContext(ctx,
			`SELECT MAX(display_order) FROM thunderdome.storyboard_release WHERE storyboard_id = $1 AND id != $2;`,
			storyboardID, releaseID,
		).Scan(&before); err != nil {
			return nil, fmt.Errorf("get last storyboard release error: %w", err)
		}
	} else {
		if err := tx.QueryRowContext(ctx,
			`SELECT
				next.display_order,
				(SELECT display_order FROM thunderdome.storyboard_release
					WHERE storyboard_id = $1 AND id != $3 AND display_order < next.display_order
					ORDER BY display_order DESC LIMIT 1)
			FROM thunderdome.storyboard_release next
			WHERE next.storyboard_id = $1 AND next.id = $2;`,
			storyboardID, placeBeforeID, releaseID,
		).Scan(&after, &before); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, thunderdome.ErrStoryboardReleaseNotFound
			}
			return nil, fmt.Errorf("get storyboard release order error: %w", err)
		}
	}

	displayOrder, err := fracdex.KeyBetween(before.String, after.String)
	if err != nil {
		return nil, fmt.Errorf("move storyboard release order error: %w", err)
	}

	result, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_release SET display_order = $1, updated_date = NOW()
		WHERE id = $2 AND storyboard_id = $3;`,
		displayOrder, releaseID, storyboardID,
	)
	if err := requireRelease(result, err, "move"); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("move storyboard release error: %w", err)
	}

	return d.GetStoryboardReleases(ctx, storyboardID)
}

// AssignStoryRelease schedules a story into a release of its storyboard, an empty releaseID unschedules it
func (d *Service) AssignStoryRelease(ctx context.Context, storyboardID string, userID string, storyID string, releaseID string) ([]*thunderdome.StoryboardGoal, error) {
	if err := d.checkRelease(ctx, storyboardID, releaseID); err != nil {
		return nil, err
	}

	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story SET release_id = $3::uuid, updated_date = NOW()
		WHERE id = $1 AND storyboard_id = $2;`,
		storyID, storyboardID, nullIfEmpty(releaseID),
	); err != nil {
		return nil, fmt.Errorf("assign story release error: %w", err)
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// checkRelease fails when a story is to be scheduled into a release that isn't the storyboard's
func (d *Service) checkRelease(ctx context.Context, storyboardID string, releaseID string) error {
	if releaseID == "" {
		return nil
	}
	var found bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_release WHERE id = $1 AND storyboard_id = $2);`,
		releaseID, storyboardID,
	).Scan(&found); err != nil {
		return fmt.Errorf("get storyboard release error: %w", err)
	}
	if !found {
		return thunderdome.ErrStoryboardReleaseNotFound
	}

	return nil
}

// requireRelease fails when a release write errored or matched no release of the storyboard
func requireRelease(result sql.Result, execErr error, action string) error {
	if execErr != nil {
		return fmt.Errorf("%s storyboard release error: %w", action, execErr)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s storyboard release rows affected error: %w", action, err)
	}
	if rows == 0 {
		return thunderdome.ErrStoryboardReleaseNotFound
	}

	return nil
}
