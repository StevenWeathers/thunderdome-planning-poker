package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ownedBy matches a project whose organization, department and team are those the filter names, an empty one matching
// any. The filter is the three parameters from the first.
func ownedBy(first int) string {
	return fmt.Sprintf(`($%[1]d::text = '' OR project.organization_id = NULLIF($%[1]d, '')::uuid)
		AND ($%[2]d::text = '' OR project.department_id = NULLIF($%[2]d, '')::uuid)
		AND ($%[3]d::text = '' OR project.team_id = NULLIF($%[3]d, '')::uuid)`, first, first+1, first+2)
}

// ArchiveProject makes a project read only and takes it out of the way of active work. A project that is archived
// already keeps its time and who archived it. It does nothing, and returns not found, for a project the owner filter
// doesn't match.
func (s *Service) ArchiveProject(ctx context.Context, owner thunderdome.ProjectOwnerFilter, projectID string,
	userID string,
) error {
	return s.setArchived(ctx, `UPDATE thunderdome.project SET archived_at = COALESCE(archived_at, NOW()),
			archived_by = CASE WHEN archived_at IS NULL THEN NULLIF($5, '')::uuid ELSE archived_by END
		WHERE project.id = $1 AND `+ownedBy(2), owner, projectID, userID)
}

// RestoreProject makes an archived project editable again
func (s *Service) RestoreProject(ctx context.Context, owner thunderdome.ProjectOwnerFilter, projectID string) error {
	return s.setArchived(ctx, `UPDATE thunderdome.project SET archived_at = NULL, archived_by = NULL
		WHERE project.id = $1 AND `+ownedBy(2), owner, projectID)
}

// setArchived runs a statement over the project ID and the owner filter, with any further arguments after them
func (s *Service) setArchived(ctx context.Context, query string, owner thunderdome.ProjectOwnerFilter,
	projectID string, extra ...any,
) error {
	result, err := s.DB.ExecContext(ctx, query,
		append([]any{projectID, owner.OrganizationID, owner.DepartmentID, owner.TeamID}, extra...)...)
	if err != nil {
		return fmt.Errorf("archive project error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrProjectNotFound
	}

	return nil
}

// IsProjectArchived reports whether the project is archived, which is false for one that doesn't exist
func (s *Service) IsProjectArchived(ctx context.Context, projectID string) (bool, error) {
	var archived bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT archived_at IS NOT NULL FROM thunderdome.project WHERE id = $1`, projectID,
	).Scan(&archived)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("get project archived error: %w", err)
	}

	return archived, nil
}
