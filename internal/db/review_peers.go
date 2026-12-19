package db

// ReviewPeerEligible is true while the user, named by an SQL expression, may be or name a peer in the review cycle c
func ReviewPeerEligible(c string, user string) string {
	return `(` + ReviewWriterCurrent(c, user) + `
		AND EXISTS (SELECT 1 FROM thunderdome.users WHERE id = ` + user + ` AND type <> 'GUEST'))`
}

// ReviewPeerSubject is true while the user is reviewed by peers in the review cycle c, being one of those it covers
func ReviewPeerSubject(c string, user string) string {
	return `(` + c + `.due_dates ? 'peer' AND ` + ReviewPeerEligible(c, user) + ` AND (` + c + `.scope = 'organization'
		OR (` + c + `.scope = 'department' AND EXISTS (SELECT 1 FROM thunderdome.active_department_user s
			WHERE s.department_id = ` + c + `.department_id AND s.user_id = ` + user + ` AND s.role <> 'VIEWER'))
		OR (` + c + `.scope = 'team' AND EXISTS (SELECT 1 FROM thunderdome.active_team_user s
			WHERE s.team_id = ` + c + `.team_id AND s.user_id = ` + user + ` AND s.role <> 'VIEWER'))))`
}

// ReviewPeerApprover is true where the lead approves the peers the subject names in the review cycle c. It is who
// writes the subject's reporting line review, or where no one does, whoever the reporting lines say could.
func ReviewPeerApprover(c string, lead string, subject string) string {
	writer := `SELECT 1 FROM thunderdome.review_pairing w WHERE w.cycle_id = ` + c + `.id
		AND w.review_type = 'reporting' AND w.subject_id = ` + subject + ` AND w.reviewer_id IS NOT NULL
		AND ` + ReviewWriterCurrent(c, "w.reviewer_id")

	return `(` + ReviewWriterCurrent(c, lead) + ` AND (
		EXISTS (` + writer + ` AND w.reviewer_id = ` + lead + `)
		OR (NOT EXISTS (` + writer + `) AND EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link l
			JOIN thunderdome.organization o ON o.id = l.organization_id AND o.structure_enabled
			JOIN thunderdome.organization_role r ON r.id = l.role_id AND r.can_write_reviews
			WHERE l.organization_id = ` + c + `.organization_id AND l.ended_at IS NULL AND l.role_kind = 'reporting'
				AND l.user_id = ` + subject + ` AND l.lead_id = ` + lead + `))))`
}

// ReviewPeerPending is true while the peer the subject named in the review cycle c can still be approved: the one is
// still reviewed by peers, and the other may still review them and hasn't since become who approves
func ReviewPeerPending(c string, subject string, peer string) string {
	return `(` + ReviewPeerSubject(c, subject) + ` AND ` + ReviewPeerEligible(c, peer) + `
		AND NOT ` + ReviewPeerApprover(c, peer, subject) + `)`
}
