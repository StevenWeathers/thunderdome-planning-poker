package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OrganizationCredentialList gets the certifications the organization knows
func (d *Service) OrganizationCredentialList(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) (*thunderdome.OrganizationCredentialList, error) {
	list := &thunderdome.OrganizationCredentialList{Credentials: make([]*thunderdome.OrganizationCredential, 0)}
	admin, err := isOrganizationAdmin(ctx, d.DB, organizationID, viewerID, globalAdmin)
	if err != nil {
		return nil, err
	}
	list.IsAdmin = admin

	rows, err := d.DB.QueryContext(ctx,
		`SELECT id, kind, name, issuer FROM thunderdome.organization_credential
		WHERE organization_id = $1 ORDER BY lower(name), lower(issuer), id;`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization credential list query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		c := &thunderdome.OrganizationCredential{}
		if err := rows.Scan(&c.ID, &c.Kind, &c.Name, &c.Issuer); err != nil {
			return nil, fmt.Errorf("organization credential list scan error: %w", err)
		}
		list.Credentials = append(list.Credentials, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization credential list rows error: %w", err)
	}

	return list, nil
}

// OrganizationCredentialSave adds a known certification, or changes the one with its ID. Records that spell it the same
// but for casing, or that already are it, take its spelling.
func (d *Service) OrganizationCredentialSave(ctx context.Context, organizationID string, c *thunderdome.OrganizationCredential) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		if c.ID == "" {
			var total int
			if err := tx.QueryRowContext(ctx,
				`SELECT count(*) FROM thunderdome.organization_credential WHERE organization_id = $1;`,
				organizationID,
			).Scan(&total); err != nil {
				return fmt.Errorf("organization credential count query error: %w", err)
			}
			if total >= thunderdome.OrganizationCredentialMaxEntries {
				return thunderdome.ErrCredentialLimit
			}
			if err := tx.QueryRowContext(ctx,
				`INSERT INTO thunderdome.organization_credential (organization_id, kind, name, issuer)
				VALUES ($1, $2, $3, $4) RETURNING id;`,
				organizationID, c.Kind, c.Name, c.Issuer,
			).Scan(&c.ID); err != nil {
				return organizationCredentialWriteError("organization credential create", err)
			}
		} else {
			result, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.organization_credential SET kind = $3, name = $4, issuer = $5
				WHERE organization_id = $1 AND id = $2;`,
				organizationID, c.ID, c.Kind, c.Name, c.Issuer,
			)
			if err != nil {
				return organizationCredentialWriteError("organization credential update", err)
			}
			if err := credentialWritten(result); err != nil {
				return err
			}
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization_member_credential
			SET credential_id = $2, kind = $3, name = $4, issuer = $5
			WHERE organization_id = $1 AND (credential_id = $2
				OR (credential_id IS NULL AND lower(name) = lower($4) AND lower(issuer) = lower($5)));`,
			organizationID, c.ID, c.Kind, c.Name, c.Issuer,
		); err != nil {
			return fmt.Errorf("organization credential records query error: %w", err)
		}

		return nil
	})
}

// OrganizationCredentialDelete takes a certification off the known list, records of it stay as they are
func (d *Service) OrganizationCredentialDelete(ctx context.Context, organizationID string, credentialID string) error {
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.organization_credential WHERE organization_id = $1 AND id = $2;`,
		organizationID, credentialID,
	)
	if err != nil {
		return fmt.Errorf("organization credential delete query error: %w", err)
	}

	return credentialWritten(result)
}

func credentialWritten(result sql.Result) error {
	written, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("credential write result error: %w", err)
	}
	if written == 0 {
		return thunderdome.ErrCredentialNotFound
	}

	return nil
}

func organizationCredentialWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrDuplicateOrganizationCredential
	}

	return fmt.Errorf("%s query error: %w", action, err)
}

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// isOrganizationAdmin is whether the user administers the organization, as global admins do
func isOrganizationAdmin(ctx context.Context, q rowQuerier, organizationID string, userID string, globalAdmin bool) (bool, error) {
	if globalAdmin {
		return true, nil
	}
	var admin bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.active_organization_user
		WHERE organization_id = $1 AND user_id = $2 AND role = 'ADMIN');`,
		organizationID, userID,
	).Scan(&admin); err != nil {
		return false, fmt.Errorf("organization admin query error: %w", err)
	}

	return admin, nil
}

