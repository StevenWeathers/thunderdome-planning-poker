package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// releaseQuery selects releases with the progress of their active items. Story points are free text, only numbers are
// added up.
const releaseQuery = `SELECT r.id, r.project_id, r.name, r.description,
		COALESCE(to_char(r.start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(r.target_date, 'YYYY-MM-DD'), ''),
		r.released_at, r.created_at, r.updated_at,
		p.to_do, p.in_progress, p.done, p.points, p.done_points, p.unestimated
	FROM thunderdome.project_release r
	CROSS JOIN LATERAL (
		SELECT COUNT(*) FILTER (WHERE s.category = 'todo') AS to_do,
			COUNT(*) FILTER (WHERE s.category = 'in_progress') AS in_progress,
			COUNT(*) FILTER (WHERE s.category = 'done') AS done,
			COALESCE(SUM(v.points), 0)::float8 AS points,
			COALESCE(SUM(v.points) FILTER (WHERE s.category = 'done'), 0)::float8 AS done_points,
			COUNT(*) FILTER (WHERE v.points IS NULL) AS unestimated
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status s ON s.id = i.status_id
		CROSS JOIN LATERAL (
			SELECT CASE WHEN i.story_points ~ '^([0-9]+([.][0-9]+)?|[.][0-9]+)$' THEN i.story_points::numeric END
				AS points
		) v
		WHERE i.release_id = r.id AND i.archived_at IS NULL
	) p
	WHERE r.project_id = $1`

func scanRelease(row interface{ Scan(dest ...any) error }) (*thunderdome.Release, error) {
	r := &thunderdome.Release{}
	if err := row.Scan(&r.ID, &r.ProjectID, &r.Name, &r.Description, &r.StartDate, &r.TargetDate, &r.ReleasedAt,
		&r.CreatedAt, &r.UpdatedAt, &r.Progress.ToDo, &r.Progress.InProgress, &r.Progress.Done, &r.Progress.Points,
		&r.Progress.DonePoints, &r.Progress.Unestimated); err != nil {
		return nil, err
	}

	return r, nil
}

// ListReleases gets a project's releases: those upcoming by target date, then those released, newest first
func (s *Service) ListReleases(ctx context.Context, projectID string) ([]*thunderdome.Release, error) {
	rows, err := s.DB.QueryContext(ctx,
		releaseQuery+` ORDER BY r.released_at IS NOT NULL, r.released_at DESC, r.target_date NULLS LAST,
			LOWER(r.name)`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("list releases error: %w", err)
	}
	defer rows.Close()

	releases := make([]*thunderdome.Release, 0)
	for rows.Next() {
		release, err := scanRelease(rows)
		if err != nil {
			return nil, fmt.Errorf("scan release error: %w", err)
		}
		releases = append(releases, release)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list releases error: %w", err)
	}

	return releases, nil
}

// GetRelease gets one of a project's releases
func (s *Service) GetRelease(ctx context.Context, projectID string, releaseID string) (*thunderdome.Release, error) {
	release, err := scanRelease(s.DB.QueryRowContext(ctx, releaseQuery+` AND r.id = $2`, projectID, releaseID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrReleaseNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get release error: %w", err)
	}

	return release, nil
}

func releaseWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrReleaseExists
	}

	return fmt.Errorf("%s release error: %w", action, err)
}

// CreateRelease adds an upcoming release to a project. The input must be normalized.
func (s *Service) CreateRelease(ctx context.Context, projectID string, userID string,
	input thunderdome.ReleaseInput,
) (*thunderdome.Release, error) {
	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_release (project_id, name, description, start_date, target_date, created_by)
			VALUES ($1, $2, $3, NULLIF($4, '')::date, NULLIF($5, '')::date, $6) RETURNING id`,
			projectID, input.Name, input.Description, input.StartDate, input.TargetDate, userID,
		).Scan(&id); err != nil {
			return releaseWriteError("create", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetRelease(ctx, projectID, id)
}

// UpdateRelease replaces the values of a release. The input must be normalized.
func (s *Service) UpdateRelease(ctx context.Context, projectID string, releaseID string,
	input thunderdome.ReleaseInput,
) (*thunderdome.Release, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_release SET name = $3, description = $4, start_date = NULLIF($5, '')::date,
				target_date = NULLIF($6, '')::date, updated_at = NOW()
			WHERE project_id = $1 AND id = $2`,
			projectID, releaseID, input.Name, input.Description, input.StartDate, input.TargetDate,
		)
		if err != nil {
			return releaseWriteError("update", err)
		}
		if count, err := result.RowsAffected(); err != nil || count == 0 {
			return errors.Join(thunderdome.ErrReleaseNotFound, err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetRelease(ctx, projectID, releaseID)
}

// isReleased gets whether one of a project's releases is released
func isReleased(ctx context.Context, q querier, projectID string, releaseID string) (bool, error) {
	var released bool
	err := q.QueryRowContext(ctx,
		`SELECT released_at IS NOT NULL FROM thunderdome.project_release WHERE project_id = $1 AND id = $2`,
		projectID, releaseID,
	).Scan(&released)
	if errors.Is(err, sql.ErrNoRows) {
		return false, thunderdome.ErrReleaseNotFound
	}
	if err != nil {
		return false, fmt.Errorf("find release error: %w", err)
	}

	return released, nil
}

// checkRelease confirms an item can be put into the release: one of the project's that is still upcoming
func checkRelease(ctx context.Context, q querier, projectID string, releaseID string) error {
	released, err := isReleased(ctx, q, projectID, releaseID)
	if errors.Is(err, thunderdome.ErrReleaseNotFound) {
		return thunderdome.ErrReleaseInvalid
	}
	if err != nil {
		return err
	}
	if released {
		return thunderdome.ErrReleaseReleased
	}

	return nil
}

func queryIDs(ctx context.Context, tx *sql.Tx, query string, args ...any) ([]string, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list release items error: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan release item error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list release items error: %w", err)
	}

	return ids, nil
}

