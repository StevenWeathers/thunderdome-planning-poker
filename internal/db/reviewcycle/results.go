package reviewcycle

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// notify sends one notification about the cycle to each user the query selects, $1 being the type, $2 the cycle and
// any further arguments from $3
func notify(ctx context.Context, q querier, kind string, cycleID string, users string, args ...any) error {
	_, err := q.ExecContext(ctx, `INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		SELECT DISTINCT told.user_id, $1::text, c.id, jsonb_build_object('name', c.name)
		FROM thunderdome.review_cycle c, LATERAL (`+users+`) told WHERE c.id = $2
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL`,
		append([]any{kind, cycleID}, args...)...)
	if err != nil {
		return fmt.Errorf("review notification error: %w", err)
	}

	return nil
}

// reviewed selects, as s.subject_id, those of cycle c who are reviewed and still take part
var reviewed = `(SELECT DISTINCT p.subject_id FROM thunderdome.review_pairing p
	WHERE p.cycle_id = c.id AND ` + db.ReviewWriterCurrent("c", "p.subject_id") + `) s`

// ReviewCycleRelease opens a cycle's results to be shared, and keeps the anonymous answers as they stand. Those with
// no one to share theirs get them at once. Releasing again only does that for any since left without a lead.
func (s *Service) ReviewCycleRelease(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	cycleID string,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("release reviews begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	row, err := managed(ctx, tx, kind, id, cycleID, "FOR UPDATE")
	if err != nil {
		return err
	}
	var released bool
	if err := tx.QueryRowContext(ctx, `SELECT released_date IS NOT NULL FROM thunderdome.review_cycle WHERE id = $1`,
		cycleID).Scan(&released); err != nil {
		return fmt.Errorf("release reviews error: %w", err)
	}
	if !released {
		for _, query := range []string{
			`UPDATE thunderdome.review_cycle SET released_date = NOW() WHERE id = $1`,
			`UPDATE thunderdome.review_pairing SET released_answers = answers
				WHERE cycle_id = $1 AND review_type IN ('peer', 'upward') AND submitted_date IS NOT NULL`,
		} {
			if _, err := tx.ExecContext(ctx, query, cycleID); err != nil {
				return fmt.Errorf("release reviews error: %w", err)
			}
		}
	}

	// a project's reviews have no leads to pass them on, so everyone is given theirs at once
	project := row.kind == thunderdome.ReviewScopeProject
	given, err := shareResults(ctx, tx, cycleID, project)
	if err != nil {
		return err
	}
	if err := notify(ctx, tx, thunderdome.NotificationTypeReviewShared, cycleID,
		`SELECT unnest($3::uuid[]) AS user_id`, given); err != nil {
		return err
	}
	if !released && !project {
		if err := notify(ctx, tx, thunderdome.NotificationTypeReviewToShare, cycleID,
			`SELECT ou.user_id FROM thunderdome.organization_user ou, LATERAL `+reviewed+`
			WHERE ou.organization_id = c.organization_id AND `+db.ReviewSharer("c", "ou.user_id", "s.subject_id")+`
				AND NOT `+db.ReviewShared("c", "s.subject_id")); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("release reviews commit error: %w", err)
	}

	return nil
}

// shareResults gives those with no one to share their results them at once, or everyone theirs, and says who
// they were
func shareResults(ctx context.Context, q querier, cycleID string, everyone bool) ([]string, error) {
	rows, err := q.QueryContext(ctx, `INSERT INTO thunderdome.review_share (cycle_id, subject_id)
		SELECT c.id, s.subject_id FROM thunderdome.review_cycle c, LATERAL `+reviewed+`
		WHERE c.id = $1 AND ($2 OR NOT `+db.ReviewHasLead("c", "s.subject_id")+`)
		ON CONFLICT DO NOTHING RETURNING subject_id`, cycleID, everyone)
	if err != nil {
		return nil, fmt.Errorf("share reviews without a lead error: %w", err)
	}
	defer rows.Close()

	shared := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("share reviews without a lead scan error: %w", err)
		}
		shared = append(shared, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("share reviews without a lead rows error: %w", err)
	}

	return shared, nil
}

