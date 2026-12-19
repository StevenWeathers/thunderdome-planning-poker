package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// seedContactFields gives a new organization the default contact fields
func seedContactFields(ctx context.Context, tx *sql.Tx, organizationID string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_contact_field (organization_id, name, type, position)
		SELECT $1, name, type, position FROM thunderdome.organization_contact_field_default;`,
		organizationID,
	); err != nil {
		return fmt.Errorf("organization contact field seed query error: %v", err)
	}

	return nil
}

// OrganizationContactFieldList gets the contact fields of an organization in the order its admins gave them
func (d *OrganizationService) OrganizationContactFieldList(ctx context.Context, organizationID string) ([]*thunderdome.ContactField, error) {
	fields := make([]*thunderdome.ContactField, 0)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT id, organization_id, name, type, position, visibility, member_editable, section
		FROM thunderdome.organization_contact_field WHERE organization_id = $1
		ORDER BY position, lower(name);`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization contact field list query error: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		f := &thunderdome.ContactField{}
		if err := rows.Scan(&f.ID, &f.OrganizationID, &f.Name, &f.Type, &f.Position, &f.Visibility, &f.MemberEditable, &f.Section); err != nil {
			return nil, fmt.Errorf("organization contact field list scan error: %v", err)
		}
		fields = append(fields, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization contact field list rows error: %v", err)
	}

	return fields, nil
}

func contactFieldWriteError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrContactFieldNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrDuplicateContactField
	}

	return fmt.Errorf("%s query error: %v", action, err)
}

// OrganizationContactFieldSave adds a field to the end of the list, or changes the one with its ID
func (d *OrganizationService) OrganizationContactFieldSave(ctx context.Context, field *thunderdome.ContactField) error {
	if thunderdome.ReservedContactFieldName(field.Name) {
		return thunderdome.ErrContactFieldReserved
	}

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		// keeps fields added at once from passing the limit or sharing a position
		if err := lockOrganization(ctx, tx, field.OrganizationID, "FOR UPDATE"); err != nil {
			return err
		}
		if field.ID != "" {
			err := tx.QueryRowContext(ctx,
				`UPDATE thunderdome.organization_contact_field
				SET name = $3, type = $4, visibility = $5, member_editable = $6,
					section = COALESCE(NULLIF($7, ''), section), updated_at = CURRENT_TIMESTAMP
				WHERE organization_id = $1 AND id = $2 RETURNING position, section;`,
				field.OrganizationID, field.ID, field.Name, field.Type, field.Visibility, field.MemberEditable,
				field.Section,
			).Scan(&field.Position, &field.Section)
			if err != nil {
				return contactFieldWriteError("organization contact field update", err)
			}
			return nil
		}

		var count, last int
		if err := tx.QueryRowContext(ctx,
			`SELECT count(*), COALESCE(max(position), 0) FROM thunderdome.organization_contact_field WHERE organization_id = $1;`,
			field.OrganizationID,
		).Scan(&count, &last); err != nil {
			return fmt.Errorf("organization contact field count query error: %v", err)
		}
		if count >= thunderdome.ContactFieldMaxPerOrganization {
			return thunderdome.ErrContactFieldLimit
		}
		field.Position = last + 1
		err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.organization_contact_field
				(organization_id, name, type, position, visibility, member_editable, section)
			VALUES ($1, $2, $3, $4, $5, $6, COALESCE(NULLIF($7, ''), 'contact')) RETURNING id, section;`,
			field.OrganizationID, field.Name, field.Type, field.Position, field.Visibility, field.MemberEditable,
			field.Section,
		).Scan(&field.ID, &field.Section)
		if err != nil {
			return contactFieldWriteError("organization contact field create", err)
		}
		return nil
	})
}

// OrganizationContactFieldDelete removes a field and the values members have for it
func (d *OrganizationService) OrganizationContactFieldDelete(ctx context.Context, organizationID string, fieldID string) error {
	var id string
	err := d.DB.QueryRowContext(ctx,
		`DELETE FROM thunderdome.organization_contact_field WHERE organization_id = $1 AND id = $2 RETURNING id;`,
		organizationID, fieldID,
	).Scan(&id)
	if err != nil {
		return contactFieldWriteError("organization contact field delete", err)
	}

	return nil
}

// OrganizationContactFieldReorder puts the fields in the order given, IDs of other organizations are ignored
func (d *OrganizationService) OrganizationContactFieldReorder(ctx context.Context, organizationID string, fieldIDs []string) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization_contact_field f
		SET position = o.position, updated_at = CURRENT_TIMESTAMP
		FROM unnest($2::text[]::uuid[]) WITH ORDINALITY AS o(id, position)
		WHERE f.organization_id = $1 AND f.id = o.id;`,
		organizationID, fieldIDs,
	); err != nil {
		return fmt.Errorf("organization contact field reorder query error: %v", err)
	}

	return nil
}

