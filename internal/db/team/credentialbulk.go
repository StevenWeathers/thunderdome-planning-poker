package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// credentialShared is whether admins may see the record c: its holder shows the section, or an admin added or verified
// it
const credentialShared = `(c.admin_record OR NOT EXISTS (SELECT 1 FROM thunderdome.organization_member_profile hp
	WHERE hp.organization_id = c.organization_id AND hp.user_id = c.user_id AND NOT hp.show_credentials))`

// MemberCredentialNotifyExpiring reminds those whose records expire soon, once at each of 60 and 14 days before, in the
// app and by email, and gives how many reminders there were
func (d *Service) MemberCredentialNotifyExpiring(ctx context.Context) (int, error) {
	result, err := d.DB.ExecContext(ctx,
		`WITH due AS (
			UPDATE thunderdome.organization_member_credential c
			SET reminded_days = CASE WHEN c.expiry_date - CURRENT_DATE <= 14 THEN 14 ELSE $2::int END
			FROM thunderdome.organization o, thunderdome.users u
			WHERE o.id = c.organization_id AND u.id = c.user_id AND u.type <> 'GUEST' AND o.profiles_enabled
				AND c.expiry_date BETWEEN CURRENT_DATE AND CURRENT_DATE + $2::int
				AND (c.reminded_days = 0 OR (c.reminded_days > 14 AND c.expiry_date - CURRENT_DATE <= 14))
			RETURNING c.id, c.user_id, c.name AS credential, c.expiry_date, o.id AS organization_id, o.name,
				COALESCE(u.email, '') <> '' AND u.verified AND u.disabled IS NOT TRUE
					AND COALESCE((SELECT p.assigned FROM thunderdome.user_item_email_preference p WHERE p.user_id = u.id), true) AS email
		)
		INSERT INTO thunderdome.notification (user_id, type, reference_id, target_id, data, email_pending)
		SELECT user_id, $1::text, organization_id, id,
			jsonb_build_object('name', name, 'userId', user_id, 'organizationId', organization_id,
				'credential', credential, 'expiryDate', to_char(expiry_date, 'YYYY-MM-DD')), email
		FROM due
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL,
			email_pending = EXCLUDED.email_pending, email_attempts = 0, email_last_attempt_date = NULL,
			email_last_error = '';`,
		thunderdome.NotificationTypeOrgCredentialExpiring, thunderdome.CredentialExpiringDays,
	)
	if err != nil {
		return 0, fmt.Errorf("member credential expiry notify query error: %w", err)
	}
	told, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("member credential expiry notify result error: %w", err)
	}

	return int(told), nil
}