// sharing lists how far sharing has got for everyone reviewed in the cycle
func (s *Service) sharing(ctx context.Context, cycleID string) ([]*thunderdome.ReviewSharing, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT su.id, su.name, sh.subject_id IS NOT NULL,
			sh.acknowledged_date IS NOT NULL, COALESCE(lu.id::text, ''), COALESCE(lu.name, '')
		FROM thunderdome.review_cycle c
		CROSS JOIN LATERAL `+reviewed+`
		JOIN thunderdome.users su ON su.id = s.subject_id
		LEFT JOIN thunderdome.review_share sh ON sh.cycle_id = c.id AND sh.subject_id = s.subject_id
		LEFT JOIN LATERAL (SELECT u.id, u.name FROM thunderdome.organization_user ou
			JOIN thunderdome.users u ON u.id = ou.user_id
			WHERE ou.organization_id = c.organization_id AND `+db.ReviewSharer("c", "ou.user_id", "s.subject_id")+`
		) lu ON TRUE
		WHERE c.id = $1 ORDER BY lower(su.name), su.id, lower(lu.name), lu.id`, cycleID)
	if err != nil {
		return nil, fmt.Errorf("review sharing error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.ReviewSharing, 0)
	var last *thunderdome.ReviewSharing
	for rows.Next() {
		row := thunderdome.ReviewSharing{Leads: []*thunderdome.ReviewPerson{}}
		lead := thunderdome.ReviewPerson{}
		if err := rows.Scan(&row.Subject.ID, &row.Subject.Name, &row.Shared, &row.Acknowledged, &lead.ID,
			&lead.Name); err != nil {
			return nil, fmt.Errorf("review sharing scan error: %w", err)
		}
		if last == nil || last.Subject.ID != row.Subject.ID {
			last = &row
			found = append(found, last)
		}
		if lead.ID != "" {
			last.Leads = append(last.Leads, &lead)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("review sharing rows error: %w", err)
	}

	return found, nil
}

// ReviewResultsList lists, by cycle, whose results someone can open or has yet to share
func (s *Service) ReviewResultsList(ctx context.Context, userID string) ([]*thunderdome.ReviewResultCycle, error) {
	tx, err := s.listing(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `SELECT c.id, c.name, COALESCE(pj.name, o.name, ''), su.id, su.name, su.id = $1,
			sh.subject_id IS NOT NULL, sh.acknowledged_date IS NOT NULL,
			sh.subject_id IS NULL AND `+db.ReviewSharer("c", "$1", "su.id")+`,
			to_char(c.start_date, 'YYYY-MM-DD'), to_char(c.end_date, 'YYYY-MM-DD'),
			`+db.ReviewWriterCurrent("c", "$1")+` AND EXISTS (SELECT 1 FROM thunderdome.review_cycle_hr_reviewer h
				WHERE h.cycle_id = c.id AND h.user_id = $1)
		FROM thunderdome.review_cycle c
		LEFT JOIN thunderdome.organization o ON o.id = c.organization_id
		LEFT JOIN thunderdome.project pj ON pj.id = c.project_id
		CROSS JOIN LATERAL (SELECT DISTINCT p.subject_id FROM thunderdome.review_pairing p WHERE p.cycle_id = c.id) s
		JOIN thunderdome.users su ON su.id = s.subject_id
		LEFT JOIN thunderdome.review_share sh ON sh.cycle_id = c.id AND sh.subject_id = su.id
		WHERE `+db.ReviewMember("c", "$1")+` AND (c.released_date IS NOT NULL OR EXISTS (SELECT 1 FROM thunderdome.review_cycle_hr_reviewer h
				WHERE h.cycle_id = c.id AND h.user_id = $1))
			AND (`+db.ReviewResultsReader("c", "$1", "su.id")+` OR `+db.ReviewSharer("c", "$1", "su.id")+`)
		ORDER BY c.created_date DESC, c.id, su.id <> $1, lower(su.name), su.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list review results error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.ReviewResultCycle, 0)
	var last *thunderdome.ReviewResultCycle
	for rows.Next() {
		cycle := thunderdome.ReviewResultCycle{}
		row := &thunderdome.ReviewResultRow{}
		if err := rows.Scan(&cycle.ID, &cycle.Name, &cycle.OrganizationName, &row.ID, &row.Name, &row.Own,
			&row.Shared, &row.Acknowledged, &row.CanShare,
			&cycle.PeriodStart, &cycle.PeriodEnd,
			&cycle.CanReport); err != nil {
			return nil, fmt.Errorf("list review results scan error: %w", err)
		}
		if last == nil || last.ID != cycle.ID {
			last = &cycle
			found = append(found, last)
		}
		last.People = append(last.People, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list review results rows error: %w", err)
	}

	return found, nil
}

