package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// memberLevel is the SQL of disabling at one level. Each takes the entity as $1 and the member as $2.
type memberLevel struct {
	// entity gives the organization the entity is in, empty for a team outside one, and its name for the log
	entity string
	// member gets the member's role and whether they are disabled here, locking their membership
	member      string
	otherAdmins string
	set         string
}

var organizationMembers = memberLevel{
	entity: `SELECT o.id::text, '' FROM thunderdome.organization o WHERE o.id = $1;`,
	member: `SELECT role, disabled_date IS NOT NULL FROM thunderdome.organization_user
		WHERE organization_id = $1 AND user_id = $2 FOR UPDATE;`,
	otherAdmins: `SELECT EXISTS (SELECT 1 FROM thunderdome.active_organization_user
		WHERE organization_id = $1 AND user_id <> $2 AND role = 'ADMIN');`,
	set: `UPDATE thunderdome.organization_user SET disabled_date = CASE WHEN $3::boolean THEN NOW() END
		WHERE organization_id = $1 AND user_id = $2;`,
}

var departmentMembers = memberLevel{
	entity: `SELECT organization_id::text, name FROM thunderdome.organization_department WHERE id = $1;`,
	member: `SELECT role, disabled_date IS NOT NULL FROM thunderdome.department_user
		WHERE department_id = $1 AND user_id = $2 FOR UPDATE;`,
	otherAdmins: `SELECT EXISTS (SELECT 1 FROM thunderdome.active_department_user
		WHERE department_id = $1 AND user_id <> $2 AND role = 'ADMIN');`,
	set: `UPDATE thunderdome.department_user SET disabled_date = CASE WHEN $3::boolean THEN NOW() END
		WHERE department_id = $1 AND user_id = $2;`,
}

var teamMembers = memberLevel{
	entity: `SELECT COALESCE(t.organization_id, d.organization_id)::text, t.name FROM thunderdome.team t
		LEFT JOIN thunderdome.organization_department d ON d.id = t.department_id WHERE t.id = $1;`,
	member: `SELECT role, disabled_date IS NOT NULL FROM thunderdome.team_user
		WHERE team_id = $1 AND user_id = $2 FOR UPDATE;`,
	otherAdmins: `SELECT EXISTS (SELECT 1 FROM thunderdome.active_team_user
		WHERE team_id = $1 AND user_id <> $2 AND role = 'ADMIN');`,
	set: `UPDATE thunderdome.team_user SET disabled_date = CASE WHEN $3::boolean THEN NOW() END
		WHERE team_id = $1 AND user_id = $2;`,
}

// OrganizationSetUserDisabled disables or enables a member of the organization
func (d *OrganizationService) OrganizationSetUserDisabled(ctx context.Context, actorID string, orgID string,
	userID string, disabled bool) error {
	return setMemberDisabled(ctx, d.DB, organizationMembers, actorID, orgID, userID, disabled)
}

// DepartmentSetUserDisabled disables or enables a member of the department
func (d *OrganizationService) DepartmentSetUserDisabled(ctx context.Context, actorID string, departmentID string,
	userID string, disabled bool) error {
	return setMemberDisabled(ctx, d.DB, departmentMembers, actorID, departmentID, userID, disabled)
}

// TeamSetUserDisabled disables or enables a member of the team
func (d *Service) TeamSetUserDisabled(ctx context.Context, actorID string, teamID string,
	userID string, disabled bool) error {
	return setMemberDisabled(ctx, d.DB, teamMembers, actorID, teamID, userID, disabled)
}

