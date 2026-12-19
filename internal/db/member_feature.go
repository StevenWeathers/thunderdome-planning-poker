package db

import "github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

// MemberTeams selects the teams of a user that are in an organization, both named by SQL expressions
func MemberTeams(user string, org string) string {
	return `SELECT gt.id FROM thunderdome.active_team_user gu JOIN thunderdome.team gt ON gt.id = gu.team_id
		LEFT JOIN thunderdome.organization_department gd ON gd.id = gt.department_id
		WHERE gu.user_id = ` + user + ` AND COALESCE(gt.organization_id, gd.organization_id) = ` + org
}

// MemberDepartments selects the departments of a user that are in an organization
func MemberDepartments(user string, org string) string {
	return `SELECT gd.id FROM thunderdome.active_department_user gu
		JOIN thunderdome.organization_department gd ON gd.id = gu.department_id
		WHERE gu.user_id = ` + user + ` AND gd.organization_id = ` + org
}

// MemberHasFeature is true while the user is a member of the organization with the feature turned off neither by it
// nor by a department or team of theirs in it
func MemberHasFeature(feature string, user string, org string) string {
	hidden := func(table string, column string, owners string) string {
		return `NOT EXISTS (SELECT 1 FROM thunderdome.` + table + ` h WHERE h.feature = '` + feature +
			`' AND h.` + column + ` IN (` + owners + `))`
	}

	return `(EXISTS (SELECT 1 FROM thunderdome.active_organization_user gm
			WHERE gm.organization_id = ` + org + ` AND gm.user_id = ` + user + `)
		AND ` + hidden("organization_hidden_feature", "organization_id", org) + `
		AND ` + hidden("department_hidden_feature", "department_id", MemberDepartments(user, org)+
		` UNION SELECT gt.department_id FROM thunderdome.team gt WHERE gt.id IN (`+MemberTeams(user, org)+`)`) + `
		AND ` + hidden("team_hidden_feature", "team_id", MemberTeams(user, org)) + `)`
}

// GoalReadable is true of the goal g that the user can see: their own, one of someone who reports to them, or one
// shared widely enough. Being an admin shows nothing.
func GoalReadable(g string, user string) string {
	return `(` + MemberHasFeature(thunderdome.ScopeFeatureGoals, g+".user_id", g+".organization_id") + `
		AND EXISTS (SELECT 1 FROM thunderdome.active_organization_user gv
			WHERE gv.organization_id = ` + g + `.organization_id AND gv.user_id = ` + user + `)
		AND (` + g + `.user_id = ` + user + `
			OR EXISTS (SELECT 1 FROM ` + FeedbackLinks + `
				WHERE l.organization_id = ` + g + `.organization_id AND l.user_id = ` + g + `.user_id
					AND l.lead_id = ` + user + ` AND l.role_kind = 'reporting' AND l.ended_at IS NULL)
			OR ` + g + `.visibility = '` + thunderdome.GoalVisibleToOrganization + `'
			OR (` + g + `.visibility = '` + thunderdome.GoalVisibleToTeam + `' AND EXISTS (
				SELECT 1 FROM thunderdome.active_team_user mine WHERE mine.user_id = ` + user + `
					AND mine.team_id IN (` + MemberTeams(g+".user_id", g+".organization_id") + `)))))`
}
