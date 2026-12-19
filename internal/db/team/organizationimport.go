package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// errImportNotSaved rolls an import back, for a preview or a file with errors
var errImportNotSaved = errors.New("import not saved")

type importRole struct {
	id, name, kind string
}

type importRoleOption struct {
	importRole
	departmentID string
}

// importRoleBook finds the role a file means by a name, which departments may share
type importRoleBook struct {
	roles map[string][]importRoleOption
	// departments are those each member is in
	departments map[string]map[string]bool
}

// options gets the organization role of that name, or else those of the person's departments, and why there are none
func (b *importRoleBook) options(name string, userID string) ([]importRole, string) {
	found := b.roles[strings.ToLower(name)]
	if len(found) == 0 {
		return nil, thunderdome.ImportUnknownRole
	}
	var mine []importRole
	for _, o := range found {
		if o.departmentID == "" || b.departments[userID][o.departmentID] {
			mine = append(mine, o.importRole)
		}
	}
	if len(mine) == 0 {
		return nil, thunderdome.ImportNotInDepartment
	}

	return mine, ""
}

// includes is whether the person is in the department of the role
func (b *importRoleBook) includes(name string, roleID string, userID string) bool {
	return slices.ContainsFunc(b.roles[strings.ToLower(name)], func(o importRoleOption) bool {
		return o.id == roleID && (o.departmentID == "" || b.departments[userID][o.departmentID])
	})
}

