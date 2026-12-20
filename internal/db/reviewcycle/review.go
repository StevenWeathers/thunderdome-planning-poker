package reviewcycle

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// statusOf is how far along the review of pairing p is
const statusOf = `CASE WHEN p.submitted_date IS NOT NULL THEN '` + thunderdome.ReviewStatusSubmitted +
	`' WHEN p.saved_date IS NOT NULL THEN '` + thunderdome.ReviewStatusDraft +
	`' ELSE '` + thunderdome.ReviewStatusNotStarted + `' END`

// dueOf is the day the review of pairing p in cycle c is due
const dueOf = `(c.due_dates->>p.review_type)`

const today = `(NOW() AT TIME ZONE 'UTC')::date`

// overdue is past due and unsubmitted with the cycle still open
const overdue = `(p.submitted_date IS NULL AND c.closed_date IS NULL AND ` + dueOf + `::date < ` + today + `)`

// awaiting counts the named peers in cycle c that the user, named by an SQL expression, is to approve
func awaiting(user string) string {
	return `(SELECT COUNT(*) FROM thunderdome.review_peer_nomination n WHERE n.cycle_id = c.id
		AND ` + db.ReviewPeerApprover("c", user, "n.subject_id") + `
		AND ` + db.ReviewPeerPending("c", "n.subject_id", "n.peer_id") + `)`
}

