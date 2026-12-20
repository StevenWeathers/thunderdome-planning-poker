package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OrganizationPeopleExport gets who is in an organization and where they sit, each column as the organization's admins
// see it in the app. It is for them alone, the route decides who may ask.
func (d *Service) OrganizationPeopleExport(ctx context.Context, organizationID string) (*thunderdome.OrganizationPeople, error) {
	// read in one transaction, so that the files of an export agree with each other
	tx, err := d.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("organization people export error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	people := &thunderdome.OrganizationPeople{}
	err = tx.QueryRowContext(ctx,
		`SELECT structure_enabled, profiles_enabled FROM thunderdome.organization WHERE id = $1;`, organizationID,
	).Scan(&people.StructureEnabled, &people.ProfilesEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrganizationNotFound
	} else if err != nil {
		return nil, fmt.Errorf("organization people export organization query error: %w", err)
	}

	byID, err := exportMembers(ctx, tx, organizationID, people)
	if err != nil {
		return nil, err
	}
	if err := exportContacts(ctx, tx, organizationID, people, byID); err != nil {
		return nil, err
	}
	if people.Teams, err = exportTeams(ctx, tx, organizationID); err != nil {
		return nil, err
	}
	if people.StructureEnabled {
		if err := exportStructure(ctx, tx, organizationID, people, byID); err != nil {
			return nil, err
		}
	}
	if people.ProfilesEnabled {
		if people.Skills, err = exportSkills(ctx, tx, organizationID); err != nil {
			return nil, err
		}
		if people.Certifications, err = credentialExport(ctx, tx, organizationID); err != nil {
			return nil, err
		}
	}

	return people, nil
}

// exportRows scans each row of a query of an export
func exportRows(ctx context.Context, q querier, name string, scan func(*sql.Rows) error, query string, args ...any) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("organization people export %s query error: %w", name, err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("organization people export %s scan error: %w", name, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("organization people export %s rows error: %w", name, err)
	}

	return nil
}

// exportMembers lists the members, giving them back by their ID. The job title and ask me about line are the
// directory's, which masks what isn't shared and lists no one who is disabled, and the profile is as its page shows it.
func exportMembers(ctx context.Context, q querier, organizationID string, people *thunderdome.OrganizationPeople) (map[string]*thunderdome.OrganizationPerson, error) {
	people.Members = make([]*thunderdome.OrganizationPerson, 0)
	byID := map[string]*thunderdome.OrganizationPerson{}

	err := exportRows(ctx, q, "member", func(rows *sql.Rows) error {
		m := &thunderdome.OrganizationPerson{Roles: make([]string, 0), Contacts: map[string]string{}}
		if err := rows.Scan(&m.UserID, &m.Name, &m.Email, &m.ExternalID, &m.Disabled, &m.Role, &m.JobTitle,
			&m.AskMeAbout, &m.StartDate, &m.Bio); err != nil {
			return err
		}
		people.Members = append(people.Members, m)
		byID[m.UserID] = m

		return nil
	}, directoryEntriesSQL+`
		SELECT u.id, u.name, COALESCE(u.email, ''), COALESCE(ou.external_id, ''), ou.disabled_date IS NOT NULL, ou.role,
			COALESCE(e.title, ''), COALESCE(e.ask_me_about, ''), COALESCE(to_char(p.start_date, 'YYYY-MM-DD'), ''),
			CASE WHEN p.show_bio THEN p.bio ELSE '' END
		FROM scope s
		JOIN thunderdome.organization_user ou ON ou.organization_id = s.organization_id
		JOIN thunderdome.users u ON u.id = ou.user_id AND u.type <> 'GUEST'
		LEFT JOIN entries e ON e.id = ou.user_id
		LEFT JOIN thunderdome.organization_member_profile p ON p.organization_id = ou.organization_id
			AND p.user_id = ou.user_id AND ou.disabled_date IS NULL AND $4::boolean
		ORDER BY lower(u.name), u.id;`,
		organizationID, "", "", people.ProfilesEnabled)

	return byID, err
}

// exportContacts gives members their contact and about values, those hidden from other members included
func exportContacts(ctx context.Context, q querier, organizationID string, people *thunderdome.OrganizationPeople, byID map[string]*thunderdome.OrganizationPerson) error {
	people.ContactFields = make([]string, 0)
	if err := exportRows(ctx, q, "contact field", func(rows *sql.Rows) error {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		people.ContactFields = append(people.ContactFields, name)

		return nil
	}, `SELECT name FROM thunderdome.organization_contact_field WHERE organization_id = $1
		ORDER BY position, lower(name);`, organizationID); err != nil {
		return err
	}

	return exportRows(ctx, q, "contact", func(rows *sql.Rows) error {
		var userID, field, value string
		if err := rows.Scan(&userID, &field, &value); err != nil {
			return err
		}
		if m := byID[userID]; m != nil {
			m.Contacts[field] = value
		}

		return nil
	}, `SELECT c.user_id, f.name, c.value FROM thunderdome.organization_user_contact c
		JOIN thunderdome.organization_contact_field f ON f.id = c.field_id
		WHERE c.organization_id = $1 AND c.value <> '';`, organizationID)
}

// exportTeams lists the memberships of the organization's departments and teams, disabled ones included
func exportTeams(ctx context.Context, q querier, organizationID string) ([]thunderdome.OrganizationPersonTeam, error) {
	teams := make([]thunderdome.OrganizationPersonTeam, 0)

	err := exportRows(ctx, q, "team", func(rows *sql.Rows) error {
		var t thunderdome.OrganizationPersonTeam
		if err := rows.Scan(&t.UserID, &t.Name, &t.Email, &t.ExternalID, &t.OrganizationMember, &t.Department, &t.Team,
			&t.Role, &t.Disabled); err != nil {
			return err
		}
		teams = append(teams, t)

		return nil
	}, `WITH membership AS (
			SELECT du.user_id, od.name AS department, '' AS team, du.role,
				NOT EXISTS (SELECT 1 FROM thunderdome.active_department_user a
					WHERE a.department_id = du.department_id AND a.user_id = du.user_id) AS disabled
			FROM thunderdome.department_user du
			JOIN thunderdome.organization_department od ON od.id = du.department_id
			WHERE od.organization_id = $1
			UNION ALL
			SELECT tu.user_id, COALESCE(od.name, ''), t.name, tu.role,
				NOT EXISTS (SELECT 1 FROM thunderdome.active_team_user a
					WHERE a.team_id = tu.team_id AND a.user_id = tu.user_id)
			FROM thunderdome.team_user tu
			JOIN thunderdome.team t ON t.id = tu.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE COALESCE(t.organization_id, od.organization_id) = $1
		)
		SELECT u.id, u.name, COALESCE(u.email, ''), COALESCE(ou.external_id, ''), ou.user_id IS NOT NULL,
			m.department, m.team, m.role, m.disabled
		FROM membership m
		JOIN thunderdome.users u ON u.id = m.user_id AND u.type <> 'GUEST'
		LEFT JOIN thunderdome.organization_user ou ON ou.organization_id = $1 AND ou.user_id = m.user_id
		ORDER BY lower(u.name), u.id, lower(m.department), lower(m.team);`, organizationID)

	return teams, err
}

// exportStructure gives members their roles and lists the reporting lines in place
func exportStructure(ctx context.Context, q querier, organizationID string, people *thunderdome.OrganizationPeople, byID map[string]*thunderdome.OrganizationPerson) error {
	if err := exportRows(ctx, q, "role", func(rows *sql.Rows) error {
		var userID, name string
		if err := rows.Scan(&userID, &name); err != nil {
			return err
		}
		if m := byID[userID]; m != nil {
			m.Roles = append(m.Roles, name)
		}

		return nil
	}, `SELECT ur.user_id, r.name FROM thunderdome.organization_user_role ur
		JOIN thunderdome.organization_role r ON r.id = ur.role_id
		WHERE ur.organization_id = $1
		ORDER BY ur.user_id, ur.is_primary DESC, r.position, lower(r.name);`, organizationID); err != nil {
		return err
	}

	links, err := reportingLinks(ctx, q, organizationID)
	if err != nil {
		return err
	}
	people.ReportingLines = make([]thunderdome.OrganizationPersonLead, 0, len(links))
	for _, l := range links {
		person, lead := byID[l.UserID], byID[l.LeadID]
		// a guest is at neither end of a line that can be listed
		if person == nil || lead == nil {
			continue
		}
		line := thunderdome.OrganizationPersonLead{
			Person: person.OrganizationPersonRef, Lead: lead.OrganizationPersonRef, LeadRole: l.RoleName,
		}
		if l.RoleKind == thunderdome.OrganizationRoleKindReporting {
			line.Primary = &l.IsPrimary
		}
		people.ReportingLines = append(people.ReportingLines, line)
	}

	return nil
}

// exportSkills lists the skills on the profiles of members who show them, those waiting for approval included, as their
// profile pages show admins
func exportSkills(ctx context.Context, q querier, organizationID string) ([]thunderdome.OrganizationPersonSkill, error) {
	skills := make([]thunderdome.OrganizationPersonSkill, 0)

	err := exportRows(ctx, q, "skill", func(rows *sql.Rows) error {
		var s thunderdome.OrganizationPersonSkill
		var level int
		if err := rows.Scan(&s.UserID, &s.Name, &s.Email, &s.ExternalID, &s.Skill, &level, &s.Mentor,
			&s.Learning); err != nil {
			return err
		}
		s.Level = thunderdome.MemberSkillLevels[level]
		skills = append(skills, s)

		return nil
	}, `SELECT u.id, u.name, COALESCE(u.email, ''), COALESCE(ou.external_id, ''), s.name, m.level, m.mentor, m.learning
		FROM thunderdome.organization_member_skill m
		JOIN thunderdome.organization_skill s ON s.id = m.skill_id
		JOIN thunderdome.active_organization_user ou
			ON ou.organization_id = m.organization_id AND ou.user_id = m.user_id
		JOIN thunderdome.users u ON u.id = m.user_id AND u.type <> 'GUEST'
		WHERE m.organization_id = $1 AND `+memberSkillShown+`
		ORDER BY lower(u.name), u.id, m.learning, m.level DESC, lower(s.name), s.id;`, organizationID)

	return skills, err
}
