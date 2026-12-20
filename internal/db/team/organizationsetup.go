package team

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OrganizationSetup gets how far the setting up of an organization has got
func (d *OrganizationService) OrganizationSetup(ctx context.Context, organizationID string) (*thunderdome.OrganizationSetup, error) {
	setup := &thunderdome.OrganizationSetup{}

	err := d.DB.QueryRowContext(ctx,
		`SELECT
			EXISTS (SELECT 1 FROM thunderdome.organization_department WHERE organization_id = $1),
			EXISTS (SELECT 1 FROM thunderdome.team t WHERE `+organizationTeam+`),
			EXISTS (SELECT 1 FROM thunderdome.organization_user_invite WHERE organization_id = $1)
				OR EXISTS (SELECT 1 FROM thunderdome.department_user_invite i
					JOIN thunderdome.organization_department od ON od.id = i.department_id WHERE od.organization_id = $1)
				OR EXISTS (SELECT 1 FROM thunderdome.team_user_invite i
					JOIN thunderdome.team t ON t.id = i.team_id WHERE `+organizationTeam+`)
				OR (SELECT count(*) > 1 FROM thunderdome.active_organization_user WHERE organization_id = $1),
			EXISTS (SELECT 1 FROM thunderdome.org_sso_config WHERE organization_id = $1 AND enabled),
			EXISTS (SELECT 1 FROM thunderdome.organization_role r WHERE r.organization_id = $1
					AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_role_default rd WHERE lower(rd.name) = lower(r.name)))
				OR EXISTS (SELECT 1 FROM thunderdome.organization_user_role WHERE organization_id = $1),
			o.structure_enabled, o.setup_dismissed_date IS NOT NULL
		FROM thunderdome.organization o WHERE o.id = $1`,
		organizationID,
	).Scan(&setup.Departments, &setup.Teams, &setup.Invites, &setup.SSO, &setup.Roles, &setup.StructureEnabled, &setup.Dismissed)
	if err != nil {
		return nil, fmt.Errorf("organization setup query error: %w", err)
	}

	return setup, nil
}

// OrganizationSetupDismiss puts the setup checklist away for the organization's admins
func (d *OrganizationService) OrganizationSetupDismiss(ctx context.Context, organizationID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization SET setup_dismissed_date = NOW() WHERE id = $1`, organizationID,
	); err != nil {
		return fmt.Errorf("organization setup dismiss query error: %w", err)
	}

	return nil
}