// setMemberDisabled sets whether a member is disabled at one level, leaving what is set at others, and records the
// change in the organization's structure log. Nobody disables themselves or the last admin.
func setMemberDisabled(ctx context.Context, database *sql.DB, level memberLevel, actorID string, entityID string,
	userID string, disabled bool) error {
	if actorID == userID {
		return thunderdome.ErrMemberDisableSelf
	}

	return inTx(ctx, database, func(tx *sql.Tx) error {
		var organizationID sql.NullString
		var name string
		err := tx.QueryRowContext(ctx, level.entity, entityID).Scan(&organizationID, &name)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrMemberNotFound
		} else if err != nil {
			return fmt.Errorf("member disable entity query error: %w", err)
		}
		// two admins disabling each other at once would otherwise leave none
		if organizationID.Valid {
			if err := lockOrganization(ctx, tx, organizationID.String, "FOR UPDATE"); err != nil {
				return fmt.Errorf("member disable: %w", err)
			}
		} else if _, err := tx.ExecContext(ctx,
			`SELECT 1 FROM thunderdome.team WHERE id = $1 FOR UPDATE;`, entityID); err != nil {
			return fmt.Errorf("member disable team lock error: %w", err)
		}

		var role string
		var already bool
		err = tx.QueryRowContext(ctx, level.member, entityID, userID).Scan(&role, &already)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrMemberNotFound
		} else if err != nil {
			return fmt.Errorf("member disable member query error: %w", err)
		}
		if already == disabled {
			return nil
		}

		if disabled && role == thunderdome.AdminUserType {
			var others bool
			if err := tx.QueryRowContext(ctx, level.otherAdmins, entityID, userID).Scan(&others); err != nil {
				return fmt.Errorf("member disable admins query error: %w", err)
			}
			if !others {
				return thunderdome.ErrMemberDisableLastAdmin
			}
		}

		if _, err := tx.ExecContext(ctx, level.set, entityID, userID, disabled); err != nil {
			return fmt.Errorf("member disable query error: %w", err)
		}

		if !organizationID.Valid {
			return nil
		}
		action := thunderdome.StructureMemberEnabled
		if disabled {
			action = thunderdome.StructureMemberDisabled
		}

		return logStructure(ctx, tx, organizationID.String, actorID, action, userID, name)
	})
}

// refuseDisabled returns ErrMemberDisabled when the person, matched by the condition on users u with the entity as $1
// and them as $2, is disabled where they are being added or invited
func refuseDisabled(ctx context.Context, database *sql.DB, matchSQL string, disabledSQL string, entityID string,
	idOrEmail string) error {
	var found bool
	if err := database.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users u WHERE `+matchSQL+` AND `+disabledSQL+`);`,
		entityID, idOrEmail,
	).Scan(&found); err != nil {
		return fmt.Errorf("disabled member query error: %w", err)
	}
	if found {
		return thunderdome.ErrMemberDisabled
	}

	return nil
}

const (
	personByID    = `u.id = $2::uuid`
	personByEmail = `LOWER(u.email) = LOWER($2)`
)

func (d *OrganizationService) refuseDisabledInOrganization(ctx context.Context, orgID string, person string,
	value string) error {
	return refuseDisabled(ctx, d.DB, person, db.DisabledInOrganization("$1::uuid", "u.id"), orgID, value)
}

func (d *OrganizationService) refuseDisabledInDepartment(ctx context.Context, departmentID string, person string,
	value string) error {
	return refuseDisabled(ctx, d.DB, person, `(`+db.DisabledInDepartment("$1::uuid", "u.id")+` OR EXISTS (
		SELECT 1 FROM thunderdome.department_user du WHERE du.department_id = $1 AND du.user_id = u.id
		AND du.disabled_date IS NOT NULL))`, departmentID, value)
}

func (d *Service) refuseDisabledInTeam(ctx context.Context, teamID string, person string, value string) error {
	// an admin of a level above isn't stopped by a disable in the team, but still has it to be lifted
	return refuseDisabled(ctx, d.DB, person, `(`+db.DisabledInTeam("$1::uuid", "u.id")+` OR EXISTS (
		SELECT 1 FROM thunderdome.team_user tu WHERE tu.team_id = $1 AND tu.user_id = u.id
		AND tu.disabled_date IS NOT NULL))`, teamID, value)
}
