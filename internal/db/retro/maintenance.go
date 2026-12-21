package retro

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// oldRetros is what CleanRetros deletes and PreviewCleanRetros counts
const oldRetros = `thunderdome.retro WHERE updated_date < (NOW() - $1 * interval '1 day')`

// PreviewCleanRetros counts what CleanRetros would delete
func (d *Service) PreviewCleanRetros(ctx context.Context, daysOld int) (*thunderdome.CleanupPreview, error) {
	preview := &thunderdome.CleanupPreview{DaysOld: daysOld}

	if err := d.DB.QueryRowContext(ctx,
		`SELECT NOW() - $1 * interval '1 day', COUNT(*) FROM `+oldRetros,
		daysOld,
	).Scan(&preview.Cutoff, &preview.Count); err != nil {
		return nil, fmt.Errorf("preview clean retros query error: %w", err)
	}

	return preview, nil
}

// CleanRetros deletes retros older than {daysOld} days and returns how many
func (d *Service) CleanRetros(ctx context.Context, daysOld int) (int64, error) {
	res, err := d.DB.ExecContext(ctx, `DELETE FROM `+oldRetros, daysOld)
	if err != nil {
		return 0, fmt.Errorf("clean retros query error: %w", err)
	}

	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("clean retros rows affected error: %w", err)
	}

	return deleted, nil
}