// OrganizationMemberContacts gets a member's contact details for that member or an admin of the organization
func (d *OrganizationService) OrganizationMemberContacts(ctx context.Context, organizationID string, userID string, admin bool) (*thunderdome.MemberContacts, error) {
	contacts := &thunderdome.MemberContacts{Fields: make([]thunderdome.MemberContact, 0), IsAdmin: admin}
	var externalID string
	err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(external_id, '') FROM thunderdome.organization_user WHERE organization_id = $1 AND user_id = $2;`,
		organizationID, userID,
	).Scan(&externalID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrganizationMemberNotFound
	} else if err != nil {
		return nil, fmt.Errorf("organization member contacts member query error: %v", err)
	}
	if admin {
		contacts.ExternalID = externalID
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT f.id, f.organization_id, f.name, f.type, f.position, f.visibility, f.member_editable, f.section,
			COALESCE(c.value, ''), COALESCE(c.hidden, FALSE), COALESCE(u.name, ''), c.updated_at
		FROM thunderdome.organization_contact_field f
		LEFT JOIN thunderdome.organization_user_contact c ON c.organization_id = f.organization_id
			AND c.field_id = f.id AND c.user_id = $2
		LEFT JOIN thunderdome.users u ON u.id = c.updated_by
		WHERE f.organization_id = $1
		ORDER BY f.position, lower(f.name);`,
		organizationID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization member contacts query error: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var c thunderdome.MemberContact
		var updatedAt sql.NullTime
		if err := rows.Scan(&c.ID, &c.OrganizationID, &c.Name, &c.Type, &c.Position, &c.Visibility, &c.MemberEditable,
			&c.Section, &c.Value, &c.Hidden, &c.UpdatedByName, &updatedAt); err != nil {
			return nil, fmt.Errorf("organization member contacts scan error: %v", err)
		}
		if updatedAt.Valid {
			c.UpdatedAt = &updatedAt.Time
		}
		c.Editable = admin || c.MemberEditable
		contacts.Fields = append(contacts.Fields, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization member contacts rows error: %v", err)
	}

	return contacts, nil
}

// OrganizationMemberContactsSave changes a member's contact details. Unless an admin does, only fields members may
// edit can be changed, and the external ID can't.
func (d *OrganizationService) OrganizationMemberContactsSave(ctx context.Context, actorID string, organizationID string, userID string, admin bool, update thunderdome.MemberContactUpdate) error {
	if !admin && update.ExternalID != nil {
		return thunderdome.ErrContactFieldLocked
	}

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		var member string
		err := tx.QueryRowContext(ctx,
			`SELECT user_id FROM thunderdome.organization_user WHERE organization_id = $1 AND user_id = $2;`,
			organizationID, userID,
		).Scan(&member)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrOrganizationMemberNotFound
		} else if err != nil {
			return fmt.Errorf("organization member contacts member query error: %v", err)
		}

		for _, change := range update.Fields {
			var fieldType, stored string
			var editable bool
			err := tx.QueryRowContext(ctx,
				`SELECT f.type, f.member_editable, COALESCE(c.value, '')
				FROM thunderdome.organization_contact_field f
				LEFT JOIN thunderdome.organization_user_contact c ON c.organization_id = f.organization_id
					AND c.field_id = f.id AND c.user_id = $3
				WHERE f.organization_id = $1 AND f.id = $2;`,
				organizationID, change.FieldID, userID,
			).Scan(&fieldType, &editable, &stored)
			if err != nil {
				return contactFieldWriteError("organization member contact field", err)
			}
			if !admin && !editable {
				return thunderdome.ErrContactFieldLocked
			}
			// a value stored under looser rules doesn't stop the rest from being saved
			value := change.Value
			if value != stored {
				value = thunderdome.NormalizeContactValue(fieldType, value)
				if !thunderdome.ValidContactValue(fieldType, value) {
					return thunderdome.ErrContactValueInvalid
				}
			}
			// hiding is the member's choice, an admin saving keeps what they chose
			if err := saveContact(ctx, tx, organizationID, userID, change.FieldID, actorID, value,
				change.Hidden, actorID == userID); err != nil {
				return err
			}
		}
		if update.ExternalID == nil {
			return nil
		}

		return saveExternalID(ctx, tx, organizationID, userID, strings.TrimSpace(*update.ExternalID))
	})
}

