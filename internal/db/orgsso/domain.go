package orgsso

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/jackc/pgx/v5/pgconn"
)

const domainColumns = `id, domain, verification_token, verified_date, last_checked_date, failing_since, created_date`

func scanDomain(row interface{ Scan(...any) error }) (*thunderdome.OrgSSODomain, error) {
	var d thunderdome.OrgSSODomain
	var token string
	var verified, checked, failing sql.NullTime
	if err := row.Scan(&d.ID, &d.Domain, &token, &verified, &checked, &failing, &d.CreatedAt); err != nil {
		return nil, err
	}
	d.RecordName = thunderdome.OrgSSODNSRecordPrefix + "." + d.Domain
	d.RecordValue = thunderdome.OrgSSODNSValuePrefix + token
	d.Status = thunderdome.OrgSSODomainPending
	if verified.Valid {
		d.VerifiedAt = &verified.Time
		d.Status = thunderdome.OrgSSODomainVerified
	}
	if checked.Valid {
		d.LastCheckedAt = &checked.Time
	}
	if failing.Valid {
		d.FailingSince = &failing.Time
		if verified.Valid {
			d.Status = thunderdome.OrgSSODomainFailing
		}
	}

	return &d, nil
}

// ListDomains returns the domains the organization added
func (d *Service) ListDomains(ctx context.Context, orgID string) ([]*thunderdome.OrgSSODomain, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT `+domainColumns+` FROM thunderdome.org_sso_domain WHERE organization_id = $1 ORDER BY domain`, orgID)
	if err != nil {
		return nil, fmt.Errorf("list org sso domains query error: %w", err)
	}
	defer rows.Close()

	domains := make([]*thunderdome.OrgSSODomain, 0)
	for rows.Next() {
		domain, err := scanDomain(rows)
		if err != nil {
			return nil, fmt.Errorf("scan org sso domain error: %w", err)
		}
		domains = append(domains, domain)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("org sso domain rows error: %w", err)
	}

	return domains, nil
}

// GetDomain returns one of the organization's domains, and the token its DNS record must hold
func (d *Service) GetDomain(ctx context.Context, orgID string, domainID string) (*thunderdome.OrgSSODomain, string, error) {
	var token string
	domain, err := scanDomain(d.DB.QueryRowContext(ctx,
		`SELECT `+domainColumns+` FROM thunderdome.org_sso_domain WHERE organization_id = $1 AND id = $2`,
		orgID, domainID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", thunderdome.ErrOrgSSODomainNotFound
	} else if err != nil {
		return nil, "", fmt.Errorf("get org sso domain query error: %w", err)
	}
	token = domain.RecordValue[len(thunderdome.OrgSSODNSValuePrefix):]

	return domain, token, nil
}

// AddDomain starts the organization's claim to a normalized domain. It routes and provisions nothing until its DNS
// record is verified. A domain another organization verified can't be added.
func (d *Service) AddDomain(ctx context.Context, orgID string, actorID string, domain string) (*thunderdome.OrgSSODomain, error) {
	domain, err := thunderdome.NormalizeOrgSSODomain(domain)
	if err != nil {
		return nil, err
	}
	token, err := db.RandomString(32)
	if err != nil {
		return nil, fmt.Errorf("org sso domain token: %w", err)
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("add org sso domain begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// serializes additions per organization, so the limit holds
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('org_sso_domain:' || $1, 0))`,
		orgID); err != nil {
		return nil, fmt.Errorf("add org sso domain lock error: %w", err)
	}

	var count int
	var claimed bool
	if err := tx.QueryRowContext(ctx,
		`SELECT (SELECT COUNT(*) FROM thunderdome.org_sso_domain WHERE organization_id = $1),
			EXISTS (SELECT 1 FROM thunderdome.org_sso_domain
				WHERE domain = $2 AND verified_date IS NOT NULL AND organization_id <> $1)`,
		orgID, domain,
	).Scan(&count, &claimed); err != nil {
		return nil, fmt.Errorf("add org sso domain check query error: %w", err)
	}
	if claimed {
		return nil, thunderdome.ErrOrgSSODomainClaimed
	}
	if count >= thunderdome.MaxOrgSSODomains {
		return nil, thunderdome.ErrOrgSSODomainLimit
	}

	created, err := scanDomain(tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.org_sso_domain (organization_id, domain, verification_token) VALUES ($1, $2, $3)
			RETURNING `+domainColumns,
		orgID, domain, token))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, thunderdome.ErrOrgSSODomainExists
	} else if err != nil {
		return nil, fmt.Errorf("add org sso domain query error: %w", err)
	}

	if err := audit(ctx, tx, orgID, actorID, thunderdome.OrgSSOEventDomainAdded, map[string]string{"domain": domain}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("add org sso domain commit error: %w", err)
	}

	return created, nil
}

// MarkDomainVerified records that the domain's DNS has its record, which makes the organization the domain's only
// claimant. Where the organization requires its SSO, the sessions the domain's users now may not use are ended, and
// those users returned so their connections can be closed.
func (d *Service) MarkDomainVerified(ctx context.Context, orgID string, domainID string, actorID string) ([]string, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("verify org sso domain begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var domain string
	err = tx.QueryRowContext(ctx,
		`UPDATE thunderdome.org_sso_domain
			SET verified_date = COALESCE(verified_date, NOW()), last_checked_date = NOW(), failing_since = NULL
			WHERE organization_id = $1 AND id = $2 RETURNING domain`,
		orgID, domainID,
	).Scan(&domain)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, thunderdome.ErrOrgSSODomainClaimed
	} else if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrgSSODomainNotFound
	} else if err != nil {
		return nil, fmt.Errorf("verify org sso domain query error: %w", err)
	}

	if err := audit(ctx, tx, orgID, actorID, thunderdome.OrgSSOEventDomainVerified, map[string]string{"domain": domain}); err != nil {
		return nil, err
	}
	revoked, err := endBlockedSessions(ctx, tx)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("verify org sso domain commit error: %w", err)
	}

	return revoked, nil
}

// DeleteDomain removes one of the organization's domains, releasing its claim
func (d *Service) DeleteDomain(ctx context.Context, orgID string, domainID string, actorID string) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete org sso domain begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var domain string
	err = tx.QueryRowContext(ctx,
		`DELETE FROM thunderdome.org_sso_domain WHERE organization_id = $1 AND id = $2 RETURNING domain`,
		orgID, domainID,
	).Scan(&domain)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrOrgSSODomainNotFound
	} else if err != nil {
		return fmt.Errorf("delete org sso domain query error: %w", err)
	}
	if err := audit(ctx, tx, orgID, actorID, thunderdome.OrgSSOEventDomainRemoved, map[string]string{"domain": domain}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("delete org sso domain commit error: %w", err)
	}

	return nil
}

// DomainsDueForCheck returns verified domains not checked since the time given
func (d *Service) DomainsDueForCheck(ctx context.Context, checkedBefore time.Time) ([]thunderdome.OrgSSODomainCheck, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT id, organization_id, domain, verification_token, failing_since FROM thunderdome.org_sso_domain
			WHERE verified_date IS NOT NULL AND (last_checked_date IS NULL OR last_checked_date < $1)
			ORDER BY last_checked_date NULLS FIRST LIMIT 500`,
		checkedBefore,
	)
	if err != nil {
		return nil, fmt.Errorf("org sso domains due query error: %w", err)
	}
	defer rows.Close()

	checks := make([]thunderdome.OrgSSODomainCheck, 0)
	for rows.Next() {
		var c thunderdome.OrgSSODomainCheck
		var failing sql.NullTime
		if err := rows.Scan(&c.ID, &c.OrganizationID, &c.Domain, &c.Token, &failing); err != nil {
			return nil, fmt.Errorf("scan org sso domain due error: %w", err)
		}
		if failing.Valid {
			c.FailingSince = &failing.Time
		}
		checks = append(checks, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("org sso domains due rows error: %w", err)
	}

	return checks, nil
}