// moveToRelease puts items into a release, or into none when it is empty, recording it on each that changes
func moveToRelease(ctx context.Context, tx *sql.Tx, userID string, itemIDs []string, releaseID string) error {
	for _, itemID := range itemIDs {
		before, err := readItemState(ctx, tx, itemID)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET release_id = NULLIF($2, '')::uuid, updated_at = NOW()
			WHERE id = $1 AND release_id IS DISTINCT FROM NULLIF($2, '')::uuid`,
			itemID, releaseID,
		)
		if err != nil {
			return fmt.Errorf("set item release error: %w", err)
		}
		if count, err := result.RowsAffected(); err != nil || count == 0 {
			if err != nil {
				return fmt.Errorf("set item release error: %w", err)
			}
			continue
		}
		if err := recordChanges(ctx, tx, itemID, userID, before); err != nil {
			return err
		}
	}

	return nil
}

// SetItemsRelease puts active items into an upcoming release, or takes them out when it is empty. With
// includeChildren the items under each go too, other than any in a release of their own.
func (s *Service) SetItemsRelease(ctx context.Context, projectID string, userID string, itemIDs []string,
	releaseID string, includeChildren bool,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if releaseID != "" {
			if err := checkRelease(ctx, tx, projectID, releaseID); err != nil {
				return err
			}
		}

		var changing []string
		for _, itemID := range itemIDs {
			if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
				return err
			}
			changing = append(changing, itemID)
			if !includeChildren {
				continue
			}
			// those under it that are in no release, or in the one it is leaving
			children, err := queryIDs(ctx, tx,
				`WITH RECURSIVE root AS (
					SELECT id, release_id FROM thunderdome.project_item WHERE id = $1
				), tree AS (
					SELECT id FROM root
					UNION SELECT child.id FROM thunderdome.project_item child
						JOIN tree ON child.parent_id = tree.id
						CROSS JOIN root
						WHERE child.archived_at IS NULL
							AND (child.release_id IS NULL OR child.release_id = root.release_id)
				)
				SELECT id FROM tree WHERE id <> $1`,
				itemID,
			)
			if err != nil {
				return err
			}
			changing = append(changing, children...)
		}

		// worked out before anything moves, as what an item is leaving decides what goes with it
		return moveToRelease(ctx, tx, userID, changing, releaseID)
	})
}

// DeleteRelease removes a release, its items stay
func (s *Service) DeleteRelease(ctx context.Context, projectID string, releaseID string, userID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := isReleased(ctx, tx, projectID, releaseID); err != nil {
			return err
		}
		ids, err := queryIDs(ctx, tx, `SELECT id FROM thunderdome.project_item WHERE release_id = $1`, releaseID)
		if err != nil {
			return err
		}
		if err := moveToRelease(ctx, tx, userID, ids, ""); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_release WHERE id = $1`, releaseID,
		); err != nil {
			return fmt.Errorf("delete release error: %w", err)
		}

		return nil
	})
}

// ShipRelease marks a release released. Its unfinished active items are moved to another upcoming release, taken out,
// or kept in it.
func (s *Service) ShipRelease(ctx context.Context, projectID string, releaseID string, userID string,
	unfinished string, targetID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		released, err := isReleased(ctx, tx, projectID, releaseID)
		if err != nil {
			return err
		}
		if released {
			return thunderdome.ErrReleaseReleased
		}

		switch unfinished {
		case thunderdome.ReleaseUnfinishedKeep:
		case thunderdome.ReleaseUnfinishedMove, thunderdome.ReleaseUnfinishedRemove:
			if unfinished == thunderdome.ReleaseUnfinishedRemove {
				targetID = ""
			} else {
				if targetID == "" || targetID == releaseID {
					return thunderdome.ErrReleaseInvalid
				}
				if err := checkRelease(ctx, tx, projectID, targetID); err != nil {
					return err
				}
			}
			ids, err := queryIDs(ctx, tx,
				`SELECT i.id FROM thunderdome.project_item i
				JOIN thunderdome.item_status s ON s.id = i.status_id
				WHERE i.release_id = $1 AND i.archived_at IS NULL AND s.category <> $2`,
				releaseID, thunderdome.ItemCategoryDone,
			)
			if err != nil {
				return err
			}
			if err := moveToRelease(ctx, tx, userID, ids, targetID); err != nil {
				return err
			}
		default:
			return thunderdome.ErrReleaseInvalid
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_release SET released_at = NOW(), updated_at = NOW() WHERE id = $1`, releaseID,
		); err != nil {
			return fmt.Errorf("release error: %w", err)
		}

		return nil
	})
}

// ReopenRelease makes a release upcoming again
func (s *Service) ReopenRelease(ctx context.Context, projectID string, releaseID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := isReleased(ctx, tx, projectID, releaseID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_release SET released_at = NULL, updated_at = NOW()
			WHERE id = $1 AND released_at IS NOT NULL`,
			releaseID,
		); err != nil {
			return fmt.Errorf("reopen release error: %w", err)
		}

		return nil
	})
}
