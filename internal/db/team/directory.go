package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// DirectoryProfileGet gets what a user shares in directories, nothing is shared until they fill it in
func (d *Service) DirectoryProfileGet(ctx context.Context, userID string) (*thunderdome.DirectoryProfile, error) {
	profile := &thunderdome.DirectoryProfile{Skills: make([]string, 0)}
	var skills []byte

	err := d.DB.QueryRowContext(ctx,
		`SELECT to_jsonb(skills), timezone, ask_me_about, show_title, show_skills, show_timezone, show_ask_me_about
		FROM thunderdome.user_directory_profile WHERE user_id = $1;`,
		userID,
	).Scan(&skills, &profile.Timezone, &profile.AskMeAbout,
		&profile.ShowTitle, &profile.ShowSkills, &profile.ShowTimezone, &profile.ShowAskMeAbout)
	if errors.Is(err, sql.ErrNoRows) {
		return profile, nil
	}
	if err != nil {
		return nil, fmt.Errorf("directory profile get query error: %w", err)
	}
	if err := json.Unmarshal(skills, &profile.Skills); err != nil {
		return nil, fmt.Errorf("directory profile get skills error: %w", err)
	}

	return profile, nil
}

// DirectoryProfileSave replaces what a user shares in directories
func (d *Service) DirectoryProfileSave(ctx context.Context, userID string, p *thunderdome.DirectoryProfile) error {
	skills, err := json.Marshal(append(make([]string, 0, len(p.Skills)), p.Skills...))
	if err != nil {
		return fmt.Errorf("directory profile save skills error: %w", err)
	}

	_, err = d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.user_directory_profile
			(user_id, skills, timezone, ask_me_about, show_title, show_skills, show_timezone, show_ask_me_about)
		VALUES ($1, ARRAY(SELECT jsonb_array_elements_text($2::jsonb)), $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id) DO UPDATE SET
			skills = EXCLUDED.skills, timezone = EXCLUDED.timezone, ask_me_about = EXCLUDED.ask_me_about,
			show_title = EXCLUDED.show_title, show_skills = EXCLUDED.show_skills,
			show_timezone = EXCLUDED.show_timezone, show_ask_me_about = EXCLUDED.show_ask_me_about,
			updated_at = CURRENT_TIMESTAMP;`,
		userID, string(skills), p.Timezone, p.AskMeAbout,
		p.ShowTitle, p.ShowSkills, p.ShowTimezone, p.ShowAskMeAbout,
	)
	if err != nil {
		return fmt.Errorf("directory profile save query error: %w", err)
	}

	return nil
}

// directoryEntriesSQL joins the people of a scope to their profile, masking every field the person has not chosen to
// share, so filters read the masked columns and can't reveal anything hidden.
//
// Arguments are $1 organization, $2 department and $3 team IDs, an empty string being unused. A team takes
// precedence, then a department (which must belong to the organization), then the organization.
const directoryEntriesSQL = `
WITH scope AS (
	SELECT
		NULLIF($1::text, '')::uuid AS organization_id,
		NULLIF($2::text, '')::uuid AS department_id,
		NULLIF($3::text, '')::uuid AS team_id
), scope_organization AS (
	SELECT CASE WHEN s.team_id IS NULL THEN s.organization_id ELSE (
		SELECT COALESCE(t.organization_id, od.organization_id)
		FROM thunderdome.team t
		LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
		WHERE t.id = s.team_id
	) END AS id
	FROM scope s
), scope_teams AS (
	SELECT t.id, t.name
	FROM thunderdome.team t
	LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
	CROSS JOIN scope s
	WHERE CASE
		WHEN s.team_id IS NOT NULL THEN t.id = s.team_id
		WHEN s.department_id IS NOT NULL THEN t.department_id = s.department_id AND od.organization_id = s.organization_id
		ELSE COALESCE(t.organization_id, od.organization_id) = s.organization_id
	END
), members AS (
	SELECT tu.user_id, st.id AS team_id, st.name AS team_name, tu.title, 1 AS rank
	FROM thunderdome.team_user tu
	JOIN scope_teams st ON st.id = tu.team_id
	UNION ALL
	SELECT du.user_id, NULL::uuid, NULL::text, du.title, 2
	FROM thunderdome.department_user du
	JOIN thunderdome.organization_department od ON od.id = du.department_id
	CROSS JOIN scope s
	WHERE s.team_id IS NULL AND CASE
		WHEN s.department_id IS NOT NULL THEN du.department_id = s.department_id AND od.organization_id = s.organization_id
		ELSE od.organization_id = s.organization_id
	END
	UNION ALL
	SELECT ou.user_id, NULL::uuid, NULL::text, ou.title, 3
	FROM thunderdome.organization_user ou
	CROSS JOIN scope s
	WHERE s.team_id IS NULL AND s.department_id IS NULL AND ou.organization_id = s.organization_id
), entries AS (
	SELECT u.id, u.name, u.avatar, COALESCE(u.picture, '') AS picture, COALESCE(u.email, '') AS email,
		CASE WHEN p.show_title AND (so.id IS NULL OR om.user_id IS NOT NULL) THEN COALESCE((array_agg(m.title ORDER BY m.rank) FILTER (WHERE m.title <> ''))[1], '')
			ELSE '' END AS title,
		-- org roles can't be hidden
		COALESCE((
			SELECT r.name FROM thunderdome.organization_user_role ur
			JOIN thunderdome.organization_role r ON r.id = ur.role_id
			WHERE ur.organization_id = (SELECT id FROM scope_organization) AND ur.user_id = u.id AND ur.is_primary
				AND EXISTS (SELECT 1 FROM thunderdome.organization o WHERE o.id = ur.organization_id AND o.structure_enabled)
		), '') AS org_role,
		-- as with "ask me about" below, within an organization they come from their profile there
		CASE
			WHEN so.id IS NULL THEN CASE WHEN p.show_skills THEN p.skills ELSE '{}'::text[] END
			WHEN o.profiles_enabled AND COALESCE(mp.show_skills, TRUE) THEN ARRAY(
				SELECT s.name::text FROM thunderdome.organization_member_skill ms
				JOIN thunderdome.organization_skill s ON s.id = ms.skill_id
				WHERE ms.organization_id = om.organization_id AND ms.user_id = om.user_id
					AND NOT ms.learning AND s.status <> 'pending'
				ORDER BY ms.level DESC, lower(s.name))
			ELSE '{}'::text[]
		END AS skills,
		CASE WHEN p.show_timezone AND (so.id IS NULL OR om.user_id IS NOT NULL) THEN p.timezone ELSE '' END AS timezone,
		-- within an organization it comes from their profile there, outside one from their account
		CASE
			WHEN so.id IS NULL THEN CASE WHEN p.show_ask_me_about THEN p.ask_me_about ELSE '' END
			WHEN o.profiles_enabled AND mp.show_ask_me_about THEN mp.ask_me_about
			ELSE ''
		END AS ask_me_about,
		COALESCE(jsonb_agg(DISTINCT jsonb_build_object('id', m.team_id, 'name', m.team_name))
			FILTER (WHERE m.team_id IS NOT NULL), '[]'::jsonb) AS teams,
		COALESCE(array_agg(DISTINCT m.team_id) FILTER (WHERE m.team_id IS NOT NULL), '{}'::uuid[]) AS team_ids
	FROM members m
	JOIN thunderdome.users u ON u.id = m.user_id
	LEFT JOIN thunderdome.user_directory_profile p ON p.user_id = u.id
	CROSS JOIN scope_organization so
	-- someone on an organization's team without belonging to it shows only their name and avatar
	LEFT JOIN thunderdome.organization_user om ON om.organization_id = so.id AND om.user_id = u.id
	LEFT JOIN thunderdome.organization o ON o.id = om.organization_id
	LEFT JOIN thunderdome.organization_member_profile mp
		ON mp.organization_id = om.organization_id AND mp.user_id = om.user_id
	GROUP BY u.id, p.user_id, so.id, om.organization_id, om.user_id, o.id, mp.organization_id, mp.user_id
)`

// escapeLike escapes LIKE wildcards so a search term matches literally
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// DirectoryList lists the people in a scope with what they chose to share, filtered by the given search
func (d *Service) DirectoryList(ctx context.Context, scope thunderdome.DirectoryScope, filter thunderdome.DirectoryFilter) ([]*thunderdome.DirectoryEntry, error) {
	entries := make([]*thunderdome.DirectoryEntry, 0)

	rows, err := d.DB.QueryContext(ctx,
		directoryEntriesSQL+`
		SELECT e.id, e.name, e.avatar, e.picture, e.email, e.title, e.org_role, to_jsonb(e.skills), e.timezone, e.ask_me_about, e.teams
		FROM entries e
		WHERE ($4::text = '' OR e.name ILIKE '%' || $4 || '%' ESCAPE '\'
				OR e.title ILIKE '%' || $4 || '%' ESCAPE '\'
				OR e.org_role ILIKE '%' || $4 || '%' ESCAPE '\'
				OR e.ask_me_about ILIKE '%' || $4 || '%' ESCAPE '\'
				OR EXISTS (SELECT 1 FROM unnest(e.skills) s WHERE s ILIKE '%' || $4 || '%' ESCAPE '\'))
			AND ($5::text = '' OR EXISTS (SELECT 1 FROM unnest(e.skills) s WHERE lower(s) = lower($5)))
			AND ($6::text = '' OR NULLIF($6, '')::uuid = ANY(e.team_ids))
			AND (cardinality($8::text[]) = 0 OR e.id = ANY($8::text[]::uuid[]))
		ORDER BY lower(e.name), e.id
		LIMIT $7;`,
		scope.OrganizationID, scope.DepartmentID, scope.TeamID,
		escapeLike(filter.Query), filter.Skill, filter.TeamID, thunderdome.DirectoryMaxEntries,
		append([]string{}, filter.IDs...),
	)
	if err != nil {
		return nil, fmt.Errorf("directory list query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		e := &thunderdome.DirectoryEntry{
			Skills: make([]string, 0), Teams: make([]thunderdome.DirectoryTeam, 0),
			Contacts: make([]thunderdome.DirectoryContact, 0),
		}
		var email string
		var skills, teams []byte
		if err := rows.Scan(&e.ID, &e.Name, &e.Avatar, &e.PictureURL, &email, &e.Title, &e.OrgRole,
			&skills, &e.Timezone, &e.AskMeAbout, &teams); err != nil {
			return nil, fmt.Errorf("directory list scan error: %w", err)
		}
		e.GravatarHash = db.CreateGravatarHash(email)
		if err := json.Unmarshal(skills, &e.Skills); err != nil {
			return nil, fmt.Errorf("directory list skills error: %w", err)
		}
		if err := json.Unmarshal(teams, &e.Teams); err != nil {
			return nil, fmt.Errorf("directory list teams error: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("directory list rows error: %w", err)
	}
	if filter.ViewerID != "" && len(entries) > 0 {
		if err := addDirectoryContacts(ctx, d.DB, scope, filter.ViewerID, filter.ViewerGlobalAdmin, entries); err != nil {
			return nil, err
		}
	}

	return entries, nil
}

// DirectorySkills lists the skills members of a scope share, most common first
func (d *Service) DirectorySkills(ctx context.Context, scope thunderdome.DirectoryScope) ([]*thunderdome.DirectorySkill, error) {
	skills := make([]*thunderdome.DirectorySkill, 0)

	rows, err := d.DB.QueryContext(ctx,
		directoryEntriesSQL+`
		SELECT min(s), count(DISTINCT e.id)
		FROM entries e, unnest(e.skills) s
		GROUP BY lower(s)
		ORDER BY count(DISTINCT e.id) DESC, lower(s)
		LIMIT 200;`,
		scope.OrganizationID, scope.DepartmentID, scope.TeamID,
	)
	if err != nil {
		return nil, fmt.Errorf("directory skills query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		skill := &thunderdome.DirectorySkill{}
		if err := rows.Scan(&skill.Name, &skill.Count); err != nil {
			return nil, fmt.Errorf("directory skills scan error: %w", err)
		}
		skills = append(skills, skill)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("directory skills rows error: %w", err)
	}

	return skills, nil
}