// RecordDomainCheck records whether a verified domain still has its DNS record. A failing domain stops routing and
// provisioning, but keeps its claim and any SSO requirement, so an outage at its DNS can't let its users around it.
// One that fails for longer than OrgSSODomainReleaseAfter is released, so a domain that changed hands can be claimed.
func (d *Service) RecordDomainCheck(ctx context.Context, check thunderdome.OrgSSODomainCheck, ok bool) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("record org sso domain check begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	detail := map[string]string{"domain": check.Domain}
	var event string
	switch {
	case ok:
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.org_sso_domain SET last_checked_date = NOW(), failing_since = NULL
				WHERE id = $1 AND verified_date IS NOT NULL`, check.ID); err != nil {
			return fmt.Errorf("record org sso domain check query error: %w", err)
		}
		if check.FailingSince != nil {
			event = thunderdome.OrgSSOEventDomainRecovered
		}
	case check.FailingSince != nil && time.Since(*check.FailingSince) > thunderdome.OrgSSODomainReleaseAfter:
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.org_sso_domain SET verified_date = NULL, failing_since = NULL, last_checked_date = NOW()
				WHERE id = $1`, check.ID); err != nil {
			return fmt.Errorf("release org sso domain query error: %w", err)
		}
		event = thunderdome.OrgSSOEventDomainReleased
	default:
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.org_sso_domain SET last_checked_date = NOW(), failing_since = COALESCE(failing_since, NOW())
				WHERE id = $1 AND verified_date IS NOT NULL`, check.ID); err != nil {
			return fmt.Errorf("record org sso domain failure query error: %w", err)
		}
		if check.FailingSince == nil {
			event = thunderdome.OrgSSOEventDomainFailing
		}
	}

	if event != "" {
		if err := audit(ctx, tx, check.OrganizationID, "", event, detail); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("record org sso domain check commit error: %w", err)
	}

	return nil
}

// UnsubscribedOrganizations returns the organizations with SSO configured that have no active subscription
func (d *Service) UnsubscribedOrganizations(ctx context.Context) ([]string, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT c.organization_id FROM thunderdome.org_sso_config c
			WHERE (c.enabled OR EXISTS (SELECT 1 FROM thunderdome.org_sso_domain d
					WHERE d.organization_id = c.organization_id AND d.verified_date IS NOT NULL))
				AND NOT EXISTS (SELECT 1 FROM thunderdome.subscription s
					WHERE s.organization_id = c.organization_id AND s.active AND s.expires > NOW())`,
	)
	if err != nil {
		return nil, fmt.Errorf("unsubscribed org sso query error: %w", err)
	}

	return collectUserIDs(rows)
}

// ReleaseUnsubscribed turns off the SSO of an organization whose subscription lapsed and releases its domains. The
// sessions and API keys that came through it are ended, and the users returned so their connections can be closed.
func (d *Service) ReleaseUnsubscribed(ctx context.Context, orgID string) ([]string, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("release unsubscribed org sso begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.org_sso_config SET enabled = false, enforced = false, updated_date = NOW()
			WHERE organization_id = $1`, orgID); err != nil {
		return nil, fmt.Errorf("release unsubscribed org sso query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.org_sso_domain SET verified_date = NULL, failing_since = NULL WHERE organization_id = $1`,
		orgID); err != nil {
		return nil, fmt.Errorf("release unsubscribed org sso domains query error: %w", err)
	}
	revoked, err := revokeOrgAccess(ctx, tx, orgID, "")
	if err != nil {
		return nil, err
	}
	if err := audit(ctx, tx, orgID, "", thunderdome.OrgSSOEventSubscriptionLapsed, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("release unsubscribed org sso commit error: %w", err)
	}

	return revoked, nil
}
