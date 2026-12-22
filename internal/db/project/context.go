package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetProjectContext describes where the project sits and what the user may do with it. Admins of the owning team,
// department or organization manage it. An entity can be viewed by its members and by admins above it.
func (s *Service) GetProjectContext(ctx context.Context, projectID string, userID string) (*thunderdome.ProjectContext, error) {
	var (
		teamID, teamName, departmentID, departmentName, organizationID, organizationName sql.NullString
		teamColor, departmentColor, organizationColor                                    sql.NullString
		teamLogo, departmentLogo, organizationLogo                                       int64
		teamRole, departmentRole, organizationRole                                       sql.NullString
		isDirectMember                                                                   bool
		archivedAt                                                                       *time.Time
		archivedByName                                                                   string
	)

	err := s.DB.QueryRowContext(ctx,
		`SELECT t.id, t.name, t.color, COALESCE(t.logo_version, 0), od.id, od.name, od.color, COALESCE(od.logo_version, 0),
			o.id, o.name, o.color, COALESCE(o.logo_version, 0), tu.role, du.role, ou.role,
			EXISTS (SELECT 1 FROM thunderdome.active_project_user pu WHERE pu.project_id = p.id AND pu.user_id = $2),
			p.archived_at, COALESCE((SELECT u.name FROM thunderdome.users u WHERE u.id = p.archived_by), '')
		FROM thunderdome.project p
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
		LEFT JOIN thunderdome.organization o
			ON o.id = COALESCE(p.organization_id, t.organization_id, od.organization_id)
		LEFT JOIN thunderdome.active_team_user tu ON tu.team_id = t.id AND tu.user_id = $2
		LEFT JOIN thunderdome.active_department_user du ON du.department_id = od.id AND du.user_id = $2
		LEFT JOIN thunderdome.active_organization_user ou ON ou.organization_id = o.id AND ou.user_id = $2
		WHERE p.id = $1`,
		projectID, userID,
	).Scan(&teamID, &teamName, &teamColor, &teamLogo, &departmentID, &departmentName, &departmentColor,
		&departmentLogo, &organizationID, &organizationName, &organizationColor, &organizationLogo,
		&teamRole, &departmentRole, &organizationRole, &isDirectMember, &archivedAt, &archivedByName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get project context error: %w", err)
	}

	disabled, err := s.disabledFeatures(ctx, projectID)
	if err != nil {
		return nil, err
	}
	lengths, err := s.sprintLengths(ctx, projectID)
	if err != nil {
		return nil, err
	}
	appetites, err := s.appetiteSettings(ctx, projectID)
	if err != nil {
		return nil, err
	}
	var requirementApproval bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT requirement_approval FROM thunderdome.project WHERE id = $1`, projectID,
	).Scan(&requirementApproval); err != nil {
		return nil, fmt.Errorf("get project requirement approval error: %w", err)
	}

	orgAdmin := organizationRole.String == thunderdome.AdminUserType
	departmentAdmin := orgAdmin || departmentRole.String == thunderdome.AdminUserType
	teamAdmin := departmentAdmin || teamRole.String == thunderdome.AdminUserType

	owner := func(id, name, color sql.NullString, logo int64, canView bool) *thunderdome.ProjectOwner {
		if !id.Valid {
			return nil
		}

		return &thunderdome.ProjectOwner{
			ID: id.String, Name: name.String, Color: thunderdome.EntityColorOrDefault(color.String), LogoVersion: logo, CanView: canView,
		}
	}

	return &thunderdome.ProjectContext{
		// only a team's admins can come from the team itself
		CanManage:           orgAdmin || departmentRole.String == thunderdome.AdminUserType || (teamID.Valid && teamAdmin),
		IsDirectMember:      isDirectMember,
		Organization:        owner(organizationID, organizationName, organizationColor, organizationLogo, organizationRole.Valid),
		Department:          owner(departmentID, departmentName, departmentColor, departmentLogo, orgAdmin || departmentRole.Valid),
		Team:                owner(teamID, teamName, teamColor, teamLogo, departmentAdmin || teamRole.Valid),
		DisabledFeatures:    disabled,
		SprintWeeks:         lengths.sprint,
		CycleWeeks:          lengths.cycle,
		CooldownWeeks:       lengths.cooldown,
		BigAppetiteWeeks:    appetites.BigAppetiteWeeks,
		SmallAppetiteWeeks:  appetites.SmallAppetiteWeeks,
		RequirementApproval: requirementApproval,
		ArchivedAt:          archivedAt,
		ArchivedByName:      archivedByName,
	}, nil
}
