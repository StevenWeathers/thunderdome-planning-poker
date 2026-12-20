package team

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// organizationTeam is true of the team t of the organization $1, in one of its departments or not
const organizationTeam = `(t.organization_id = $1
	OR t.department_id IN (SELECT id FROM thunderdome.organization_department WHERE organization_id = $1))`

// OrganizationAttention gets what in an organization awaits its admins
func (d *OrganizationService) OrganizationAttention(ctx context.Context, organizationID string) (*thunderdome.OrganizationAttention, error) {
	attention := &thunderdome.OrganizationAttention{}

	// an expired invite is listed, to be sent again or removed, for 30 days
	invites := `WITH invite AS (
		SELECT 1 AS level, '' AS department_id, '' AS team_id, o.name, i.expire_date
		FROM thunderdome.organization_user_invite i
		JOIN thunderdome.organization o ON o.id = i.organization_id
		WHERE o.id = $1
		UNION ALL
		SELECT 2, od.id::text, '', od.name, i.expire_date
		FROM thunderdome.department_user_invite i
		JOIN thunderdome.organization_department od ON od.id = i.department_id
		WHERE od.organization_id = $1
		UNION ALL
		SELECT 3, COALESCE(t.department_id::text, ''), t.id::text, t.name, i.expire_date
		FROM thunderdome.team_user_invite i
		JOIN thunderdome.team t ON t.id = i.team_id
		WHERE ` + organizationTeam + `
	)
	SELECT department_id, team_id, name, count(*) FROM invite
	WHERE expire_date > NOW() - INTERVAL '30 days' AND (expire_date <= NOW()) = $2
	GROUP BY level, department_id, team_id, name
	ORDER BY level, lower(name), department_id, team_id`

	var err error
	if attention.PendingInvites, err = d.attentionPlaces(ctx, invites, organizationID, false); err != nil {
		return nil, fmt.Errorf("organization attention pending invites: %w", err)
	}
	if attention.ExpiredInvites, err = d.attentionPlaces(ctx, invites, organizationID, true); err != nil {
		return nil, fmt.Errorf("organization attention expired invites: %w", err)
	}

	attention.TeamsWithoutAdmin, err = d.attentionPlaces(ctx,
		`SELECT COALESCE(t.department_id::text, ''), t.id, t.name, 1
		FROM thunderdome.team t
		WHERE `+organizationTeam+`
			AND NOT EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = t.id AND tu.role = 'ADMIN')
		ORDER BY lower(t.name), t.id`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization attention teams without admin: %w", err)
	}

	attention.Onboardings, err = d.attentionPlaces(ctx,
		`SELECT COALESCE(t.department_id::text, ''), t.id, t.name, count(*)
		FROM thunderdome.onboarding o
		JOIN thunderdome.team t ON t.id = o.team_id
		JOIN thunderdome.active_team_user tu ON tu.team_id = o.team_id AND tu.user_id = o.user_id
		WHERE o.completed_at IS NULL AND `+organizationTeam+`
		GROUP BY t.id
		ORDER BY lower(t.name), t.id`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization attention onboardings: %w", err)
	}

	if attention.MembersWithoutTeam, err = d.membersWithoutTeam(ctx, organizationID); err != nil {
		return nil, fmt.Errorf("organization attention members without team: %w", err)
	}

	// the records counted are those listed for admins as expiring, of those still members
	err = d.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.organization_member_credential c
		JOIN thunderdome.organization o ON o.id = c.organization_id AND o.profiles_enabled
		JOIN thunderdome.users u ON u.id = c.user_id AND u.type <> 'GUEST'
		JOIN thunderdome.active_organization_user ou ON ou.organization_id = c.organization_id AND ou.user_id = c.user_id
		WHERE c.organization_id = $1 AND c.expiry_date <= CURRENT_DATE + $2::int AND `+credentialShared,
		organizationID, thunderdome.CredentialExpiringDays,
	).Scan(&attention.ExpiringCredentials)
	if err != nil {
		return nil, fmt.Errorf("organization attention expiring credentials: %w", err)
	}

	return attention, nil
}

// membersWithoutTeam reads the members of the organization who are on none of its teams
func (d *OrganizationService) membersWithoutTeam(ctx context.Context, organizationID string) ([]thunderdome.OrganizationAttentionMember, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name FROM thunderdome.active_organization_user ou
		JOIN thunderdome.users u ON u.id = ou.user_id
		WHERE ou.organization_id = $1 AND NOT EXISTS (
			SELECT 1 FROM thunderdome.active_team_user tu
			JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE tu.user_id = ou.user_id AND `+organizationTeam+`)
		ORDER BY lower(u.name), u.id`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	members := make([]thunderdome.OrganizationAttentionMember, 0)
	for rows.Next() {
		var m thunderdome.OrganizationAttentionMember
		if err := rows.Scan(&m.ID, &m.Name); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return members, nil
}

// attentionPlaces reads places and their counts
func (d *OrganizationService) attentionPlaces(ctx context.Context, query string, args ...any) ([]thunderdome.OrganizationAttentionPlace, error) {
	rows, err := d.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	places := make([]thunderdome.OrganizationAttentionPlace, 0)
	for rows.Next() {
		var p thunderdome.OrganizationAttentionPlace
		if err := rows.Scan(&p.DepartmentID, &p.TeamID, &p.Name, &p.Count); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		places = append(places, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return places, nil
}
