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
	return `EXISTS (SELECT 1 FROM thunderdome.organization_user aou WHERE aou.organization_id = ` + organizationID +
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
			Type: "organization", Table: "organization", Members: "organization_user", Column: "organization_id",
			Admin:   `(` + globalAdminCondition + ` OR ` + orgAdminCondition("a.id") + `)`,
			Enabled: notHidden("organization_hidden_feature", "organization_id", "a.id"),
		},
		{
			Type: "department", Table: "organization_department", Members: "department_user", Column: "department_id",
			Admin: `(` + globalAdminCondition + ` OR ` + orgAdminCondition("a.organization_id") + `
			OR EXISTS (SELECT 1 FROM thunderdome.department_user adu
				WHERE adu.department_id = a.id AND adu.user_id = {user} AND adu.role = 'ADMIN'))`,
			Enabled: notHidden("department_hidden_feature", "department_id", "a.id") + ` AND ` +
				notHidden("organization_hidden_feature", "organization_id", "a.organization_id"),
		},
		{
			Type: "team", Table: "team", Members: "team_user", Column: "team_id",
			Admin: TeamAdminCondition("a.id", "{user}"),
			Enabled: notHidden("team_hidden_feature", "team_id", "a.id") + ` AND ` +
				notHidden("department_hidden_feature", "department_id", "a.department_id") + ` AND ` +
				notHidden("organization_hidden_feature", "organization_id", `COALESCE(a.organization_id,
				(SELECT od.organization_id FROM thunderdome.organization_department od WHERE od.id = a.department_id))`),
		},
	}
}

// FeedbackLinks selects the reporting links that private feedback can follow, as l, with their role as ro. Those of
// organizations with their structure switched off are left out.
const FeedbackLinks = `thunderdome.organization_reporting_link l
	JOIN thunderdome.organization lo ON lo.id = l.organization_id AND lo.structure_enabled
	JOIN thunderdome.organization_role ro ON ro.id = l.role_id`

// FeedbackLinkCurrent is true of those of FeedbackLinks that haven't ended, where neither the organization nor the
// role's department has private feedback turned off
const FeedbackLinkCurrent = `l.ended_at IS NULL
	AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_hidden_feature h
		WHERE h.organization_id = l.organization_id AND h.feature = '` + thunderdome.ScopeFeaturePrivateFeedback + `')
	AND NOT EXISTS (SELECT 1 FROM thunderdome.department_hidden_feature h
		WHERE h.department_id = ro.department_id AND h.feature = '` + thunderdome.ScopeFeaturePrivateFeedback + `')`
