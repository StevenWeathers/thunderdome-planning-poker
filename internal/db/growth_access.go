package db

import "github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

// Who sees and rates someone's growth in an organization, each named by an SQL expression. Being an admin shows
// nothing, and a former lead loses what they had.

// growthLink is true while the reader is linked to the subject by a line whose role meets the condition
func growthLink(org string, subject string, reader string, condition string) string {
	return `EXISTS (SELECT 1 FROM ` + FeedbackLinks + `
		WHERE l.organization_id = ` + org + ` AND l.user_id = ` + subject + ` AND l.lead_id = ` + reader + `
			AND l.ended_at IS NULL AND ` + condition + `)`
}

// growthRole is true of a role that may write reviews of the subject, a department's reaching only its department
func growthRole(subject string) string {
	return `(ro.can_write_reviews AND (ro.department_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.active_department_user rd
		WHERE rd.department_id = ro.department_id AND rd.user_id = ` + subject + `)))`
}

// GrowthReadable is true where the reader can see the subject's ratings and growth plan: their own, or that of someone
// who reports to them or whose reviews their role lets them write. Both need the feature.
func GrowthReadable(org string, subject string, reader string) string {
	return `(` + MemberHasFeature(thunderdome.ScopeFeatureGrowth, subject, org) + `
		AND ` + MemberHasFeature(thunderdome.ScopeFeatureGrowth, reader, org) + `
		AND (` + subject + ` = ` + reader + ` OR ` +
		growthLink(org, subject, reader, `(l.role_kind = 'reporting' OR `+growthRole(subject)+`)`) + `))`
}

// GrowthRater is true where the reader can add their rating of the subject
func GrowthRater(org string, subject string, reader string) string {
	return `(` + subject + ` <> ` + reader + ` AND ` + GrowthReadable(org, subject, reader) + `
		AND ` + growthLink(org, subject, reader, growthRole(subject)) + `)`
}