// memberCredentials gets the records of a member as a viewer may see them: all of them when the section is visible to
// the viewer, otherwise only those admins always see
func (d *Service) memberCredentials(ctx context.Context, organizationID string, userID string, visible bool, admin bool) ([]*thunderdome.MemberCredential, error) {
	records := make([]*thunderdome.MemberCredential, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT c.id, c.kind, c.name, c.issuer, COALESCE(to_char(c.earned_date, 'YYYY-MM-DD'), ''),
			COALESCE(to_char(c.expiry_date, 'YYYY-MM-DD'), ''), c.credential_number, c.url,
			COALESCE(c.expiry_date < CURRENT_DATE, FALSE), c.verified_at, c.added_by_admin, c.admin_record,
			COALESCE((SELECT jsonb_agg(jsonb_build_object('id', s.id, 'name', s.name) ORDER BY lower(s.name), s.id)
				FROM thunderdome.organization_member_credential_skill cs
				JOIN thunderdome.organization_skill s ON s.id = cs.skill_id
				WHERE cs.member_credential_id = c.id AND s.status <> 'pending'), '[]'::jsonb)
		FROM thunderdome.organization_member_credential c
		WHERE c.organization_id = $1 AND c.user_id = $2 AND ($3 OR ($4 AND c.admin_record))
		ORDER BY c.earned_date DESC NULLS LAST, lower(c.name), c.id;`,
		organizationID, userID, visible, admin,
	)
	if err != nil {
		return nil, fmt.Errorf("member credential list query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		c := &thunderdome.MemberCredential{}
		var verifiedAt sql.NullTime
		var skills []byte
		if err := rows.Scan(&c.ID, &c.Kind, &c.Name, &c.Issuer, &c.EarnedDate, &c.ExpiryDate, &c.CredentialNumber,
			&c.URL, &c.Expired, &verifiedAt, &c.AddedByAdmin, &c.AdminVisible, &skills); err != nil {
			return nil, fmt.Errorf("member credential list scan error: %w", err)
		}
		if verifiedAt.Valid {
			c.VerifiedAt = &verifiedAt.Time
		}
		if err := json.Unmarshal(skills, &c.Skills); err != nil {
			return nil, fmt.Errorf("member credential skills error: %w", err)
		}
		records = append(records, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("member credential list rows error: %w", err)
	}

	return records, nil
}

// matchKnownCredential gives a record the spelling of the certification it names, when the known list has just one
func matchKnownCredential(ctx context.Context, tx *sql.Tx, organizationID string, c *thunderdome.MemberCredentialInput) (sql.NullString, error) {
	var id sql.NullString
	var matches int
	var kind, name, issuer string
	err := tx.QueryRowContext(ctx,
		`SELECT id, kind, name, issuer, count(*) OVER () FROM thunderdome.organization_credential
		WHERE organization_id = $1 AND lower(name) = lower($2) AND ($3 = '' OR lower(issuer) = lower($3)) LIMIT 1;`,
		organizationID, c.Name, c.Issuer,
	).Scan(&id, &kind, &name, &issuer, &matches)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && matches != 1) {
		return sql.NullString{}, nil
	} else if err != nil {
		return id, fmt.Errorf("member credential known query error: %w", err)
	}
	c.Kind, c.Name, c.Issuer = kind, name, issuer

	return id, nil
}

// writeCredentialSkills replaces the skills a record relates to. Only skills the catalog shows can be added, those
// already on the record stay. A member's own unlisted skill counts only where the catalog is open, so that a record
// can't name what would otherwise need approval.
func writeCredentialSkills(ctx context.Context, tx *sql.Tx, organizationID string, userID string, recordID string, skillIDs []string) error {
	ids := make([]string, 0, len(skillIDs))
	for _, id := range skillIDs {
		ids = append(ids, strings.ToLower(id))
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)

	// those waiting for approval aren't listed to be chosen again, so a change leaves them in place
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.organization_member_credential_skill cs
		USING thunderdome.organization_skill s
		WHERE s.id = cs.skill_id AND s.status <> 'pending' AND cs.member_credential_id = $1
			AND NOT cs.skill_id = ANY($2::text[]::uuid[]);`,
		recordID, ids,
	); err != nil {
		return fmt.Errorf("member credential skill clear query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_member_credential_skill (member_credential_id, skill_id)
		SELECT $1::uuid, s.id FROM thunderdome.organization_skill s
		WHERE s.organization_id = $2 AND s.id = ANY($4::text[]::uuid[]) AND s.status = 'active'
			AND (NOT s.unlisted OR EXISTS (SELECT 1 FROM thunderdome.organization_member_skill m
				WHERE m.skill_id = s.id AND (`+memberSkillShown+` OR (m.user_id = $3 AND EXISTS (
				SELECT 1 FROM thunderdome.organization o WHERE o.id = s.organization_id AND o.skills_open_catalog)))))
		ON CONFLICT DO NOTHING;`,
		recordID, organizationID, userID, ids,
	); err != nil {
		return fmt.Errorf("member credential skill add query error: %w", err)
	}

	var kept int
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.organization_member_credential_skill
		WHERE member_credential_id = $1 AND skill_id = ANY($2::text[]::uuid[]);`,
		recordID, ids,
	).Scan(&kept); err != nil {
		return fmt.Errorf("member credential skill count query error: %w", err)
	}
	if kept != len(ids) {
		return thunderdome.ErrCredentialInvalid
	}

	return nil
}

// MemberCredentialAdd adds a record to a member's profile. Members add their own, admins anyone's, who is told.
func (d *Service) MemberCredentialAdd(ctx context.Context, organizationID string, actorID string, userID string, globalAdmin bool, input thunderdome.MemberCredentialInput) (string, error) {
	var id string
	err := inTx(ctx, d.DB, func(tx *sql.Tx) error {
		// locked so that records added at once can't pass the limit
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		self := actorID == userID
		admin, err := isOrganizationAdmin(ctx, tx, organizationID, actorID, globalAdmin)
		if err != nil {
			return err
		}
		var total int
		var member bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_user ou JOIN thunderdome.users u ON u.id = ou.user_id
					WHERE ou.organization_id = $1 AND ou.user_id = $2 AND u.type <> 'GUEST'),
				(SELECT count(*) FROM thunderdome.organization_member_credential
					WHERE organization_id = $1 AND user_id = $2);`,
			organizationID, userID,
		).Scan(&member, &total); err != nil {
			return fmt.Errorf("member credential context query error: %w", err)
		}
		if !member || (!self && !admin) {
			return thunderdome.ErrOrganizationMemberNotFound
		}
		if total >= thunderdome.CredentialMaxPerMember {
			return thunderdome.ErrCredentialLimit
		}

		known, err := matchKnownCredential(ctx, tx, organizationID, &input)
		if err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.organization_member_credential
				(organization_id, user_id, credential_id, kind, name, issuer, earned_date, expiry_date,
				credential_number, url, added_by_admin, admin_record)
			VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::date, NULLIF($8, '')::date, $9, $10, $11, $11)
			RETURNING id;`,
			organizationID, userID, known, input.Kind, input.Name, input.Issuer, input.EarnedDate, input.ExpiryDate,
			input.CredentialNumber, input.URL, !self,
		).Scan(&id); err != nil {
			return fmt.Errorf("member credential add query error: %w", err)
		}
		if err := writeCredentialSkills(ctx, tx, organizationID, userID, id, input.SkillIDs); err != nil {
			return err
		}
		if self {
			return touchMemberProfile(ctx, tx, organizationID, userID)
		}

		return notifyCredentialMember(ctx, tx, organizationID, userID, id, input.Name,
			thunderdome.NotificationTypeOrgCredentialAdded)
	})

	return id, err
}