// ReviewParticipations lists the cycles someone writes or is reviewed in, open ones first and then the latest ending,
// with the reviews they write. Leaving the organization, or turning reviews off where the cycle runs, takes them off
// the list.
func (s *Service) ReviewParticipations(ctx context.Context, userID string,
) ([]*thunderdome.ReviewParticipation, error) {
	tx, err := s.listing(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `SELECT c.id, c.name, COALESCE(pj.name, o.name, ''), c.start_date::text, c.end_date::text,
			c.closed_date IS NOT NULL,
			`+db.ReviewPeerSubject("c", "$1")+`, `+awaiting("$1")+`, c.scope = 'project',
			COALESCE(c.organization_id::text, '')
		FROM thunderdome.review_cycle c
		LEFT JOIN thunderdome.organization o ON o.id = c.organization_id
		LEFT JOIN thunderdome.project pj ON pj.id = c.project_id
		LEFT JOIN thunderdome.team t ON t.id = c.team_id
		WHERE `+db.ReviewMember("c", "$1")+` AND (EXISTS (SELECT 1 FROM thunderdome.review_pairing a
				WHERE a.cycle_id = c.id AND (a.reviewer_id = $1 OR a.subject_id = $1))
			OR `+db.ReviewPeerSubject("c", "$1")+`
			OR `+awaiting("$1")+` > 0)
			AND NOT `+db.ReviewsHidden("c.organization_id", "COALESCE(c.department_id, t.department_id)", "c.team_id")+`
		ORDER BY c.closed_date IS NOT NULL, c.end_date DESC, c.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list review participations error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.ReviewParticipation, 0)
	byID := make(map[string]*thunderdome.ReviewParticipation)
	cycles := make([]*thunderdome.ReviewCycle, 0)
	ids := make([]string, 0)
	for rows.Next() {
		p := &thunderdome.ReviewParticipation{Reviews: make([]*thunderdome.ReviewTask, 0)}
		if err := rows.Scan(&p.ID, &p.Name, &p.OrganizationName, &p.StartDate, &p.EndDate, &p.Closed, &p.Peers,
			&p.PeersToApprove, &p.Project, &p.OrganizationID); err != nil {
			return nil, fmt.Errorf("list review participations scan error: %w", err)
		}
		p.Peers = p.Peers || p.PeersToApprove > 0
		found = append(found, p)
		byID[p.ID] = p
		ids = append(ids, p.ID)
		cycles = append(cycles, &thunderdome.ReviewCycle{ID: p.ID, HRReviewers: make([]*thunderdome.ReviewPerson, 0)})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list review participations rows error: %w", err)
	}

	if err := s.addHRReviewers(ctx, cycles...); err != nil {
		return nil, err
	}
	for i, p := range found {
		p.HRReviewers = cycles[i].HRReviewers
	}

	tasks, err := tx.QueryContext(ctx, `SELECT c.id, p.id, p.review_type, su.id, su.name, `+dueOf+`, `+statusOf+`,
			`+overdue+`
		FROM thunderdome.review_pairing p
		JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
		JOIN thunderdome.users su ON su.id = p.subject_id
		WHERE p.reviewer_id = $1 AND c.id = ANY($2::text[]::uuid[]) AND `+db.ReviewWriterCurrent("c", "$1")+`
		ORDER BY `+dueOf+`, p.review_type <> 'self', lower(su.name), p.id`, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("list review tasks error: %w", err)
	}
	defer tasks.Close()

	for tasks.Next() {
		var cycleID string
		t := &thunderdome.ReviewTask{}
		if err := tasks.Scan(&cycleID, &t.ID, &t.Type, &t.Subject.ID, &t.Subject.Name, &t.DueDate, &t.Status,
			&t.Overdue); err != nil {
			return nil, fmt.Errorf("list review tasks scan error: %w", err)
		}
		byID[cycleID].Reviews = append(byID[cycleID].Reviews, t)
	}
	if err := tasks.Err(); err != nil {
		return nil, fmt.Errorf("list review tasks rows error: %w", err)
	}

	return found, nil
}

// authored is true of pairing p in cycle c that $1 writes, $2 being the pairing, while they still may
var authored = `p.reviewer_id = $1 AND p.id = $2 AND ` + db.ReviewWriterCurrent("c", "$1")

// Review gets a review for its author to write or read back. Nobody else gets it.
func (s *Service) Review(ctx context.Context, userID string, pairingID string) (*thunderdome.ReviewForm, error) {
	form := &thunderdome.ReviewForm{Answers: thunderdome.ReviewAnswers{}}
	var content, answers []byte
	var cycleID string
	err := s.DB.QueryRowContext(ctx, `SELECT c.id, p.id, p.review_type, su.id, su.name, `+dueOf+`, `+statusOf+`,
			`+overdue+`, c.name, COALESCE(pj.name, o.name, ''), c.content, p.answers, p.revision, c.closed_date IS NOT NULL,
			c.scope = 'project', c.anonymous
		FROM thunderdome.review_pairing p
		JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
		LEFT JOIN thunderdome.organization o ON o.id = c.organization_id
		LEFT JOIN thunderdome.project pj ON pj.id = c.project_id
		JOIN thunderdome.users su ON su.id = p.subject_id
		WHERE `+authored, userID, pairingID,
	).Scan(&cycleID, &form.ID, &form.Type, &form.Subject.ID, &form.Subject.Name, &form.DueDate, &form.Status,
		&form.Overdue, &form.CycleName, &form.OrganizationName, &content, &answers, &form.Revision, &form.Closed,
		&form.Project, &form.Anonymous)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrReviewNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get review error: %w", err)
	}

	template := thunderdome.ReviewTemplateContent{}
	if err := json.Unmarshal(content, &template); err != nil {
		return nil, fmt.Errorf("get review questions error: %w", err)
	}
	form.Instructions, form.RatingScale = template.Instructions, template.RatingScale
	form.Questions = slices.DeleteFunc(template.Questions, func(q *thunderdome.ReviewQuestion) bool {
		return !slices.Contains(q.ReviewTypes, form.Type)
	})
	if answers != nil {
		if err := json.Unmarshal(answers, &form.Answers); err != nil {
			return nil, fmt.Errorf("get review answers error: %w", err)
		}
	}

	cycle := &thunderdome.ReviewCycle{ID: cycleID, HRReviewers: make([]*thunderdome.ReviewPerson, 0)}
	if err := s.addHRReviewers(ctx, cycle); err != nil {
		return nil, err
	}
	form.HRReviewers = cycle.HRReviewers

	return form, nil
}

// ReviewSave keeps the author's draft, or submits it, which locks it. The answers must be normalized. revision is the
// one the author started from, and the one the review is then at is given back.
func (s *Service) ReviewSave(ctx context.Context, userID string, pairingID string, answers thunderdome.ReviewAnswers,
	submit bool, revision int,
) (int, error) {
	encoded, err := json.Marshal(answers)
	if err != nil {
		return 0, fmt.Errorf("review answers error: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("save review begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the cycle is locked first, as everything that changes it does
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM thunderdome.review_cycle WHERE id =
		(SELECT cycle_id FROM thunderdome.review_pairing WHERE id = $1) FOR SHARE`, pairingID); err != nil {
		return 0, fmt.Errorf("save review lock error: %w", err)
	}

	var closed, submitted bool
	var current int
	err = tx.QueryRowContext(ctx, `SELECT c.closed_date IS NOT NULL, p.submitted_date IS NOT NULL, p.revision
		FROM thunderdome.review_pairing p
		JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
		WHERE `+authored+` FOR UPDATE OF p`, userID, pairingID).Scan(&closed, &submitted, &current)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, thunderdome.ErrReviewNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("save review error: %w", err)
	}
	if submitted {
		return 0, thunderdome.ErrReviewSubmitted
	}
	if closed {
		return 0, thunderdome.ErrReviewCycleClosed
	}
	if current != revision {
		return 0, thunderdome.ErrReviewChanged
	}

	if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.review_pairing SET answers = $2, saved_date = NOW(),
		revision = revision + 1,
		submitted_date = CASE WHEN $3 THEN NOW() END WHERE id = $1`, pairingID, string(encoded), submit); err != nil {
		return 0, fmt.Errorf("save review error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("save review commit error: %w", err)
	}

	return current + 1, nil
}

// ReviewCycleSetClosed closes a cycle to further writing, or opens it again
func (s *Service) ReviewCycleSetClosed(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	cycleID string, closed bool,
) error {
	condition, ok := owned[kind]
	if !ok {
		return fmt.Errorf("no review cycles are run by %q", kind)
	}
	result, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.review_cycle c
		SET closed_date = CASE WHEN $3 THEN COALESCE(closed_date, NOW()) END
		WHERE `+condition+` AND c.id = $2`, id, cycleID, closed)
	if err != nil {
		return fmt.Errorf("close review cycle error: %w", err)
	}

	return affected(result, thunderdome.ErrReviewCycleNotFound)
}