func importRoleLookup(ctx context.Context, tx *sql.Tx, organizationID string) (*importRoleBook, error) {
	book := &importRoleBook{roles: map[string][]importRoleOption{}, departments: map[string]map[string]bool{}}
	rows, err := tx.QueryContext(ctx,
		`SELECT lower(name), id::text, name, kind, COALESCE(department_id::text, '') FROM thunderdome.organization_role
		WHERE organization_id = $1 ORDER BY id;`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("organization import roles query error: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var o importRoleOption
		if err := rows.Scan(&key, &o.id, &o.name, &o.kind, &o.departmentID); err != nil {
			return nil, fmt.Errorf("organization import roles scan error: %v", err)
		}
		book.roles[key] = append(book.roles[key], o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization import roles rows error: %v", err)
	}

	members, err := tx.QueryContext(ctx,
		`SELECT du.user_id::text, du.department_id::text FROM thunderdome.department_user du
		JOIN thunderdome.organization_department d ON d.id = du.department_id
		WHERE d.organization_id = $1;`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("organization import departments query error: %v", err)
	}
	defer members.Close()
	for members.Next() {
		var userID, departmentID string
		if err := members.Scan(&userID, &departmentID); err != nil {
			return nil, fmt.Errorf("organization import departments scan error: %v", err)
		}
		if book.departments[userID] == nil {
			book.departments[userID] = map[string]bool{}
		}
		book.departments[userID][departmentID] = true
	}

	return book, members.Err()
}

// OrganizationReportingImport adds the roles and reporting links of the rows, all of them or none. Nothing is
// removed. A preview makes the same changes and takes them back, so what it reports is what saving would do.
func (d *OrganizationService) OrganizationReportingImport(ctx context.Context, actorID string, organizationID string, rows []thunderdome.OrganizationReportingRow, preview bool) (*thunderdome.OrganizationImportResult, error) {
	result := &thunderdome.OrganizationImportResult{}

	err := inTx(ctx, d.DB, func(tx *sql.Tx) error {
		*result = thunderdome.OrganizationImportResult{
			Rows: len(rows), Errors: make([]thunderdome.OrganizationImportError, 0), IgnoredColumns: make([]string, 0),
		}
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		members, err := importLookup(ctx, tx,
			`SELECT lower(u.email), u.id::text, u.name, '' FROM thunderdome.organization_user ou
			JOIN thunderdome.users u ON u.id = ou.user_id
			WHERE ou.organization_id = $1 AND u.email IS NOT NULL;`, organizationID)
		if err != nil {
			return err
		}
		roles, err := importRoleLookup(ctx, tx, organizationID)
		if err != nil {
			return err
		}

		fail := func(row int, code string, value string) {
			result.Errors = append(result.Errors, thunderdome.OrganizationImportError{Row: row, Code: code, Value: value})
		}

		matched, err := matchRows(ctx, tx, actorID, organizationID, rows, members, result, fail)
		if err != nil {
			return err
		}
		// roles first, as a lead may be given theirs on a later row
		if err := importRoles(ctx, tx, actorID, organizationID, rows, matched, roles, result, fail); err != nil {
			return err
		}
		affected, err := importLinks(ctx, tx, actorID, organizationID, rows, matched, members, roles, result, fail)
		if err != nil {
			return err
		}
		slices.SortStableFunc(result.Errors, func(a, b thunderdome.OrganizationImportError) int { return a.Row - b.Row })
		if preview || len(result.Errors) > 0 {
			return errImportNotSaved
		}
		result.Applied = true

		return notifyStructure(ctx, tx, organizationID, actorID, thunderdome.NotificationTypeOrgReportingChanged, affected)
	})
	if err != nil && !errors.Is(err, errImportNotSaved) {
		return nil, err
	}

	return result, nil
}

// importLookup reads the members or roles of an organization by the name a file gives them
func importLookup(ctx context.Context, tx *sql.Tx, query string, organizationID string) (map[string]importRole, error) {
	found := map[string]importRole{}
	rows, err := tx.QueryContext(ctx, query, organizationID)
	if err != nil {
		return nil, fmt.Errorf("organization import lookup query error: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var item importRole
		if err := rows.Scan(&key, &item.id, &item.name, &item.kind); err != nil {
			return nil, fmt.Errorf("organization import lookup scan error: %v", err)
		}
		found[key] = item
	}

	return found, rows.Err()
}

// importRoles gives members the roles listed for them, the first becoming their primary one
func importRoles(ctx context.Context, tx *sql.Tx, actorID string, organizationID string, rows []thunderdome.OrganizationReportingRow,
	matched []string, roles *importRoleBook, result *thunderdome.OrganizationImportResult,
	fail func(int, string, string)) error {
	changed := map[string]bool{}
	primarySet := map[string]bool{}
	for index, row := range rows {
		member := importRole{id: matched[index]}
		if member.id == "" {
			continue
		}
		for i, name := range row.Roles {
			options, code := roles.options(name, member.id)
			if len(options) > 1 {
				code = thunderdome.ImportAmbiguousRole
			}
			if code != "" {
				fail(row.Row, code, name)
				continue
			}
			role := options[0]
			added, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id)
				VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;`,
				organizationID, member.id, role.id,
			)
			if err != nil {
				return fmt.Errorf("organization import role insert query error: %v", err)
			}
			if n, _ := added.RowsAffected(); n > 0 {
				changed[member.id] = true
			}
			if i != 0 || primarySet[member.id] {
				continue
			}
			primarySet[member.id] = true
			var primary bool
			if err := tx.QueryRowContext(ctx,
				`SELECT is_primary FROM thunderdome.organization_user_role
				WHERE organization_id = $1 AND user_id = $2 AND role_id = $3;`,
				organizationID, member.id, role.id,
			).Scan(&primary); err != nil {
				return fmt.Errorf("organization import primary role query error: %v", err)
			}
			if primary {
				continue
			}
			changed[member.id] = true
			// two statements, as a member can't have two primary roles even for a moment
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.organization_user_role SET is_primary = FALSE
				WHERE organization_id = $1 AND user_id = $2 AND is_primary;`,
				organizationID, member.id,
			); err != nil {
				return fmt.Errorf("organization import primary role query error: %v", err)
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.organization_user_role SET is_primary = TRUE
				WHERE organization_id = $1 AND user_id = $2 AND role_id = $3;`,
				organizationID, member.id, role.id,
			); err != nil {
				return fmt.Errorf("organization import primary role query error: %v", err)
			}
		}
	}

	result.RoleChanges = len(changed)
	for userID := range changed {
		if err := logStructure(ctx, tx, organizationID, actorID, thunderdome.StructureMemberRolesChanged, userID, ""); err != nil {
			return err
		}
	}

	return nil
}

// importLinks links members to their leads and gives the people on the ends of what changed
func importLinks(ctx context.Context, tx *sql.Tx, actorID string, organizationID string, rows []thunderdome.OrganizationReportingRow,
	matched []string, members map[string]importRole, roles *importRoleBook, result *thunderdome.OrganizationImportResult,
	fail func(int, string, string)) ([]string, error) {
	affected := []string{}
	primaryRows := map[string]bool{}
	for index, row := range rows {
		member := importRole{id: matched[index]}
		if member.id == "" || (row.LeadEmail == "" && row.LeadRole == "") {
			continue
		}
		if row.LeadEmail == "" {
			fail(row.Row, thunderdome.ImportMissingLead, "")
			continue
		}
		if row.LeadRole == "" {
			fail(row.Row, thunderdome.ImportMissingLeadRole, "")
			continue
		}
		lead, ok := members[strings.ToLower(row.LeadEmail)]
		if !ok {
			fail(row.Row, thunderdome.ImportUnknownPerson, row.LeadEmail)
			continue
		}
		if lead.id == member.id {
			fail(row.Row, thunderdome.ImportSelf, row.Email)
			continue
		}
		options, code := roles.options(row.LeadRole, lead.id)
		if len(options) > 1 {
			// of roles sharing a name, the one the lead holds is meant
			held, err := heldRoles(ctx, tx, organizationID, lead.id, options)
			if err != nil {
				return nil, err
			}
			if len(held) > 1 {
				code = thunderdome.ImportAmbiguousRole
			} else if len(held) == 1 {
				options = held
			}
		}
		if code != "" {
			fail(row.Row, code, row.LeadRole)
			continue
		}
		role := options[0]
		if !roles.includes(role.name, role.id, member.id) {
			fail(row.Row, thunderdome.ImportNotInDepartment, row.Email)
			continue
		}

		var holds bool
		var linkID sql.NullString
		var linkPrimary sql.NullBool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_user_role
					WHERE organization_id = $1 AND user_id = $3 AND role_id = $4), l.id, l.is_primary
			FROM (SELECT 1) one
			LEFT JOIN thunderdome.organization_reporting_link l ON l.organization_id = $1 AND l.user_id = $2
				AND l.lead_id = $3 AND l.role_id = $4 AND l.ended_at IS NULL;`,
			organizationID, member.id, lead.id, role.id,
		).Scan(&holds, &linkID, &linkPrimary); err != nil {
			return nil, fmt.Errorf("organization import link query error: %v", err)
		}
		if !holds {
			fail(row.Row, thunderdome.ImportLeadWithoutRole, row.LeadRole)
			continue
		}

		reporting := role.kind == thunderdome.OrganizationRoleKindReporting
		primary := reporting && row.Primary != nil && *row.Primary
		if primary {
			if primaryRows[member.id] {
				fail(row.Row, thunderdome.ImportSecondPrimary, row.Email)
				continue
			}
			primaryRows[member.id] = true
		}
		// a link already in place only changes when it is to become the primary one
		if linkID.Valid && (!primary || linkPrimary.Bool) {
			continue
		}
		// no line is started with someone disabled, one already there is left as it is
		if !linkID.Valid {
			var active int
			if err := tx.QueryRowContext(ctx,
				`SELECT count(*) FROM thunderdome.active_organization_user
				WHERE organization_id = $1 AND user_id = ANY($2::text[]::uuid[]);`,
				organizationID, []string{member.id, lead.id},
			).Scan(&active); err != nil {
				return nil, fmt.Errorf("organization import member query error: %v", err)
			}
			if active != 2 {
				fail(row.Row, thunderdome.ImportUnknownPerson, row.LeadEmail)
				continue
			}
		}
		if reporting && !linkID.Valid {
			loop, err := reportsTo(ctx, tx, organizationID, lead.id, member.id)
			if err != nil {
				return nil, err
			}
			if loop {
				fail(row.Row, thunderdome.ImportLoop, row.LeadEmail)
				continue
			}
		}
		if primary {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.organization_reporting_link SET is_primary = FALSE
				WHERE organization_id = $1 AND user_id = $2 AND ended_at IS NULL AND is_primary;`,
				organizationID, member.id,
			); err != nil {
				return nil, fmt.Errorf("organization import primary query error: %v", err)
			}
		}

		action := thunderdome.StructureLinkAdded
		if linkID.Valid {
			action = thunderdome.StructureLinkPrimary
			result.PrimaryChanged++
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.organization_reporting_link SET is_primary = TRUE WHERE id = $1;`, linkID.String,
			); err != nil {
				return nil, fmt.Errorf("organization import primary query error: %v", err)
			}
		} else {
			result.LinksAdded++
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.organization_reporting_link
					(organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
				VALUES ($1, $2, $3, $4, $5, $6, $7 AND NOT EXISTS (
					SELECT 1 FROM thunderdome.organization_reporting_link
					WHERE organization_id = $1 AND user_id = $2 AND ended_at IS NULL AND is_primary));`,
				organizationID, member.id, lead.id, role.id, role.name, role.kind, reporting,
			); err != nil {
				return nil, fmt.Errorf("organization import link insert query error: %v", err)
			}
		}
		if err := logStructureLink(ctx, tx, organizationID, actorID, action, member.id, lead.id, role.name); err != nil {
			return nil, err
		}
		affected = append(affected, member.id, lead.id)
	}

	return affected, nil
}

// heldRoles gets those of the roles the person holds
func heldRoles(ctx context.Context, tx *sql.Tx, organizationID string, userID string, options []importRole) ([]importRole, error) {
	var held []importRole
	for _, o := range options {
		var holds bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_user_role
			WHERE organization_id = $1 AND user_id = $2 AND role_id = $3);`,
			organizationID, userID, o.id,
		).Scan(&holds); err != nil {
			return nil, fmt.Errorf("organization import held role query error: %v", err)
		}
		if holds {
			held = append(held, o)
		}
	}

	return held, nil
}

// matchRows finds the member of each row, by external ID and then email, and saves the external ID and contact
// details the row holds. Rows without a member are given an empty ID.
func matchRows(ctx context.Context, tx *sql.Tx, actorID string, organizationID string, rows []thunderdome.OrganizationReportingRow,
	members map[string]importRole, result *thunderdome.OrganizationImportResult, fail func(int, string, string)) ([]string, error) {
	externalIDs, err := importLookup(ctx, tx,
		`SELECT lower(external_id), user_id::text, external_id, '' FROM thunderdome.organization_user
		WHERE organization_id = $1 AND external_id IS NOT NULL;`, organizationID)
	if err != nil {
		return nil, err
	}
	// the name of a contact field's entry is its ID, its kind the type of value it holds
	fields, err := importLookup(ctx, tx,
		`SELECT lower(name), id::text, name, type FROM thunderdome.organization_contact_field
		WHERE organization_id = $1;`, organizationID)
	if err != nil {
		return nil, err
	}
	// what each member has now, by ID
	current := map[string]string{}
	for key, m := range externalIDs {
		current[m.id] = key
	}

	matched := make([]string, len(rows))
	changed := map[string]bool{}
	// what earlier rows gave each member, so two rows can't disagree
	given := map[string]string{}
	ignored := map[string]bool{}
	for index, row := range rows {
		byEmail, hasEmail := members[strings.ToLower(row.Email)]
		byExternal, hasExternal := externalIDs[strings.ToLower(row.ExternalID)]
		userID := ""
		switch {
		case row.ExternalID != "" && hasExternal:
			if hasEmail && byEmail.id != byExternal.id {
				fail(row.Row, thunderdome.ImportMismatch, row.ExternalID)
				continue
			}
			userID = byExternal.id
		case row.Email != "" && hasEmail:
			userID = byEmail.id
		default:
			value := row.Email
			if value == "" {
				value = row.ExternalID
			}
			fail(row.Row, thunderdome.ImportUnknownPerson, value)
			continue
		}
		matched[index] = userID

		// whether an earlier row gave the member something else for the same thing
		conflicts := func(what string, value string) bool {
			key := userID + "/" + what
			earlier, seen := given[key]
			given[key] = value
			return seen && earlier != value
		}

		if row.ExternalID != "" {
			switch {
			case len([]rune(row.ExternalID)) > thunderdome.ExternalIDMaxLength:
				fail(row.Row, thunderdome.ImportInvalidValue, "External ID")
			case conflicts("external", strings.ToLower(row.ExternalID)):
				fail(row.Row, thunderdome.ImportConflictingValue, "External ID")
			case !hasExternal || byExternal.name != row.ExternalID:
				if err := saveExternalID(ctx, tx, organizationID, userID, row.ExternalID); err != nil {
					return nil, err
				}
				delete(externalIDs, current[userID])
				current[userID] = strings.ToLower(row.ExternalID)
				externalIDs[current[userID]] = importRole{id: userID, name: row.ExternalID}
				changed[userID] = true
			}
		}

		for name, value := range row.Contacts {
			field, ok := fields[strings.ToLower(name)]
			if !ok {
				ignored[name] = true
				continue
			}
			var stored string
			if err := tx.QueryRowContext(ctx,
				`SELECT COALESCE((SELECT value FROM thunderdome.organization_user_contact
				WHERE organization_id = $1 AND user_id = $2 AND field_id = $3), '');`,
				organizationID, userID, field.id,
			).Scan(&stored); err != nil {
				return nil, fmt.Errorf("organization import contact query error: %v", err)
			}
			// an export holds values as they are stored, even ones the rules would now refuse
			if value != stored {
				value = thunderdome.NormalizeContactValue(field.kind, value)
				if !thunderdome.ValidContactValue(field.kind, value) {
					fail(row.Row, thunderdome.ImportInvalidValue, field.name)
					continue
				}
			}
			if conflicts(field.id, value) {
				fail(row.Row, thunderdome.ImportConflictingValue, field.name)
				continue
			}
			if value == stored {
				continue
			}
			if err := saveContact(ctx, tx, organizationID, userID, field.id, actorID, value, false, false); err != nil {
				return nil, err
			}
			changed[userID] = true
		}
	}
	result.ContactChanges = len(changed)
	result.IgnoredColumns = slices.AppendSeq(result.IgnoredColumns, maps.Keys(ignored))
	slices.Sort(result.IgnoredColumns)

	return matched, nil
}

// OrganizationReportingExport gets the names of the contact fields and every member with an email or external ID,
// one row for each of their leads, as an import reads it
func (d *OrganizationService) OrganizationReportingExport(ctx context.Context, organizationID string) ([]string, []thunderdome.OrganizationReportingRow, error) {
	fields, err := d.OrganizationContactFieldList(ctx, organizationID)
	if err != nil {
		return nil, nil, err
	}
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.Name)
	}

	result := make([]thunderdome.OrganizationReportingRow, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT COALESCE(u.email, ''), u.name,
			COALESCE((SELECT string_agg(r.name, E'\n' ORDER BY ur.is_primary DESC, r.position, lower(r.name))
				FROM thunderdome.organization_user_role ur
				JOIN thunderdome.organization_role r ON r.id = ur.role_id
				WHERE ur.organization_id = ou.organization_id AND ur.user_id = ou.user_id), ''),
			COALESCE(lead.email, ''), COALESCE(r.name, l.role_name, ''), l.is_primary, l.role_kind,
			COALESCE(ou.external_id, ''),
			COALESCE((SELECT jsonb_object_agg(f.name, c.value) FROM thunderdome.organization_user_contact c
				JOIN thunderdome.organization_contact_field f ON f.id = c.field_id
				WHERE c.organization_id = ou.organization_id AND c.user_id = ou.user_id AND c.value <> ''), '{}')
		FROM thunderdome.organization_user ou
		JOIN thunderdome.users u ON u.id = ou.user_id
		LEFT JOIN thunderdome.organization_reporting_link l ON l.organization_id = ou.organization_id
			AND l.user_id = ou.user_id AND l.ended_at IS NULL
		LEFT JOIN thunderdome.users lead ON lead.id = l.lead_id
		LEFT JOIN thunderdome.organization_role r ON r.id = l.role_id
		WHERE ou.organization_id = $1 AND (u.email IS NOT NULL OR ou.external_id IS NOT NULL)
		ORDER BY lower(u.name), lower(u.email), l.is_primary DESC, lower(lead.email);`,
		organizationID,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("organization reporting export query error: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var row thunderdome.OrganizationReportingRow
		var roles string
		var primary sql.NullBool
		var kind sql.NullString
		var contacts []byte
		if err := rows.Scan(&row.Email, &row.Name, &roles, &row.LeadEmail, &row.LeadRole, &primary, &kind,
			&row.ExternalID, &contacts); err != nil {
			return nil, nil, fmt.Errorf("organization reporting export scan error: %v", err)
		}
		if err := json.Unmarshal(contacts, &row.Contacts); err != nil {
			return nil, nil, fmt.Errorf("organization reporting export contacts error: %v", err)
		}
		if roles != "" {
			row.Roles = strings.Split(roles, "\n")
		}
		// a lead without an email can't be named in a file
		if row.LeadEmail == "" {
			row.LeadRole = ""
		} else if kind.String == thunderdome.OrganizationRoleKindReporting {
			row.Primary = &primary.Bool
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("organization reporting export rows error: %v", err)
	}

	return names, result, nil
}

// OrganizationReportingSuggestions gets who team admins could lead: the other members of their teams who have no
// primary lead yet. Suggestions that would make a loop are left out.
func (d *OrganizationService) OrganizationReportingSuggestions(ctx context.Context, organizationID string) ([]*thunderdome.OrganizationReportingSuggestion, error) {
	links, err := reportingLinks(ctx, d.DB, organizationID)
	if err != nil {
		return nil, err
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT m.user_id, mu.name, a.user_id, au.name, min(t.name)
		FROM thunderdome.team t
		JOIN thunderdome.active_team_user a ON a.team_id = t.id AND a.role = 'ADMIN'
		JOIN thunderdome.active_team_user m ON m.team_id = t.id AND m.role <> 'ADMIN'
		JOIN thunderdome.active_organization_user ao ON ao.organization_id = $1 AND ao.user_id = a.user_id
		JOIN thunderdome.active_organization_user mo ON mo.organization_id = $1 AND mo.user_id = m.user_id
		JOIN thunderdome.users au ON au.id = a.user_id
		JOIN thunderdome.users mu ON mu.id = m.user_id
		WHERE (t.organization_id = $1 OR t.department_id IN
				(SELECT id FROM thunderdome.organization_department WHERE organization_id = $1))
			AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link l
				WHERE l.organization_id = $1 AND l.user_id = m.user_id AND l.ended_at IS NULL AND l.is_primary)
		GROUP BY m.user_id, mu.name, a.user_id, au.name
		ORDER BY lower(au.name), a.user_id, lower(mu.name), m.user_id;`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization reporting suggestions query error: %v", err)
	}
	defer rows.Close()

	suggestions := make([]*thunderdome.OrganizationReportingSuggestion, 0)
	for rows.Next() {
		s := &thunderdome.OrganizationReportingSuggestion{}
		if err := rows.Scan(&s.UserID, &s.UserName, &s.LeadID, &s.LeadName, &s.TeamName); err != nil {
			return nil, fmt.Errorf("organization reporting suggestions scan error: %v", err)
		}
		if withLineAbove(map[string]bool{s.LeadID: true}, links)[s.UserID] {
			continue
		}
		if len(suggestions) < thunderdome.OrganizationReportingSuggestionMax {
			suggestions = append(suggestions, s)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization reporting suggestions rows error: %v", err)
	}

	return suggestions, nil
}