// notifyCredentialMember tells a member what an admin did with one of their records
func notifyCredentialMember(ctx context.Context, tx *sql.Tx, organizationID string, userID string, recordID string, name string, kind string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, target_id, data)
		SELECT $2::uuid, $3::text, o.id, $4::uuid,
			jsonb_build_object('name', o.name, 'userId', $2::text, 'credential', $5::text)
		FROM thunderdome.organization o WHERE o.id = $1
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL;`,
		organizationID, userID, kind, recordID, name,
	); err != nil {
		return fmt.Errorf("member credential notice query error: %w", err)
	}

	return nil
}

// memberCredentialStateSQL is whether a record is verified, and everything a change to it could change
const memberCredentialStateSQL = `SELECT c.verified_at IS NOT NULL,
	jsonb_build_array(c.kind, c.name, c.issuer, c.earned_date, c.expiry_date, c.credential_number, c.url,
		ARRAY(SELECT skill_id FROM thunderdome.organization_member_credential_skill
			WHERE member_credential_id = c.id ORDER BY skill_id))::text
	FROM thunderdome.organization_member_credential c
	WHERE c.organization_id = $1 AND c.user_id = $2 AND c.id = $3;`

// MemberCredentialUpdate changes a member's own record. A change to a verified one clears the mark and tells admins.
func (d *Service) MemberCredentialUpdate(ctx context.Context, organizationID string, userID string, recordID string, input thunderdome.MemberCredentialInput) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		known, err := matchKnownCredential(ctx, tx, organizationID, &input)
		if err != nil {
			return err
		}

		var verified bool
		var before, after string
		err = tx.QueryRowContext(ctx, memberCredentialStateSQL, organizationID, userID, recordID).Scan(&verified, &before)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrCredentialNotFound
		} else if err != nil {
			return fmt.Errorf("member credential query error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization_member_credential
			SET credential_id = $2, kind = $3, name = $4, issuer = $5, earned_date = NULLIF($6, '')::date,
				expiry_date = NULLIF($7, '')::date, credential_number = $8, url = $9,
				-- a new expiry is warned of again
				reminded_days = CASE WHEN expiry_date IS DISTINCT FROM NULLIF($7, '')::date THEN 0 ELSE reminded_days END
			WHERE id = $1;`,
			recordID, known, input.Kind, input.Name, input.Issuer, input.EarnedDate, input.ExpiryDate,
			input.CredentialNumber, input.URL,
		); err != nil {
			return fmt.Errorf("member credential update query error: %w", err)
		}
		if err := writeCredentialSkills(ctx, tx, organizationID, userID, recordID, input.SkillIDs); err != nil {
			return err
		}
		var still bool
		if err := tx.QueryRowContext(ctx, memberCredentialStateSQL, organizationID, userID, recordID).Scan(&still, &after); err != nil {
			return fmt.Errorf("member credential changed query error: %w", err)
		}
		if before == after {
			return nil
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization_member_credential
			SET verified_at = NULL, verified_by = NULL, updated_at = NOW() WHERE id = $1;`,
			recordID,
		); err != nil {
			return fmt.Errorf("member credential unverify query error: %w", err)
		}
		if verified {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.notification (user_id, type, reference_id, target_id, data)
				SELECT a.user_id, $3::text, o.id, $4::uuid,
					jsonb_build_object('name', o.name, 'userId', $2::text, 'userName', u.name, 'credential', $5::text)
				FROM thunderdome.organization o
				JOIN thunderdome.active_organization_user a ON a.organization_id = o.id AND a.role = 'ADMIN'
				JOIN thunderdome.users u ON u.id = $2::uuid
				WHERE o.id = $1 AND a.user_id <> $2::uuid
				ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id,
					data = EXCLUDED.data, expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL,
					dismissed_date = NULL;`,
				organizationID, userID, thunderdome.NotificationTypeOrgCredentialChanged, recordID, input.Name,
			); err != nil {
				return fmt.Errorf("member credential change notice query error: %w", err)
			}
		}

		return touchMemberProfile(ctx, tx, organizationID, userID)
	})
}

