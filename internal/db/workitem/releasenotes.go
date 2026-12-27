package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/feedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetReleaseNotes gets the notes of one of a project's releases, with its name as the title when none are written
func (s *Service) GetReleaseNotes(ctx context.Context, projectID string, releaseID string,
) (*thunderdome.ReleaseNotes, error) {
	notes := &thunderdome.ReleaseNotes{ReleaseID: releaseID}
	err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(n.title, r.name), COALESCE(n.body, ''), COALESCE(n.version, 0), n.published_at, n.updated_at,
			COALESCE((SELECT f.slug FROM thunderdome.feedback_portal f
				WHERE f.project_id = r.project_id AND `+feedback.ReleaseNotesPortal+`), '')
		FROM thunderdome.project_release r
		LEFT JOIN thunderdome.project_release_notes n ON n.release_id = r.id
		WHERE r.project_id = $1 AND r.id = $2`,
		projectID, releaseID,
	).Scan(&notes.Title, &notes.Body, &notes.Version, &notes.PublishedAt, &notes.UpdatedAt, &notes.PortalSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrReleaseNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get release notes error: %w", err)
	}

	return notes, nil
}

// SaveReleaseNotes writes a release's notes, unless they were saved since the version the input names. The input must
// be normalized.
func (s *Service) SaveReleaseNotes(ctx context.Context, projectID string, releaseID string, userID string,
	input thunderdome.ReleaseNotesInput,
) (*thunderdome.ReleaseNotes, error) {
	body := s.HTMLSanitizerPolicy.Sanitize(input.Body)

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := isReleased(ctx, tx, projectID, releaseID); err != nil {
			return err
		}
		query := `UPDATE thunderdome.project_release_notes
			SET title = $3, body = $4, updated_by = $5, updated_at = NOW(), version = version + 1
			WHERE project_id = $1 AND release_id = $2 AND version = $6`
		args := []any{projectID, releaseID, input.Title, body, userID, input.Version}
		if input.Version == 0 {
			query = `INSERT INTO thunderdome.project_release_notes
					(project_id, release_id, title, body, created_by, updated_by)
				VALUES ($1, $2, $3, $4, $5, $5) ON CONFLICT (release_id) DO NOTHING`
			args = args[:5]
		}
		result, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("save release notes error: %w", err)
		}
		if count, err := result.RowsAffected(); err != nil || count == 0 {
			return errors.Join(thunderdome.ErrReleaseNotesChanged, err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetReleaseNotes(ctx, projectID, releaseID)
}

// publishReleaseNotes makes the notes of a released release public, which needs a portal to show them. The HTTP layer
// also asks that the project is subscribed.
func publishReleaseNotes(ctx context.Context, tx *sql.Tx, projectID string, releaseID string, userID string) error {
	released, err := isReleased(ctx, tx, projectID, releaseID)
	if err != nil {
		return err
	}
	var written, first, portal bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project_release_notes WHERE project_id = $1 AND release_id = $2),
			EXISTS (SELECT 1 FROM thunderdome.project_release_notes
				WHERE project_id = $1 AND release_id = $2 AND first_published_at IS NULL),
			EXISTS (SELECT 1 FROM thunderdome.feedback_portal f
				WHERE f.project_id = $1 AND `+feedback.ReleaseNotesPortal+`)`,
		projectID, releaseID,
	).Scan(&written, &first, &portal); err != nil {
		return fmt.Errorf("publish release notes error: %w", err)
	}
	switch {
	case !written:
		return thunderdome.ErrReleaseNotesNotFound
	case !released:
		return thunderdome.ErrReleaseNotReleased
	case !portal:
		return thunderdome.ErrReleaseNotesPortalOff
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_release_notes SET published_at = COALESCE(published_at, NOW()),
			first_published_at = COALESCE(first_published_at, NOW())
		WHERE project_id = $1 AND release_id = $2`, projectID, releaseID,
	); err != nil {
		return fmt.Errorf("publish release notes error: %w", err)
	}

	if !first {
		return nil
	}

	return queueReleaseNotesWebhook(ctx, tx, projectID, releaseID, userID)
}

// PublishReleaseNotes publishes a release's notes on the project's feedback portal
func (s *Service) PublishReleaseNotes(ctx context.Context, projectID string, releaseID string, userID string,
) (*thunderdome.ReleaseNotes, error) {
	if err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		return publishReleaseNotes(ctx, tx, projectID, releaseID, userID)
	}); err != nil {
		return nil, err
	}

	return s.GetReleaseNotes(ctx, projectID, releaseID)
}

// UnpublishReleaseNotes takes a release's notes off the feedback portal, keeping them as a draft
func (s *Service) UnpublishReleaseNotes(ctx context.Context, projectID string, releaseID string,
) (*thunderdome.ReleaseNotes, error) {
	if err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_release_notes SET published_at = NULL
			WHERE project_id = $1 AND release_id = $2`, projectID, releaseID,
		)
		if err != nil {
			return fmt.Errorf("unpublish release notes error: %w", err)
		}
		if count, err := result.RowsAffected(); err != nil || count == 0 {
			return errors.Join(thunderdome.ErrReleaseNotesNotFound, err)
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return s.GetReleaseNotes(ctx, projectID, releaseID)
}

// ListReleaseNotesItems gets the titles of a release's delivered active items, grouped by type, leaving out sub-tasks,
// requirements and incidents
func (s *Service) ListReleaseNotesItems(ctx context.Context, projectID string, releaseID string,
) ([]*thunderdome.ReleaseNotesItemGroup, error) {
	if _, err := isReleased(ctx, s.DB, projectID, releaseID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT t.name, i.title FROM thunderdome.project_item i
		JOIN thunderdome.item_status s ON s.id = i.status_id
		JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE i.project_id = $1 AND i.release_id = $2 AND i.archived_at IS NULL
			AND s.category = 'done' AND NOT s.not_delivered
			AND t.hierarchy_level < 2 AND NOT t.is_requirement AND NOT t.is_incident
		ORDER BY t.hierarchy_level, LOWER(t.name), t.id, i.rank, i.id`,
		projectID, releaseID,
	)
	if err != nil {
		return nil, fmt.Errorf("list release notes items error: %w", err)
	}
	defer rows.Close()

	groups := make([]*thunderdome.ReleaseNotesItemGroup, 0)
	for rows.Next() {
		var typeName, title string
		if err := rows.Scan(&typeName, &title); err != nil {
			return nil, fmt.Errorf("scan release notes item error: %w", err)
		}
		// types of different owners can share a name, which reads as one group
		if len(groups) == 0 || groups[len(groups)-1].TypeName != typeName {
			groups = append(groups, &thunderdome.ReleaseNotesItemGroup{TypeName: typeName, Titles: []string{}})
		}
		groups[len(groups)-1].Titles = append(groups[len(groups)-1].Titles, title)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list release notes items error: %w", err)
	}

	return groups, nil
}
