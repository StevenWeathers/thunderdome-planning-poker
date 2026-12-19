package db

import "github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

// AudienceRules say who belongs to a team, department or organization, who runs it and whether it has a feature on.
// Their conditions name it a, and use {user} for the user asking. Only these are ever put in a statement.
type AudienceRules struct {
	// Type is team, department or organization
	Type                   string
	Table, Members, Column string
	Admin, Enabled         string
}

// ViewerMember is true when the membership m is read only
const ViewerMember = `m.role = '` + thunderdome.EntityViewerUserType + `'`

const globalAdminCondition = `EXISTS (SELECT 1 FROM thunderdome.users au WHERE au.id = {user} AND au.type = 'ADMIN')`

func orgAdminCondition(organizationID string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.active_organization_user aou WHERE aou.organization_id = ` + organizationID +
		` AND aou.user_id = {user} AND aou.role = 'ADMIN')`
}

// FeatureAudiences are the rules for a feature, from the widest to the narrowest. Turning it off takes it from
// everything under the level that does. The feature is one of thunderdome.ScopeFeatures, never user input.
func FeatureAudiences(feature string) []AudienceRules {
	notHidden := func(table string, column string, owner string) string {
		return `NOT EXISTS (SELECT 1 FROM thunderdome.` + table + ` h WHERE h.` + column + ` = ` + owner +
			` AND h.feature = '` + feature + `')`
	}

	return []AudienceRules{
		{
			Type: "organization", Table: "organization", Members: "active_organization_user", Column: "organization_id",
			Admin:   `(` + globalAdminCondition + ` OR ` + orgAdminCondition("a.id") + `)`,
			Enabled: notHidden("organization_hidden_feature", "organization_id", "a.id"),
		},
		{
			Type: "department", Table: "organization_department", Members: "active_department_user", Column: "department_id",
			Admin: `(` + globalAdminCondition + ` OR ` + orgAdminCondition("a.organization_id") + `
			OR EXISTS (SELECT 1 FROM thunderdome.active_department_user adu
				WHERE adu.department_id = a.id AND adu.user_id = {user} AND adu.role = 'ADMIN'))`,
			Enabled: notHidden("department_hidden_feature", "department_id", "a.id") + ` AND ` +
				notHidden("organization_hidden_feature", "organization_id", "a.organization_id"),
		},
		{
			Type: "team", Table: "team", Members: "active_team_user", Column: "team_id",
			Admin: TeamAdminCondition("a.id", "{user}"),
			Enabled: notHidden("team_hidden_feature", "team_id", "a.id") + ` AND ` +
				notHidden("department_hidden_feature", "department_id", "a.department_id") + ` AND ` +
				notHidden("organization_hidden_feature", "organization_id", `COALESCE(a.organization_id,
				(SELECT od.organization_id FROM thunderdome.organization_department od WHERE od.id = a.department_id))`),
		},
	}
}

// FeedbackLinks selects the reporting links that private feedback can follow, as l, with their role as ro. Those of
// organizations with their structure switched off, and those with a disabled end, are left out.
const FeedbackLinks = `thunderdome.active_reporting_link l
	JOIN thunderdome.organization lo ON lo.id = l.organization_id AND lo.structure_enabled
	JOIN thunderdome.organization_role ro ON ro.id = l.role_id`

// FeedbackLinkCurrent is true of those of FeedbackLinks that haven't ended, where neither the organization nor the
// role's department has private feedback turned off
const FeedbackLinkCurrent = `l.ended_at IS NULL
	AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_hidden_feature h
		WHERE h.organization_id = l.organization_id AND h.feature = '` + thunderdome.ScopeFeaturePrivateFeedback + `')
	AND NOT EXISTS (SELECT 1 FROM thunderdome.department_hidden_feature h
		WHERE h.department_id = ro.department_id AND h.feature = '` + thunderdome.ScopeFeaturePrivateFeedback + `')`

// unbroken is true of a link l when the two it joins have been linked without a break since the time, so that one
// made again doesn't bring back what ending it took away. A link replaced as its role changes is not a break.
func unbroken(since string, kind string) string {
	same := func(other string) string {
		condition := other + `.organization_id = l.organization_id AND ` + other + `.user_id = l.user_id AND ` +
			other + `.lead_id = l.lead_id`
		if kind != "" {
			condition += ` AND ` + other + `.role_kind = '` + kind + `'`
		}

		return condition
	}

	return `NOT EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link e
		WHERE ` + same("e") + ` AND e.ended_at > ` + since + `
			AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link n
				WHERE ` + same("n") + ` AND n.started_at <= e.ended_at AND (n.ended_at IS NULL OR n.ended_at > e.ended_at)))`
}

// SharedFeedbackCurrent is true when the feedback f was shared with the user, named by an SQL expression, and its
// recipient has reported to them without a break since
func SharedFeedbackCurrent(f string, user string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.private_feedback_share sh
		JOIN ` + FeedbackLinks + ` ON l.organization_id = sh.organization_id AND l.lead_id = sh.user_id
		WHERE sh.feedback_id = ` + f + `.id AND sh.user_id = ` + user + ` AND l.user_id = ` + f + `.recipient_id
			AND l.role_kind = 'reporting' AND ` + FeedbackLinkCurrent + ` AND ` + unbroken(f+".created_date", "reporting") + `)`
}

// AboutFeedbackCurrent is true when the feedback or request t is not about someone else, or when the lead, named by
// an SQL expression, has been linked to who it is about without a break since it was made
func AboutFeedbackCurrent(t string, lead string) string {
	return `(` + t + `.about_id IS NULL OR EXISTS (SELECT 1 FROM ` + FeedbackLinks + `
		WHERE ` + FeedbackLinkCurrent + ` AND l.lead_id = ` + lead + ` AND l.user_id = ` + t + `.about_id
			AND l.organization_id = ` + t + `.about_organization_id AND ` + unbroken(t+".created_date", "") + `))`
}