// saveContact stores a value, noting who changed it only when something did
func saveContact(ctx context.Context, tx *sql.Tx, organizationID string, userID string, fieldID string, actorID string, value string, hidden bool, setHidden bool) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_user_contact AS c
			(organization_id, user_id, field_id, value, hidden, updated_by)
		SELECT $1, $2, $3, $4::text, $6 AND $7, NULLIF($5::text, '')::uuid
		WHERE $4::text <> '' OR ($6 AND $7) OR EXISTS (SELECT 1 FROM thunderdome.organization_user_contact
			WHERE organization_id = $1 AND user_id = $2 AND field_id = $3)
		ON CONFLICT (organization_id, user_id, field_id) DO UPDATE
		SET value = EXCLUDED.value, hidden = CASE WHEN $7 THEN $6 ELSE c.hidden END,
			updated_by = EXCLUDED.updated_by, updated_at = CURRENT_TIMESTAMP
		WHERE c.value <> EXCLUDED.value OR ($7 AND c.hidden <> $6);`,
		organizationID, userID, fieldID, value, actorID, hidden, setHidden,
	); err != nil {
		return fmt.Errorf("organization member contact save query error: %v", err)
	}

	return nil
}

func saveExternalID(ctx context.Context, tx *sql.Tx, organizationID string, userID string, externalID string) error {
	if !thunderdome.ValidContactValue(thunderdome.ContactFieldText, externalID) ||
		len([]rune(externalID)) > thunderdome.ExternalIDMaxLength {
		return thunderdome.ErrContactValueInvalid
	}
	_, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.organization_user SET external_id = NULLIF($3::text, ''), updated_date = NOW()
		WHERE organization_id = $1 AND user_id = $2 AND external_id IS DISTINCT FROM NULLIF($3::text, '');`,
		organizationID, userID, externalID,
	)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrDuplicateExternalID
	} else if err != nil {
		return fmt.Errorf("organization external id query error: %v", err)
	}

	return nil
}

// addDirectoryContacts gives each entry the contact details the viewer may see: nothing unless they belong to the
// organization of the scope, and never to a guest
func addDirectoryContacts(ctx context.Context, db *sql.DB, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool, entries []*thunderdome.DirectoryEntry) error {
	var organizationID string
	var member, admin, editable, about, aboutEditable bool
	err := db.QueryRowContext(ctx,
		`SELECT o.id, COALESCE(ou.user_id IS NOT NULL AND u.type <> 'GUEST', FALSE), COALESCE(ou.role = 'ADMIN', FALSE),
			EXISTS (SELECT 1 FROM thunderdome.organization_contact_field f
				WHERE f.organization_id = o.id AND f.member_editable AND f.section = 'contact'),
			EXISTS (SELECT 1 FROM thunderdome.organization_contact_field f
				WHERE f.organization_id = o.id AND f.section = 'about'),
			EXISTS (SELECT 1 FROM thunderdome.organization_contact_field f
				WHERE f.organization_id = o.id AND f.member_editable AND f.section = 'about')
		FROM thunderdome.organization o
		LEFT JOIN thunderdome.active_organization_user ou ON ou.organization_id = o.id AND ou.user_id = $3
		LEFT JOIN thunderdome.users u ON u.id = ou.user_id
		WHERE o.id = CASE WHEN $2::text = '' THEN NULLIF($1::text, '')::uuid ELSE (
			SELECT COALESCE(t.organization_id, od.organization_id)
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = NULLIF($2, '')::uuid
		) END;`,
		scope.OrganizationID, scope.TeamID, viewerID,
	).Scan(&organizationID, &member, &admin, &editable, &about, &aboutEditable)
	// a team outside an organization has no contact details
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !member && !globalAdmin) {
		return nil
	} else if err != nil {
		return fmt.Errorf("directory contacts viewer query error: %w", err)
	}
	admin = admin || globalAdmin

	ids := make([]string, 0, len(entries))
	byID := map[string]*thunderdome.DirectoryEntry{}
	for _, e := range entries {
		ids = append(ids, e.ID)
		byID[e.ID] = e
	}
	rows, err := db.QueryContext(ctx,
		`SELECT ou.user_id, COALESCE(f.id::text, ''), COALESCE(f.name, ''), COALESCE(f.type, ''), COALESCE(c.value, ''),
			COALESCE(f.section, '')
		FROM thunderdome.active_organization_user ou
		LEFT JOIN thunderdome.organization_user_contact c ON c.organization_id = ou.organization_id
			AND c.user_id = ou.user_id AND c.value <> ''
		LEFT JOIN thunderdome.organization_contact_field f ON f.id = c.field_id
			AND ($3::boolean OR ou.user_id = $4 OR (f.visibility = 'members' AND NOT (c.hidden AND f.member_editable)))
		WHERE ou.organization_id = $1 AND ou.user_id = ANY($2::text[]::uuid[])
		ORDER BY ou.user_id, f.position, lower(f.name);`,
		organizationID, ids, admin, viewerID,
	)
	if err != nil {
		return fmt.Errorf("directory contacts query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var userID string
		var c thunderdome.DirectoryContact
		if err := rows.Scan(&userID, &c.FieldID, &c.Name, &c.Type, &c.Value, &c.Section); err != nil {
			return fmt.Errorf("directory contacts scan error: %w", err)
		}
		e := byID[userID]
		if e == nil {
			continue
		}
		e.CanEditContacts = admin || (userID == viewerID && editable)
		e.CanEditAbout = about && (admin || (userID == viewerID && aboutEditable))
		if c.FieldID != "" {
			e.Contacts = append(e.Contacts, c)
		}
	}

	return rows.Err()
}
