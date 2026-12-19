package db

// ReviewsHidden is true where the organization, department or team, each named by an SQL expression, has reviews
// turned off
func ReviewsHidden(organization string, department string, team string) string {
	return `(EXISTS (SELECT 1 FROM thunderdome.organization_hidden_feature
			WHERE organization_id = ` + organization + ` AND feature = 'reviews')
		OR EXISTS (SELECT 1 FROM thunderdome.department_hidden_feature
			WHERE department_id = ` + department + ` AND feature = 'reviews')
		OR EXISTS (SELECT 1 FROM thunderdome.team_hidden_feature
			WHERE team_id = ` + team + ` AND feature = 'reviews'))`
}

// ReviewProjectMember is true of those on the project, each named by an SQL expression, who take part in its peer
// reviews: its own users, its team, and the teams taking part in it. Viewers only look on.
func ReviewProjectMember(project string, user string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.project pm WHERE pm.id = ` + project + ` AND (
		EXISTS (SELECT 1 FROM thunderdome.active_project_user pu
			WHERE pu.project_id = pm.id AND pu.user_id = ` + user + ` AND pu.role <> 'VIEWER')
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user pt
			WHERE pt.team_id = pm.team_id AND pt.user_id = ` + user + ` AND pt.role <> 'VIEWER')
		OR EXISTS (SELECT 1 FROM thunderdome.project_team jt
			JOIN thunderdome.team jm ON jm.id = jt.team_id AND ` + ProjectTeamEligible("pm", "jm") + `
			JOIN thunderdome.active_team_user ju ON ju.team_id = jt.team_id AND ju.user_id = ` + user + ` AND ju.role <> 'VIEWER'
			WHERE jt.project_id = pm.id)))`
}

// ReviewMember is true while the user, named by an SQL expression, belongs to where the review cycle c is: a member of
// its organization, or for a project outside any organization, still on the project. Those disabled in the department
// or team it is of, or that owns its project, don't belong. Viewers only look on.
func ReviewMember(c string, user string) string {
	project := `FROM thunderdome.project p LEFT JOIN thunderdome.team t ON t.id = p.team_id
		WHERE p.id = ` + c + `.project_id`
	department := `COALESCE(` + c + `.department_id,
		(SELECT department_id FROM thunderdome.team WHERE id = ` + c + `.team_id),
		(SELECT COALESCE(p.department_id, t.department_id) ` + project + `))`
	team := `COALESCE(` + c + `.team_id, (SELECT p.team_id ` + project + `))`
	// a membership that isn't among the active ones
	disabled := func(table string, active string, column string, id string) string {
		return `EXISTS (SELECT 1 FROM ` + table + ` x WHERE x.` + column + ` = ` + id + ` AND x.user_id = ` + user + `
			AND NOT EXISTS (SELECT 1 FROM ` + active + ` a WHERE a.` + column + ` = x.` + column + ` AND a.user_id = x.user_id))`
	}

	return `(NOT ` + disabled("thunderdome.department_user", "thunderdome.active_department_user",
		"department_id", department) + `
		AND NOT ` + disabled("thunderdome.team_user", "thunderdome.active_team_user", "team_id", team) + `
		AND (EXISTS (SELECT 1 FROM thunderdome.active_organization_user wm
			WHERE wm.organization_id = ` + c + `.organization_id AND wm.user_id = ` + user + ` AND wm.role <> 'VIEWER')
		OR (` + c + `.organization_id IS NULL AND (
			EXISTS (SELECT 1 FROM thunderdome.active_project_user ou
				WHERE ou.project_id = ` + c + `.project_id AND ou.user_id = ` + user + ` AND ou.role <> 'VIEWER')
			OR EXISTS (SELECT 1 FROM thunderdome.project op
				JOIN thunderdome.active_team_user ot ON ot.team_id = op.team_id
				WHERE op.id = ` + c + `.project_id AND ot.user_id = ` + user + ` AND ot.role <> 'VIEWER')))))`
}

// ReviewWriterCurrent is true while the user, named by an SQL expression, may take part in the review cycle c: still
// belonging there, with reviews on where it runs and in the departments they belong to
func ReviewWriterCurrent(c string, user string) string {
	department := `COALESCE(` + c + `.department_id,
		(SELECT department_id FROM thunderdome.team WHERE id = ` + c + `.team_id))`

	return `(` + ReviewMember(c, user) + `
		AND NOT ` + ReviewsHidden(c+".organization_id", department, c+".team_id") + `
		AND NOT EXISTS (SELECT 1 FROM thunderdome.department_user wd
			JOIN thunderdome.organization_department wo ON wo.id = wd.department_id
				AND wo.organization_id = ` + c + `.organization_id
			JOIN thunderdome.department_hidden_feature wh ON wh.department_id = wo.id AND wh.feature = 'reviews'
			WHERE wd.user_id = ` + user + `))`
}

// ProjectTeamEligible is the condition for team t to take part in project p: an organization project takes any team of
// the organization, with or without a department, and a department project takes the department's teams.
func ProjectTeamEligible(p string, t string) string {
	return `(` + p + `.team_id IS NULL AND (
		(` + p + `.department_id IS NOT NULL AND ` + t + `.department_id = ` + p + `.department_id)
		OR (` + p + `.department_id IS NULL AND ` + p + `.organization_id = COALESCE(` + t + `.organization_id,
			(SELECT organization_id FROM thunderdome.organization_department WHERE id = ` + t + `.department_id)))
	))`
}