// OrganizationCredentialsExpiring lists a page of the records an admin may see that have expired or soon will, and how
// many there are. A status of "expired" or "expiring" narrows to those.
func (d *Service) OrganizationCredentialsExpiring(ctx context.Context, organizationID string, status string, limit int, offset int) ([]*thunderdome.ExpiringCredential, int, error) {
	records := make([]*thunderdome.ExpiringCredential, 0)
	total := 0
	rows, err := d.DB.QueryContext(ctx,
		`SELECT c.id, u.id, u.name, c.name, c.issuer, to_char(c.expiry_date, 'YYYY-MM-DD'),
			c.expiry_date < CURRENT_DATE, c.verified_at IS NOT NULL, count(*) OVER ()
		FROM thunderdome.organization_member_credential c
		JOIN thunderdome.users u ON u.id = c.user_id AND u.type <> 'GUEST'
		WHERE c.organization_id = $1 AND c.expiry_date <= CURRENT_DATE + $2::int
			AND ($3::text = '' OR ($3 = 'expired') = (c.expiry_date < CURRENT_DATE))
			AND `+credentialShared+`
		ORDER BY c.expiry_date, lower(u.name), c.id
		LIMIT $4 OFFSET $5;`,
		organizationID, thunderdome.CredentialExpiringDays, status, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("expiring credentials query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		c := &thunderdome.ExpiringCredential{}
		if err := rows.Scan(&c.ID, &c.UserID, &c.UserName, &c.Name, &c.Issuer, &c.ExpiryDate, &c.Expired,
			&c.Verified, &total); err != nil {
			return nil, 0, fmt.Errorf("expiring credentials scan error: %w", err)
		}
		records = append(records, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("expiring credentials rows error: %w", err)
	}

	return records, total, nil
}

// OrganizationCredentialExport gets every record an admin may see
func (d *Service) OrganizationCredentialExport(ctx context.Context, organizationID string) ([]thunderdome.CredentialExportRow, error) {
	return credentialExport(ctx, d.DB, organizationID)
}

func credentialExport(ctx context.Context, q querier, organizationID string) ([]thunderdome.CredentialExportRow, error) {
	records := make([]thunderdome.CredentialExportRow, 0)
	rows, err := q.QueryContext(ctx,
		`SELECT u.id, COALESCE(ou.external_id, ''), COALESCE(u.email, ''), u.name, c.kind, c.name, c.issuer,
			COALESCE(to_char(c.earned_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(c.expiry_date, 'YYYY-MM-DD'), ''),
			c.credential_number, c.url, c.verified_at IS NOT NULL,
			COALESCE((SELECT jsonb_agg(s.name ORDER BY lower(s.name))
				FROM thunderdome.organization_member_credential_skill cs
				JOIN thunderdome.organization_skill s ON s.id = cs.skill_id
				WHERE cs.member_credential_id = c.id AND s.status <> 'pending'), '[]'::jsonb)
		FROM thunderdome.organization_member_credential c
		JOIN thunderdome.organization_user ou ON ou.organization_id = c.organization_id AND ou.user_id = c.user_id
		JOIN thunderdome.users u ON u.id = c.user_id AND u.type <> 'GUEST'
		WHERE c.organization_id = $1 AND `+credentialShared+`
		ORDER BY lower(u.name), u.id, lower(c.name), c.id;`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("credential export query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var r thunderdome.CredentialExportRow
		var skills []byte
		if err := rows.Scan(&r.UserID, &r.ExternalID, &r.Email, &r.Name, &r.Record.Kind, &r.Record.Name, &r.Record.Issuer,
			&r.Record.EarnedDate, &r.Record.ExpiryDate, &r.Record.CredentialNumber, &r.Record.URL, &r.Verified,
			&skills); err != nil {
			return nil, fmt.Errorf("credential export scan error: %w", err)
		}
		if err := json.Unmarshal(skills, &r.Skills); err != nil {
			return nil, fmt.Errorf("credential export skills error: %w", err)
		}
		records = append(records, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("credential export rows error: %w", err)
	}

	return records, nil
}

// profileImport runs an import, saving all of it or none. A preview makes the same changes and takes them back, so what
// it reports is what saving would do.
func (d *Service) profileImport(ctx context.Context, organizationID string, rows int, preview bool, apply func(*sql.Tx, *thunderdome.ProfileImportResult, func(int, string, string)) error) (*thunderdome.ProfileImportResult, error) {
	result := &thunderdome.ProfileImportResult{}
	err := inTx(ctx, d.DB, func(tx *sql.Tx) error {
		*result = thunderdome.ProfileImportResult{Rows: rows, Errors: make([]thunderdome.OrganizationImportError, 0)}
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		fail := func(row int, code string, value string) {
			result.Errors = append(result.Errors, thunderdome.OrganizationImportError{Row: row, Code: code, Value: value})
		}
		if err := apply(tx, result, fail); err != nil {
			return err
		}
		if preview || len(result.Errors) > 0 {
			return errImportNotSaved
		}
		result.Applied = true

		return nil
	})
	if err != nil && !errors.Is(err, errImportNotSaved) {
		return nil, err
	}

	return result, nil
}

// OrganizationSkillImport adds the skills of the rows to the catalog and moves those there to the category given
func (d *Service) OrganizationSkillImport(ctx context.Context, organizationID string, rows []thunderdome.SkillImportRow, preview bool) (*thunderdome.ProfileImportResult, error) {
	return d.profileImport(ctx, organizationID, len(rows), preview,
		func(tx *sql.Tx, result *thunderdome.ProfileImportResult, fail func(int, string, string)) error {
			var total int
			if err := tx.QueryRowContext(ctx,
				`SELECT count(*) FROM thunderdome.organization_skill WHERE organization_id = $1;`, organizationID,
			).Scan(&total); err != nil {
				return fmt.Errorf("skill import count query error: %w", err)
			}
			// the category earlier rows gave each skill, so two rows can't disagree
			given := map[string]string{}
			for _, row := range rows {
				name := strings.ToLower(row.Name)
				earlier, seen := given[name]
				if seen && earlier != "" && row.Category != "" && !strings.EqualFold(earlier, row.Category) {
					fail(row.Row, thunderdome.ImportConflictingValue, "Category")
					continue
				}
				given[name] = row.Category

				category := row.Category
				if err := matchSkillCategory(ctx, tx, organizationID, &category); err != nil {
					return err
				}
				var id, current string
				var unlisted bool
				err := tx.QueryRowContext(ctx,
					`SELECT id, category, unlisted FROM thunderdome.organization_skill
					WHERE organization_id = $1 AND lower(name) = lower($2) AND status <> 'pending';`,
					organizationID, row.Name,
				).Scan(&id, &current, &unlisted)
				switch {
				case errors.Is(err, sql.ErrNoRows):
					if total >= thunderdome.OrganizationSkillMaxPerOrganization {
						fail(row.Row, thunderdome.ImportLimit, row.Name)
						continue
					}
					if _, err := tx.ExecContext(ctx,
						`INSERT INTO thunderdome.organization_skill (organization_id, name, category)
						VALUES ($1, $2, $3);`,
						organizationID, row.Name, category,
					); err != nil {
						return fmt.Errorf("skill import add query error: %w", err)
					}
					total++
					result.Added++
					continue
				case err != nil:
					return fmt.Errorf("skill import query error: %w", err)
				}
				if category == "" {
					category = current
				}
				switch {
				// one only hidden profiles had is new to the catalog
				case unlisted:
					result.Added++
				case category != current:
					result.Updated++
				default:
					result.Unchanged++
					continue
				}
				if _, err := tx.ExecContext(ctx,
					`UPDATE thunderdome.organization_skill SET category = $2, unlisted = FALSE, updated_at = NOW()
					WHERE id = $1;`,
					id, category,
				); err != nil {
					return fmt.Errorf("skill import update query error: %w", err)
				}
			}

			return nil
		})
}

// OrganizationCredentialImport adds the records of the rows as an admin adds them, telling each person. Rows match a
// member on external ID, then email, and those already recorded are left as they are.
func (d *Service) OrganizationCredentialImport(ctx context.Context, actorID string, organizationID string, rows []thunderdome.CredentialImportRow, preview bool) (*thunderdome.ProfileImportResult, error) {
	return d.profileImport(ctx, organizationID, len(rows), preview,
		func(tx *sql.Tx, result *thunderdome.ProfileImportResult, fail func(int, string, string)) error {
			const people = `FROM thunderdome.organization_user ou
				JOIN thunderdome.users u ON u.id = ou.user_id AND u.type <> 'GUEST'
				WHERE ou.organization_id = $1`
			byEmail, err := importLookup(ctx, tx,
				`SELECT lower(u.email), u.id::text, u.name, '' `+people+` AND u.email IS NOT NULL;`, organizationID)
			if err != nil {
				return err
			}
			byExternalID, err := importLookup(ctx, tx,
				`SELECT lower(ou.external_id), u.id::text, u.name, '' `+people+` AND ou.external_id IS NOT NULL;`,
				organizationID)
			if err != nil {
				return err
			}

			for _, row := range rows {
				email, hasEmail := byEmail[strings.ToLower(row.Email)]
				external, hasExternal := byExternalID[strings.ToLower(row.ExternalID)]
				var userID string
				switch {
				case hasExternal && hasEmail && email.id != external.id:
					fail(row.Row, thunderdome.ImportMismatch, row.ExternalID)
					continue
				case hasExternal:
					userID = external.id
				case hasEmail:
					userID = email.id
				default:
					value := row.Email
					if value == "" {
						value = row.ExternalID
					}
					fail(row.Row, thunderdome.ImportUnknownPerson, value)
					continue
				}
				if err := importCredential(ctx, tx, organizationID, actorID, userID, row, result, fail); err != nil {
					return err
				}
			}

			return nil
		})
}

// importCredential adds one record of an import
func importCredential(ctx context.Context, tx *sql.Tx, organizationID string, actorID string, userID string,
	row thunderdome.CredentialImportRow, result *thunderdome.ProfileImportResult, fail func(int, string, string),
) error {
	input := row.Record
	known, err := matchKnownCredential(ctx, tx, organizationID, &input)
	if err != nil {
		return err
	}
	if input.Kind == "" {
		input.Kind = thunderdome.CredentialKinds[0]
	}

	var recorded bool
	var total int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(bool_or(lower(name) = lower($3) AND lower(issuer) = lower($4)
			AND earned_date IS NOT DISTINCT FROM NULLIF($5, '')::date
			AND expiry_date IS NOT DISTINCT FROM NULLIF($6, '')::date), FALSE), count(*)
		FROM thunderdome.organization_member_credential WHERE organization_id = $1 AND user_id = $2;`,
		organizationID, userID, input.Name, input.Issuer, input.EarnedDate, input.ExpiryDate,
	).Scan(&recorded, &total); err != nil {
		return fmt.Errorf("credential import match query error: %w", err)
	}
	if recorded {
		result.Unchanged++
		return nil
	}
	if total >= thunderdome.CredentialMaxPerMember {
		fail(row.Row, thunderdome.ImportLimit, input.Name)
		return nil
	}

	skillIDs := make([]string, 0, len(row.Skills))
	for _, name := range row.Skills {
		var id string
		err := tx.QueryRowContext(ctx,
			`SELECT s.id FROM thunderdome.organization_skill s
			WHERE s.organization_id = $1 AND lower(s.name) = lower($2) AND s.status = 'active'
				AND (NOT s.unlisted OR EXISTS (SELECT 1 FROM thunderdome.organization_member_skill m
					WHERE m.skill_id = s.id AND `+memberSkillShown+`));`,
			organizationID, name,
		).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			fail(row.Row, thunderdome.ImportUnknownSkill, name)
			return nil
		} else if err != nil {
			return fmt.Errorf("credential import skill query error: %w", err)
		}
		if !slices.Contains(skillIDs, id) {
			skillIDs = append(skillIDs, id)
		}
	}

	var id string
	self := actorID == userID
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.organization_member_credential
			(organization_id, user_id, credential_id, kind, name, issuer, earned_date, expiry_date,
			credential_number, url, added_by_admin, admin_record)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::date, NULLIF($8, '')::date, $9, $10, $11, $11)
		RETURNING id;`,
		organizationID, userID, known, input.Kind, input.Name, input.Issuer, input.EarnedDate, input.ExpiryDate,
		input.CredentialNumber, input.URL, !self,
	).Scan(&id); err != nil {
		return fmt.Errorf("credential import add query error: %w", err)
	}
	if err := writeCredentialSkills(ctx, tx, organizationID, userID, id, skillIDs); err != nil {
		return err
	}
	result.Added++
	if self {
		return nil
	}

	return notifyCredentialMember(ctx, tx, organizationID, userID, id, input.Name,
		thunderdome.NotificationTypeOrgCredentialAdded)
}