// ReviewExport is everything the user can read about themselves, each as ReviewResults shows it
func (s *Service) ReviewExport(ctx context.Context, userID string) ([]*thunderdome.ReviewExport, error) {
	cycles, err := s.ReviewResultsList(ctx, userID)
	if err != nil {
		return nil, err
	}

	found := make([]*thunderdome.ReviewExport, 0)
	for _, cycle := range cycles {
		if !slices.ContainsFunc(cycle.People, func(p *thunderdome.ReviewResultRow) bool { return p.Own }) {
			continue
		}
		results, err := s.ReviewResults(ctx, userID, cycle.ID, userID)
		// no longer theirs to read since it was listed
		if errors.Is(err, thunderdome.ErrReviewNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !results.CanRead {
			continue
		}
		found = append(found, &thunderdome.ReviewExport{
			OrganizationName: cycle.OrganizationName, PeriodStart: cycle.PeriodStart, PeriodEnd: cycle.PeriodEnd,
			ReviewResults: results,
		})
	}

	return found, nil
}

// ReviewResults is what was written about the subject, as far as the reader may see it. An HR reviewer's reading is
// logged. It is not found for anyone with no part in it.
func (s *Service) ReviewResults(ctx context.Context, readerID string, cycleID string, subjectID string,
) (*thunderdome.ReviewResults, error) {
	results := &thunderdome.ReviewResults{
		Questions: []*thunderdome.ReviewQuestion{}, RatingScale: []string{}, Minimum: thunderdome.ReviewAnonymousMinimum,
		Reviews: []*thunderdome.ReviewWritten{}, Combined: []*thunderdome.ReviewCombined{},
	}
	var content []byte
	var hr, named, sharer, openNames bool
	// read in one, so that what is shown is what the reader's standing was judged against
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, fmt.Errorf("get review results begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// as for the listings, compiling the access rules costs far more than running them, and an export reads many
	if _, err := tx.ExecContext(ctx, `SET LOCAL jit = off`); err != nil {
		return nil, fmt.Errorf("get review results settings error: %w", err)
	}

	err = tx.QueryRowContext(ctx, `SELECT c.name, c.content, su.id, su.name, su.id = $1, c.released_date IS NOT NULL,
			sh.subject_id IS NOT NULL, sh.acknowledged_date, COALESCE(sh.response, ''),
			`+db.ReviewResultsReader("c", "$1", "su.id")+`, `+db.ReviewHRReader("c", "$1", "su.id")+`,
			c.released_date IS NOT NULL AND `+db.ReviewReportingLead("c", "$1", "su.id")+`,
			sh.subject_id IS NULL AND `+db.ReviewSharer("c", "$1", "su.id")+`,
			c.scope = 'project' AND NOT c.anonymous
		FROM thunderdome.review_cycle c
		JOIN thunderdome.users su ON su.id = $3
		LEFT JOIN thunderdome.review_share sh ON sh.cycle_id = c.id AND sh.subject_id = su.id
		WHERE c.id = $2 AND EXISTS (SELECT 1 FROM thunderdome.review_pairing p
			WHERE p.cycle_id = c.id AND p.subject_id = su.id)`, readerID, cycleID, subjectID,
	).Scan(&results.CycleName, &content, &results.Subject.ID, &results.Subject.Name, &results.Own, &results.Released,
		&results.Shared, &results.AcknowledgedDate, &results.Response, &results.CanRead, &hr, &named, &sharer,
		&openNames)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !results.CanRead && !sharer) {
		return nil, thunderdome.ErrReviewNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get review results error: %w", err)
	}
	results.CanShare = sharer
	results.CanAcknowledge = results.Own && results.AcknowledgedDate == nil && results.CanRead
	if !results.CanRead {
		results.Response, results.AcknowledgedDate = "", nil

		return results, nil
	}

	template := thunderdome.ReviewTemplateContent{}
	if err := json.Unmarshal(content, &template); err != nil {
		return nil, fmt.Errorf("get review questions error: %w", err)
	}
	results.RatingScale = template.RatingScale
	results.Questions = slices.DeleteFunc(template.Questions, func(q *thunderdome.ReviewQuestion) bool {
		return results.Own && q.HiddenFromSubject
	})

	if err := readResults(ctx, tx, cycleID, subjectID, hr || named || openNames, results); err != nil {
		return nil, err
	}
	if hr {
		if _, err := s.DB.ExecContext(ctx, `INSERT INTO thunderdome.review_read_log (cycle_id, subject_id, reader_id)
			VALUES ($1, $2, $3)`, cycleID, subjectID, readerID); err != nil {
			return nil, fmt.Errorf("log review read error: %w", err)
		}
	}

	return results, nil
}

// readResults fills in the reviews of the subject, named telling whether peers are told apart
func readResults(ctx context.Context, q querier, cycleID string, subjectID string, named bool,
	results *thunderdome.ReviewResults,
) error {
	rows, err := q.QueryContext(ctx, `SELECT p.review_type, COALESCE(u.id::text, ''), COALESCE(u.name, ''),
			CASE WHEN p.submitted_date IS NOT NULL THEN p.answers END, p.released_answers
		FROM thunderdome.review_pairing p
		LEFT JOIN thunderdome.users u ON u.id = p.reviewer_id
		WHERE p.cycle_id = $1 AND p.subject_id = $2
		ORDER BY array_position(ARRAY['self', 'reporting', 'peer', 'upward'], p.review_type::text), lower(u.name), u.id`,
		cycleID, subjectID)
	if err != nil {
		return fmt.Errorf("review results error: %w", err)
	}
	defer rows.Close()

	shown := make(map[string]bool, len(results.Questions))
	for _, question := range results.Questions {
		shown[question.ID] = true
	}
	decode := func(encoded []byte) (thunderdome.ReviewAnswers, error) {
		answers := thunderdome.ReviewAnswers{}
		if err := json.Unmarshal(encoded, &answers); err != nil {
			return nil, fmt.Errorf("review results answers error: %w", err)
		}
		for id := range answers {
			if !shown[id] {
				delete(answers, id)
			}
		}

		return answers, nil
	}

	anonymous := map[string][]thunderdome.ReviewAnswers{}
	anonymousTypes := map[string]bool{}
	for rows.Next() {
		review := &thunderdome.ReviewWritten{}
		var current, frozen []byte
		if err := rows.Scan(&review.Type, &review.Reviewer.ID, &review.Reviewer.Name, &current, &frozen); err != nil {
			return fmt.Errorf("review results scan error: %w", err)
		}
		// upward reviews are never told apart, and peers only to those who may know them
		if review.Type == thunderdome.ReviewTypeUpward || (review.Type == thunderdome.ReviewTypePeer && !named) {
			anonymousTypes[review.Type] = true
			if frozen != nil {
				answers, err := decode(frozen)
				if err != nil {
					return err
				}
				anonymous[review.Type] = append(anonymous[review.Type], answers)
			}
			continue
		}
		if current == nil {
			continue
		}
		if review.Answers, err = decode(current); err != nil {
			return err
		}
		results.Reviews = append(results.Reviews, review)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("review results rows error: %w", err)
	}

	// combined only from what was frozen at release, so there is nothing to show before it
	if !results.Released {
		return nil
	}
	for _, kind := range []string{thunderdome.ReviewTypePeer, thunderdome.ReviewTypeUpward} {
		if anonymousTypes[kind] {
			results.Combined = append(results.Combined, combine(kind, anonymous[kind]))
		}
	}

	return nil
}

// combine puts anonymous reviews together, shuffling each question's answers on their own
func combine(kind string, reviews []thunderdome.ReviewAnswers) *thunderdome.ReviewCombined {
	combined := &thunderdome.ReviewCombined{Type: kind, Answers: map[string][]thunderdome.ReviewAnswer{}}
	if len(reviews) < thunderdome.ReviewAnonymousMinimum {
		combined.Withheld = true

		return combined
	}
	combined.Count = len(reviews)
	for _, review := range reviews {
		for id, answer := range review {
			combined.Answers[id] = append(combined.Answers[id], answer)
		}
	}
	for _, answers := range combined.Answers {
		rand.Shuffle(len(answers), func(i, j int) { answers[i], answers[j] = answers[j], answers[i] })
	}

	return combined
}

// ReviewShare is the reporting lead giving someone their results
func (s *Service) ReviewShare(ctx context.Context, userID string, cycleID string, subjectID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("share review begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var released, lead bool
	err = tx.QueryRowContext(ctx, `SELECT c.released_date IS NOT NULL, `+db.ReviewSharer("c", "$2", "$3::uuid")+`
		FROM thunderdome.review_cycle c WHERE c.id = $1 AND EXISTS (SELECT 1 FROM thunderdome.review_pairing p
			WHERE p.cycle_id = c.id AND p.subject_id = $3) FOR UPDATE`, cycleID, userID, subjectID).Scan(&released, &lead)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReviewNotFound
	}
	if err != nil {
		return fmt.Errorf("share review error: %w", err)
	}
	// before release only a lead whose line covers the cycle is told that it isn't time yet
	if !released {
		var covers bool
		if err := tx.QueryRowContext(ctx, `SELECT `+db.ReviewReportingLead("c", "$2", "$3::uuid")+`
			FROM thunderdome.review_cycle c WHERE c.id = $1`, cycleID, userID, subjectID).Scan(&covers); err != nil {
			return fmt.Errorf("share review error: %w", err)
		}
		if covers {
			return thunderdome.ErrReviewNotReleased
		}
	}
	if !lead {
		return thunderdome.ErrReviewNotFound
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO thunderdome.review_share (cycle_id, subject_id, shared_by)
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, cycleID, subjectID, userID)
	if err != nil {
		return fmt.Errorf("share review error: %w", err)
	}
	// already shared, so there is nothing new to tell
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("share review result error: %w", err)
	}
	if rows == 0 {
		return nil
	}
	if err := notify(ctx, tx, thunderdome.NotificationTypeReviewShared, cycleID, `SELECT $3::uuid AS user_id`,
		subjectID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("share review commit error: %w", err)
	}

	return nil
}

