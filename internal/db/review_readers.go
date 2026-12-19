package db

// Who reads the results of the review cycle c about a subject, each named by an SQL expression. They rest on the
// reporting lines as they are now, so a former lead loses what they didn't write.

// reviewLinks selects the reporting and support links now in place in the cycle's organization, as l with their role
// as r
func reviewLinks(c string) string {
	return `thunderdome.organization_reporting_link l
		JOIN thunderdome.organization o ON o.id = l.organization_id AND o.structure_enabled
		JOIN thunderdome.organization_role r ON r.id = l.role_id
		WHERE l.organization_id = ` + c + `.organization_id AND l.ended_at IS NULL`
}

// reviewHistory is true of a link l in place without a break since the cycle was set up, or granted the history
func reviewHistory(c string) string {
	since := c + ".created_date"

	return `(l.review_history OR (EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link es
		WHERE es.organization_id = l.organization_id AND es.user_id = l.user_id AND es.lead_id = l.lead_id
			AND es.role_kind = l.role_kind
			AND es.started_at <= ` + since + ` AND (es.ended_at IS NULL OR es.ended_at > ` + since + `))
		AND ((l.role_kind = 'reporting' AND ` + unbroken(since, "reporting") + `)
			OR (l.role_kind = 'support' AND ` + unbroken(since, "support") + `))))`
}

// reviewSharingLead is true of anyone the subject now reports to who may write reviews, whenever the line began
func reviewSharingLead(c string, lead string, subject string) string {
	return `(` + lead + ` <> ` + subject + ` AND ` + ReviewWriterCurrent(c, lead) + ` AND EXISTS (SELECT 1 FROM ` +
		reviewLinks(c) + ` AND l.role_kind = 'reporting' AND r.can_write_reviews
		AND l.user_id = ` + subject + ` AND l.lead_id = ` + lead + `))`
}

// ReviewReportingLead is true of a reporting lead whose line covers the cycle, who sees who the subject's peers were
func ReviewReportingLead(c string, lead string, subject string) string {
	return `(` + lead + ` <> ` + subject + ` AND ` + ReviewWriterCurrent(c, lead) + ` AND EXISTS (SELECT 1 FROM ` +
		reviewLinks(c) + ` AND l.role_kind = 'reporting' AND r.can_write_reviews
		AND l.user_id = ` + subject + ` AND l.lead_id = ` + lead + ` AND ` + reviewHistory(c) + `))`
}

// ReviewHasLead is true where someone could be asked to share the subject's results
func ReviewHasLead(c string, subject string) string {
	return `EXISTS (SELECT 1 FROM ` + reviewLinks(c) + ` AND l.role_kind = 'reporting' AND r.can_write_reviews
		AND l.user_id = ` + subject + ` AND ` + ReviewWriterCurrent(c, "l.lead_id") + `)`
}

// ReviewLinkedReader is true of someone linked to the subject whose role lets them read released reviews: of those
// linked to them directly, or of everyone below them along primary reporting links. A department's role reaches only
// its department.
func ReviewLinkedReader(c string, reader string, subject string) string {
	department := `(r.department_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.active_department_user rd
		WHERE rd.department_id = r.department_id AND rd.user_id = ` + subject + `))`
	primary := ` AND l.role_kind = 'reporting' AND l.is_primary AND ` + reviewHistory(c)

	return `(` + reader + ` <> ` + subject + ` AND ` + ReviewWriterCurrent(c, reader) + ` AND (
		EXISTS (SELECT 1 FROM ` + reviewLinks(c) + ` AND l.user_id = ` + subject + ` AND l.lead_id = ` + reader + `
			AND r.review_access <> 'none' AND ` + department + `
			AND ` + reviewHistory(c) + `)
		OR EXISTS (WITH RECURSIVE above(person) AS (
				SELECT l.lead_id FROM ` + reviewLinks(c) + primary + ` AND l.user_id = ` + subject + `
				UNION
				SELECT l.lead_id FROM above JOIN thunderdome.organization_reporting_link l ON l.user_id = above.person
				WHERE l.organization_id = ` + c + `.organization_id AND l.ended_at IS NULL` + primary + `
			)
			SELECT 1 FROM above, ` + reviewLinks(c) + primary + ` AND l.user_id = above.person
				AND l.lead_id = ` + reader + ` AND r.review_access = 'all' AND ` + department + `)))`
}

// ReviewHRReader is true of an HR reviewer of the cycle, who reads what is written in it about anyone else
func ReviewHRReader(c string, reader string, subject string) string {
	return `(` + reader + ` <> ` + subject + ` AND ` + ReviewWriterCurrent(c, reader) + `
		AND EXISTS (SELECT 1 FROM thunderdome.review_cycle_hr_reviewer hr
			WHERE hr.cycle_id = ` + c + `.id AND hr.user_id = ` + reader + `))`
}

// ReviewShared is true once the subject's results have been shared with them
func ReviewShared(c string, subject string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.review_share sh
		WHERE sh.cycle_id = ` + c + `.id AND sh.subject_id = ` + subject + `)`
}

// ReviewResultsReader is true of anyone who may read the subject's results: the subject once they are shared, their HR
// reviewers, and after release those linked to them
func ReviewResultsReader(c string, reader string, subject string) string {
	return `((` + reader + ` = ` + subject + ` AND ` + ReviewWriterCurrent(c, reader) + ` AND ` + ReviewShared(c, subject) + `)
		OR ` + ReviewHRReader(c, reader, subject) + `
		OR (` + c + `.released_date IS NOT NULL AND ` + ReviewLinkedReader(c, reader, subject) + `))`
}

// ReviewSharer is true of a reporting lead while they may share the subject's results, which lets them read nothing
func ReviewSharer(c string, reader string, subject string) string {
	return `(` + c + `.released_date IS NOT NULL AND ` + reviewSharingLead(c, reader, subject) + `)`
}
