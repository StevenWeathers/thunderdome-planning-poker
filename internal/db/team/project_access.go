package team

import (
	"context"
	"database/sql"
	"fmt"
)

// The projects owned by an entity and everything under it, the entity ID is the first parameter
const (
	teamProjects = `SELECT id FROM thunderdome.project WHERE team_id = $1`

	departmentProjects = `SELECT id FROM thunderdome.project
		WHERE department_id = $1
			OR team_id IN (SELECT id FROM thunderdome.team WHERE department_id = $1)`

	organizationProjects = `WITH departments AS (
			SELECT id FROM thunderdome.organization_department WHERE organization_id = $1
		)
		SELECT id FROM thunderdome.project
		WHERE organization_id = $1
			OR department_id IN (SELECT id FROM departments)
			OR team_id IN (SELECT id FROM thunderdome.team
				WHERE organization_id = $1 OR department_id IN (SELECT id FROM departments))`
)

// revokeProjectAccess removes the roles and pending invites a user was given directly on the entity's projects. It is
// called before removing them from the entity, so that a failure leaves them with less access rather than more.
// Access through a team or a public project follows membership and needs nothing done.
func revokeProjectAccess(ctx context.Context, db *sql.DB, projects string, entityID string, userID string) error {
	if _, err := db.ExecContext(ctx,
		`DELETE FROM thunderdome.project_user WHERE user_id = $2 AND project_id IN (`+projects+`)`,
		entityID, userID,
	); err != nil {
		return fmt.Errorf("revoke project roles error: %w", err)
	}

	if _, err := db.ExecContext(ctx,
		`DELETE FROM thunderdome.project_user_invite
		WHERE LOWER(email) = (SELECT LOWER(email) FROM thunderdome.users WHERE id = $2)
			AND project_id IN (`+projects+`)`,
		entityID, userID,
	); err != nil {
		return fmt.Errorf("revoke project invites error: %w", err)
	}

	return nil
}