// ReviewAcknowledge is the subject saying they have read their results, with anything they want kept alongside. It
// must be sanitized.
func (s *Service) ReviewAcknowledge(ctx context.Context, userID string, cycleID string, response string) error {
	var acknowledged bool
	err := s.DB.QueryRowContext(ctx, `SELECT sh.acknowledged_date IS NOT NULL
		FROM thunderdome.review_share sh
		JOIN thunderdome.review_cycle c ON c.id = sh.cycle_id
		WHERE sh.cycle_id = $1 AND sh.subject_id = $2 AND `+db.ReviewWriterCurrent("c", "$2"), cycleID, userID,
	).Scan(&acknowledged)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReviewNotFound
	}
	if err != nil {
		return fmt.Errorf("acknowledge review error: %w", err)
	}
	result, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.review_share SET acknowledged_date = NOW(), response = $3
		WHERE cycle_id = $1 AND subject_id = $2 AND acknowledged_date IS NULL`, cycleID, userID, response)
	if err != nil {
		return fmt.Errorf("acknowledge review error: %w", err)
	}

	return affected(result, thunderdome.ErrReviewAcknowledged)
}

// ReviewCycleReopen unlocks a submitted review for its author to change. Nothing says whether it was submitted, which
// isn't told for every kind.
func (s *Service) ReviewCycleReopen(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	cycleID string, actorID string, pairingID string,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("reopen review begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	row, err := managed(ctx, tx, kind, id, cycleID, "FOR UPDATE")
	if err != nil {
		return err
	}
	var subjectID string
	err = tx.QueryRowContext(ctx, `SELECT subject_id FROM thunderdome.review_pairing WHERE cycle_id = $1 AND id = $2`,
		cycleID, pairingID).Scan(&subjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return fmt.Errorf("reopen review error: %w", err)
	}
	if subjectID == actorID {
		return thunderdome.ErrReviewCycleOwnReview
	}
	if row.closed {
		return thunderdome.ErrReviewCycleClosed
	}
	result, err := tx.ExecContext(ctx, `UPDATE thunderdome.review_pairing SET submitted_date = NULL,
			revision = revision + 1, overdue_reminded_date = NULL, reopened_date = NOW()
		WHERE cycle_id = $2 AND id = $1 AND submitted_date IS NOT NULL AND reviewer_id IS NOT NULL`, pairingID, cycleID)
	if err != nil {
		return fmt.Errorf("reopen review error: %w", err)
	}
	reopened, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("reopen review result error: %w", err)
	}
	if reopened > 0 {
		if err := notify(ctx, tx, thunderdome.NotificationTypeReviewReopened, cycleID,
			`SELECT reviewer_id AS user_id FROM thunderdome.review_pairing WHERE id = $3`, pairingID); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("reopen review commit error: %w", err)
	}

	return nil
}
