package poker

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// oldGames is what PurgeOldGames deletes and PreviewPurgeOldGames counts
const oldGames = `thunderdome.poker WHERE last_active < (NOW() - $1 * interval '1 day')`

// PreviewPurgeOldGames counts what PurgeOldGames would delete
func (d *Service) PreviewPurgeOldGames(ctx context.Context, daysOld int) (*thunderdome.CleanupPreview, error) {
	preview := &thunderdome.CleanupPreview{DaysOld: daysOld}

	if err := d.DB.QueryRowContext(ctx,
		`SELECT NOW() - $1 * interval '1 day', COUNT(*) FROM `+oldGames,
		daysOld,
	).Scan(&preview.Cutoff, &preview.Count); err != nil {
		return nil, fmt.Errorf("preview clean poker games query error: %w", err)
	}

	return preview, nil
}

// PurgeOldGames deletes games older than {daysOld} days and returns how many
func (d *Service) PurgeOldGames(ctx context.Context, daysOld int) (int64, error) {
	res, err := d.DB.ExecContext(ctx, `DELETE FROM `+oldGames, daysOld)
	if err != nil {
		return 0, fmt.Errorf("clean poker games query error: %w", err)
	}

	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("clean poker games rows affected error: %w", err)
	}

	return deleted, nil
}
