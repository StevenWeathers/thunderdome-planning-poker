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

// ReviewWriterCurrent is true while the user, named by an SQL expression, may take part in the review cycle c: still a
// member of its organization, with reviews on where it runs and in the departments they belong to
func ReviewWriterCurrent(c string, user string) string {
	department := `COALESCE(` + c + `.department_id,
		(SELECT department_id FROM thunderdome.team WHERE id = ` + c + `.team_id))`

	return `(EXISTS (SELECT 1 FROM thunderdome.organization_user wm
			WHERE wm.organization_id = ` + c + `.organization_id AND wm.user_id = ` + user + ` AND wm.role <> 'VIEWER')
		AND NOT ` + ReviewsHidden(c+".organization_id", department, c+".team_id") + `
		AND NOT EXISTS (SELECT 1 FROM thunderdome.department_user wd
			JOIN thunderdome.organization_department wo ON wo.id = wd.department_id
				AND wo.organization_id = ` + c + `.organization_id
			JOIN thunderdome.department_hidden_feature wh ON wh.department_id = wo.id AND wh.feature = 'reviews'
			WHERE wd.user_id = ` + user + `))`
}
