package db

import "strings"

// SessionDisabled is SQL matching when the user is disabled in what the retro, storyboard or Planning Poker game belongs to,
// with session naming its row and kind being "retro", "storyboard" or "poker". A session belongs to its team or,
// without one, to the projects it is in, where being active in what owns any of them is enough. As with every
// disable, admins of a level above the one they are disabled at are not stopped, and nor are site admins. A user who
// matches may only read the session, and not even that when it has a join code.
func SessionDisabled(kind string, session string, user string) string {
	return strings.NewReplacer("{kind}", kind, "{s}", session, "{user}", user).Replace(`(
		NOT EXISTS (SELECT 1 FROM thunderdome.users au WHERE au.id = {user} AND au.type = 'ADMIN')
		AND CASE WHEN {s}.team_id IS NOT NULL
			THEN EXISTS (SELECT 1 FROM thunderdome.team dt
				LEFT JOIN thunderdome.organization_department dod ON dod.id = dt.department_id
				WHERE dt.id = {s}.team_id AND ` + disabledIn("dt.id", "dt.department_id",
		"COALESCE(dt.organization_id, dod.organization_id)") + `)
			ELSE EXISTS (SELECT 1 FROM thunderdome.project_{kind} dp WHERE dp.{kind}_id = {s}.id)
				AND NOT EXISTS (SELECT 1 FROM thunderdome.project_{kind} dp
					JOIN thunderdome.project p ON p.id = dp.project_id
					LEFT JOIN thunderdome.team dt ON dt.id = p.team_id
					LEFT JOIN thunderdome.organization_department dod
						ON dod.id = COALESCE(p.department_id, dt.department_id)
					WHERE dp.{kind}_id = {s}.id AND NOT ` + disabledIn("p.team_id",
		"COALESCE(p.department_id, dt.department_id)",
		"COALESCE(p.organization_id, dod.organization_id, dt.organization_id)") + `)
			END
	)`)
}

// DisabledInProject is SQL matching when the user is disabled in what owns the project, with the same exceptions for
// admins of a level above as SessionDisabled
func DisabledInProject(project string, user string) string {
	return strings.NewReplacer("{project}", project, "{user}", user).Replace(`EXISTS (SELECT 1 FROM thunderdome.project dp
		LEFT JOIN thunderdome.team dt ON dt.id = dp.team_id
		LEFT JOIN thunderdome.organization_department dod ON dod.id = COALESCE(dp.department_id, dt.department_id)
		WHERE dp.id = {project} AND ` + disabledIn("dp.team_id", "COALESCE(dp.department_id, dt.department_id)",
		"COALESCE(dp.organization_id, dod.organization_id, dt.organization_id)") + `)`)
}

// DisabledInTeam is SQL matching when the user is disabled in the team or above it, with the same exceptions for admins
// of a level above as SessionDisabled
func DisabledInTeam(team string, user string) string {
	return strings.NewReplacer("{team}", team, "{user}", user).Replace(`EXISTS (SELECT 1 FROM thunderdome.team dt
		LEFT JOIN thunderdome.organization_department dod ON dod.id = dt.department_id
		WHERE dt.id = {team} AND ` + disabledIn("dt.id", "dt.department_id",
		"COALESCE(dt.organization_id, dod.organization_id)") + `)`)
}

// DisabledInOrganization is SQL matching when the user is disabled in the organization
func DisabledInOrganization(organization string, user string) string {
	return strings.NewReplacer("{user}", user).Replace(disabledIn("NULL::uuid", "NULL::uuid", organization))
}

// DisabledInDepartment is SQL matching when the user is disabled in the department or its organization, with the
// same exceptions for admins of a level above as SessionDisabled
func DisabledInDepartment(department string, user string) string {
	return strings.NewReplacer("{department}", department, "{user}", user).Replace(`EXISTS (
		SELECT 1 FROM thunderdome.organization_department dd
		WHERE dd.id = {department} AND ` + disabledIn("NULL::uuid", "dd.id", "dd.organization_id") + `)`)
}

// disabledIn is SQL matching when {user} is disabled in the team, or in the department or organization above it
func disabledIn(team string, department string, organization string) string {
	return strings.NewReplacer("{team}", team, "{department}", department, "{organization}", organization).Replace(`(
		EXISTS (SELECT 1 FROM thunderdome.organization_user x
			WHERE x.organization_id = {organization} AND x.user_id = {user} AND x.disabled_date IS NOT NULL)
		OR (EXISTS (SELECT 1 FROM thunderdome.department_user x
				WHERE x.department_id = {department} AND x.user_id = {user} AND x.disabled_date IS NOT NULL)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.active_organization_user a
				WHERE a.organization_id = {organization} AND a.user_id = {user} AND a.role = 'ADMIN'))
		OR (EXISTS (SELECT 1 FROM thunderdome.team_user x
				WHERE x.team_id = {team} AND x.user_id = {user} AND x.disabled_date IS NOT NULL)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.active_organization_user a
				WHERE a.organization_id = {organization} AND a.user_id = {user} AND a.role = 'ADMIN')
			AND NOT EXISTS (SELECT 1 FROM thunderdome.active_department_user a
				WHERE a.department_id = {department} AND a.user_id = {user} AND a.role = 'ADMIN'))
	)`)
}
