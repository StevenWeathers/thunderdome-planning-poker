package team

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OrganizationPlace gets the departments, teams, managers and direct reports of one member of an organization.
// Disabled memberships are left out, as are the reporting lines while the organization has them turned off.
func (d *OrganizationService) OrganizationPlace(ctx context.Context, organizationID string, userID string) (*thunderdome.OrganizationPlace, error) {
	place := &thunderdome.OrganizationPlace{
		Managers: make([]thunderdome.OrganizationTreeLead, 0),
		Reports:  make([]thunderdome.MemberProfileReport, 0),
	}

	var err error
	place.Departments, err = d.placeGroups(ctx,
		`SELECT d.id, d.name, d.color, d.logo_version, ''
		FROM thunderdome.organization_department d
		JOIN thunderdome.active_department_user du ON du.department_id = d.id AND du.user_id = $2
		WHERE d.organization_id = $1
		ORDER BY lower(d.name), d.id;`,
		organizationID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization place departments: %w", err)
	}

	place.Teams, err = d.placeGroups(ctx,
		`SELECT t.id, t.name, t.color, t.logo_version, COALESCE(t.department_id::text, '')
		FROM thunderdome.team t
		JOIN thunderdome.active_team_user tu ON tu.team_id = t.id AND tu.user_id = $2
		WHERE t.organization_id = $1
			OR t.department_id IN (SELECT id FROM thunderdome.organization_department WHERE organization_id = $1)
		ORDER BY lower(t.name), t.id;`,
		organizationID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization place teams: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT l.user_id, u.name, l.lead_id, lead.name, COALESCE(r.name, l.role_name), l.role_kind, l.is_primary
		FROM thunderdome.active_reporting_link l
		JOIN thunderdome.organization o ON o.id = l.organization_id AND o.structure_enabled
		JOIN thunderdome.users u ON u.id = l.user_id
		JOIN thunderdome.users lead ON lead.id = l.lead_id
		LEFT JOIN thunderdome.organization_role r ON r.id = l.role_id
		WHERE l.organization_id = $1 AND (l.user_id = $2 OR l.lead_id = $2)
			AND l.role_kind = $3 AND l.ended_at IS NULL
		ORDER BY l.is_primary DESC, lower(u.name), lower(lead.name), l.id;`,
		organizationID, userID, thunderdome.OrganizationRoleKindReporting,
	)
	if err != nil {
		return nil, fmt.Errorf("organization place reporting query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var memberID, memberName, leadID, leadName, roleName, roleKind string
		var primary bool
		if err := rows.Scan(&memberID, &memberName, &leadID, &leadName, &roleName, &roleKind, &primary); err != nil {
			return nil, fmt.Errorf("organization place reporting scan error: %w", err)
		}
		if memberID == userID {
			place.Managers = append(place.Managers, thunderdome.OrganizationTreeLead{
				ID: leadID, Name: leadName, RoleName: roleName, RoleKind: roleKind, IsPrimary: primary,
			})
		} else {
			place.Reports = append(place.Reports, thunderdome.MemberProfileReport{
				ID: memberID, Name: memberName, RoleName: roleName, RoleKind: roleKind,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization place reporting rows error: %w", err)
	}

	return place, nil
}

// placeGroups reads departments or teams
func (d *OrganizationService) placeGroups(ctx context.Context, query string, organizationID string, userID string) ([]thunderdome.OrganizationPlaceGroup, error) {
	rows, err := d.DB.QueryContext(ctx, query, organizationID, userID)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	groups := make([]thunderdome.OrganizationPlaceGroup, 0)
	for rows.Next() {
		var g thunderdome.OrganizationPlaceGroup
		if err := rows.Scan(&g.ID, &g.Name, &g.Color, &g.LogoVersion, &g.DepartmentID); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return groups, nil
}