// MemberCredentialDelete removes a record. Members remove their own, admins also those an admin added, and the person
// is told.
func (d *Service) MemberCredentialDelete(ctx context.Context, organizationID string, actorID string, userID string, recordID string, globalAdmin bool) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		self := actorID == userID
		if !self {
			admin, err := isOrganizationAdmin(ctx, tx, organizationID, actorID, globalAdmin)
			if err != nil {
				return err
			}
			if !admin {
				return thunderdome.ErrOrganizationMemberNotFound
			}
		}

		var name string
		err := tx.QueryRowContext(ctx,
			`DELETE FROM thunderdome.organization_member_credential
			WHERE organization_id = $1 AND user_id = $2 AND id = $3 AND ($4 OR added_by_admin)
			RETURNING name;`,
			organizationID, userID, recordID, self,
		).Scan(&name)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrCredentialNotFound
		} else if err != nil {
			return fmt.Errorf("member credential delete query error: %w", err)
		}
		if self {
			return touchMemberProfile(ctx, tx, organizationID, userID)
		}

		return notifyCredentialMember(ctx, tx, organizationID, userID, recordID, name,
			thunderdome.NotificationTypeOrgCredentialRemoved)
	})
}

// MemberCredentialVerify marks a record an admin can see as verified, or takes the mark off
func (d *Service) MemberCredentialVerify(ctx context.Context, organizationID string, actorID string, userID string, recordID string, verified bool) error {
	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization_member_credential m
		SET verified_at = CASE WHEN $4 THEN NOW() END, verified_by = CASE WHEN $4 THEN $5::uuid END,
			admin_record = m.admin_record OR $4
		WHERE m.organization_id = $1 AND m.user_id = $2 AND m.id = $3 AND (m.admin_record OR m.user_id = $5::uuid
			OR NOT EXISTS (SELECT 1 FROM thunderdome.organization_member_profile hp
				WHERE hp.organization_id = m.organization_id AND hp.user_id = m.user_id AND NOT hp.show_credentials));`,
		organizationID, userID, recordID, verified, actorID,
	)
	if err != nil {
		return fmt.Errorf("member credential verify query error: %w", err)
	}

	return credentialWritten(result)
}
