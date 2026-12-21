package storyboard

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// oldStoryboards is what CleanStoryboards deletes and PreviewCleanStoryboards counts
const oldStoryboards = `thunderdome.storyboard WHERE updated_date < (NOW() - $1 * interval '1 day')`

// PreviewCleanStoryboards counts what CleanStoryboards would delete
func (d *Service) PreviewCleanStoryboards(ctx context.Context, daysOld int) (*thunderdome.CleanupPreview, error) {
	preview := &thunderdome.CleanupPreview{DaysOld: daysOld}

	if err := d.DB.QueryRowContext(ctx,
		`SELECT NOW() - $1 * interval '1 day', COUNT(*) FROM `+oldStoryboards,
		daysOld,
	).Scan(&preview.Cutoff, &preview.Count); err != nil {
		return nil, fmt.Errorf("preview clean storyboards query error: %w", err)
	}

	return preview, nil
}

// CleanStoryboards deletes storyboards older than {daysOld} days and returns how many
func (d *Service) CleanStoryboards(ctx context.Context, daysOld int) (int64, error) {
	res, err := d.DB.ExecContext(ctx, `DELETE FROM `+oldStoryboards, daysOld)
	if err != nil {
		return 0, fmt.Errorf("clean storyboards query error: %w", err)
	}

	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("clean storyboards rows affected error: %w", err)
	}

	return deleted, nil
}
