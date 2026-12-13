package orgsso

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListOverview returns the organizations with SSO set up, by name, and how many there are. It is for instance
// admins, who see every organization's SSO, so it holds nothing an organization's own admins can't read.
func (d *Service) ListOverview(ctx context.Context, limit int, offset int) ([]*thunderdome.OrgSSOOverview, int, error) {
	var count int
	if err := d.DB.QueryRowContext(ctx, `SELECT count(*) FROM thunderdome.org_sso_config`).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count org sso overview query error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT o.id, o.name, c.issuer_url, c.enabled, c.enforced, c.tested_version IS NOT DISTINCT FROM c.version,
				COALESCE(bg.name, ''),
				(SELECT count(*) FROM thunderdome.org_sso_domain dm WHERE dm.organization_id = o.id
					AND dm.verified_date IS NOT NULL AND dm.failing_since IS NULL),
				(SELECT count(*) FROM thunderdome.org_sso_domain dm WHERE dm.organization_id = o.id
					AND dm.verified_date IS NOT NULL AND dm.failing_since IS NOT NULL),
				(SELECT count(*) FROM thunderdome.org_sso_domain dm WHERE dm.organization_id = o.id
					AND dm.verified_date IS NULL),
				(SELECT count(*) FROM thunderdome.auth_identity ai WHERE ai.provider = 'org:' || o.id::text),
				(SELECT count(*) FROM thunderdome.users u
					WHERE u.type <> $3 AND NOT u.disabled
						AND lower(split_part(u.email, '@', 2)) IN (SELECT dm.domain FROM thunderdome.org_sso_domain dm
							WHERE dm.organization_id = o.id AND dm.verified_date IS NOT NULL)
						AND NOT EXISTS (SELECT 1 FROM thunderdome.auth_identity ai
							WHERE ai.user_id = u.id AND ai.provider = 'org:' || o.id::text)),
				c.created_date, c.updated_date
			FROM thunderdome.org_sso_config c
			JOIN thunderdome.organization o ON o.id = c.organization_id
			LEFT JOIN thunderdome.users bg ON bg.id = c.break_glass_user_id
			ORDER BY o.name, o.id
			LIMIT $1 OFFSET $2`,
		limit, offset, thunderdome.GuestUserType,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list org sso overview query error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	overview := make([]*thunderdome.OrgSSOOverview, 0)
	for rows.Next() {
		var o thunderdome.OrgSSOOverview
		if err := rows.Scan(&o.OrganizationID, &o.OrganizationName, &o.IssuerURL, &o.Enabled, &o.Enforced, &o.Tested,
			&o.BreakGlassName, &o.DomainsVerified, &o.DomainsFailing, &o.DomainsPending, &o.LinkedAccounts,
			&o.UnlinkedAccounts, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan org sso overview error: %w", err)
		}
		overview = append(overview, &o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("org sso overview rows error: %w", err)
	}

	return overview, count, nil
}