// ReviewCycleReassign gives a reporting line review that hasn't been submitted to another lead the reporting lines
// allow, who starts it afresh
func (s *Service) ReviewCycleReassign(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	cycleID string, actorID string, pairingID string, reviewerID string,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("reassign review begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	row, err := managed(ctx, tx, kind, id, cycleID, "FOR UPDATE")
	if err != nil {
		return err
	}
	if err := takesPairings(ctx, tx, row); err != nil {
		return err
	}

	var subjectID, reviewType string
	var submitted bool
	err = tx.QueryRowContext(ctx, `SELECT subject_id, review_type, submitted_date IS NOT NULL OR reopened_date IS NOT NULL
		FROM thunderdome.review_pairing WHERE cycle_id = $1 AND id = $2 FOR UPDATE`, cycleID, pairingID,
	).Scan(&subjectID, &reviewType, &submitted)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return fmt.Errorf("reassign review error: %w", err)
	}
	switch {
	case subjectID == actorID:
		return thunderdome.ErrReviewCycleOwnReview
	case submitted:
		return thunderdome.ErrReviewSubmitted
	case reviewType != thunderdome.ReviewTypeReporting:
		return thunderdome.ErrReviewCyclePairingInvalid
	}

	result, err := tx.ExecContext(ctx, candidates(row.kind)+`
		UPDATE thunderdome.review_pairing SET reviewer_id = $7, answers = NULL, saved_date = NULL,
			due_reminded_date = NULL, overdue_reminded_date = NULL
		WHERE cycle_id = $5 AND id = $6
			AND EXISTS (SELECT 1 FROM candidate WHERE review_type = 'reporting' AND reviewer_id = $7 AND subject_id = $8)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.review_pairing WHERE cycle_id = $5 AND review_type = 'reporting'
				AND reviewer_id = $7 AND subject_id = $8)`,
		row.scope.organizationID, row.scope.within, row.types, thunderdome.ReviewUpwardMinimum, cycleID, pairingID,
		reviewerID, subjectID)
	if err != nil {
		return fmt.Errorf("reassign review error: %w", err)
	}
	if err := affected(result, thunderdome.ErrReviewCyclePairingInvalid); err != nil {
		return err
	}
	// the new lead takes over approving the peers still waiting
	if _, err := tellPeerLead(ctx, tx, cycleID, subjectID); err != nil {
		return fmt.Errorf("reassign review notification error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("reassign review commit error: %w", err)
	}

	return nil
}

// ReviewNotifyDue reminds authors of reviews due soon, and once of those overdue, with one notification for each
// cycle. It gives how many were sent. The email sender sends each to those who want it, once for each due date.
func (s *Service) ReviewNotifyDue(ctx context.Context) (int, error) {
	total := 0
	for _, reminder := range []struct{ kind, column, when string }{
		{thunderdome.NotificationTypeReviewDue, "due_reminded_date",
			fmt.Sprintf("%s::date BETWEEN %s AND %s + %d", dueOf, today, today, thunderdome.ReviewDueSoonDays)},
		{thunderdome.NotificationTypeReviewOverdue, "overdue_reminded_date", dueOf + "::date < " + today},
	} {
		// only the constants above are put in the statement
		result, err := s.DB.ExecContext(ctx, `WITH due AS (
				UPDATE thunderdome.review_pairing p SET `+reminder.column+` = NOW()
				FROM thunderdome.review_cycle c
				WHERE c.id = p.cycle_id AND c.closed_date IS NULL AND p.submitted_date IS NULL
					AND p.`+reminder.column+` IS NULL AND `+reminder.when+` AND `+db.ReviewWriterCurrent("c", "p.reviewer_id")+`
				RETURNING p.reviewer_id AS user_id, c.id AS cycle_id, c.name, `+dueOf+` AS due_date
			)
			INSERT INTO thunderdome.notification AS n (user_id, type, reference_id, data, email_pending)
			SELECT told.user_id, $1::text, told.cycle_id,
				jsonb_build_object('name', told.name, 'dueDate', told.due_date),
				COALESCE(u.email, '') <> '' AND u.verified AND u.disabled IS NOT TRUE AND COALESCE((
					SELECT p.assigned FROM thunderdome.user_item_email_preference p WHERE p.user_id = u.id), TRUE)
			FROM (SELECT user_id, cycle_id, name, MAX(due_date) AS due_date FROM due GROUP BY user_id, cycle_id, name) told
			JOIN thunderdome.users u ON u.id = told.user_id
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id,
				data = jsonb_set(EXCLUDED.data, '{dueDate}',
					to_jsonb(GREATEST(n.data->>'dueDate', EXCLUDED.data->>'dueDate'))),
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL,
				-- emailed again only for a later due date than the last
				email_pending = CASE WHEN EXCLUDED.data->>'dueDate' > COALESCE(n.data->>'dueDate', '')
					THEN EXCLUDED.email_pending ELSE n.email_pending END,
				email_attempts = 0, email_last_attempt_date = NULL, email_last_error = ''`,
			reminder.kind)
		if err != nil {
			return total, fmt.Errorf("review reminder error: %w", err)
		}
		sent, err := result.RowsAffected()
		if err != nil {
			return total, fmt.Errorf("review reminder result error: %w", err)
		}
		total += int(sent)
	}

	return total, nil
}
