package user

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// oldGuests is what CleanGuests deletes and PreviewCleanGuests counts
const oldGuests = `thunderdome.users u WHERE u.last_active < (NOW() - $1 * interval '1 day') AND u.type = 'GUEST'
	AND NOT EXISTS (SELECT 1 FROM thunderdome.subscription s WHERE s.user_id = u.id)`

// PreviewCleanGuests counts what CleanGuests would delete
func (d *Service) PreviewCleanGuests(ctx context.Context, daysOld int) (*thunderdome.CleanupPreview, error) {
	preview := &thunderdome.CleanupPreview{DaysOld: daysOld}

	if err := d.DB.QueryRowContext(ctx,
		`SELECT NOW() - $1 * interval '1 day', COUNT(*) FROM `+oldGuests,
		daysOld,
	).Scan(&preview.Cutoff, &preview.Count); err != nil {
		return nil, fmt.Errorf("preview clean guests query error: %w", err)
	}

	return preview, nil
}

// CleanGuests deletes guest users older than {daysOld} days and returns how many
// Those who own a subscription from before guests were refused are kept, deleting them would delete it too.
func (d *Service) CleanGuests(ctx context.Context, daysOld int) (int64, error) {
	res, err := d.DB.ExecContext(ctx, `DELETE FROM `+oldGuests, daysOld)
	if err != nil {
		return 0, fmt.Errorf("clean guests query error: %w", err)
	}

	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("clean guests rows affected error: %w", err)
	}

	return deleted, nil
}
