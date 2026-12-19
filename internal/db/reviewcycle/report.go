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

// completion counts the cycle's reviews by kind, leaving out what the reader may not know about themselves
func (s *Service) completion(ctx context.Context, cycleID string, readerID string,
) (*thunderdome.ReviewCompletion, error) {
	// an upward review reopened counts as submitted, so that reopening doesn't tell whether it was
	from := ` FROM thunderdome.review_pairing p
		JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
		LEFT JOIN thunderdome.users rv ON rv.id = p.reviewer_id
		WHERE p.cycle_id = $1 AND NOT (p.review_type IN ('upward', 'peer') AND p.subject_id = $2)`
	var hidden bool
	if err := s.DB.QueryRowContext(ctx, `SELECT `+db.ReviewsHidden("c.organization_id",
		"COALESCE(c.department_id, (SELECT department_id FROM thunderdome.team WHERE id = c.team_id))", "c.team_id")+`
		FROM thunderdome.review_cycle c WHERE c.id = $1`, cycleID).Scan(&hidden); err != nil {
		return nil, fmt.Errorf("review completion feature error: %w", err)
	}
	if hidden {
		return nil, nil
	}
	found := &thunderdome.ReviewCompletion{
		Types:   make([]*thunderdome.ReviewCompletionType, 0),
		Waiting: make([]*thunderdome.ReviewCompletionWaiting, 0),
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT p.review_type, COUNT(*),
			COUNT(*) FILTER (WHERE p.submitted_date IS NOT NULL
				OR (p.review_type = 'upward' AND p.reopened_date IS NOT NULL)),
			COUNT(*) FILTER (WHERE p.review_type <> 'upward' AND p.submitted_date IS NULL AND p.saved_date IS NOT NULL),
			COUNT(*) FILTER (WHERE p.review_type <> 'upward' AND p.submitted_date IS NULL AND p.saved_date IS NULL),
			COUNT(*) FILTER (WHERE p.review_type <> 'upward' AND `+overdue+`)`+from+`
		GROUP BY p.review_type
		ORDER BY array_position(ARRAY['self', 'reporting', 'peer', 'upward'], p.review_type::text)`, cycleID, readerID)
	if err != nil {
		return nil, fmt.Errorf("review completion error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		t := &thunderdome.ReviewCompletionType{}
		if err := rows.Scan(&t.Type, &t.Total, &t.Submitted, &t.InProgress, &t.NotStarted, &t.Overdue); err != nil {
			return nil, fmt.Errorf("review completion scan error: %w", err)
		}
		found.Types = append(found.Types, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("review completion rows error: %w", err)
	}

	waiting, err := s.DB.QueryContext(ctx, `SELECT rv.id, rv.name, COUNT(*), COUNT(*) FILTER (WHERE `+overdue+`)`+
		from+` AND p.review_type <> 'upward' AND p.submitted_date IS NULL AND rv.id IS NOT NULL
		GROUP BY rv.id, rv.name ORDER BY lower(rv.name), rv.id`, cycleID, readerID)
	if err != nil {
		return nil, fmt.Errorf("review waiting error: %w", err)
	}
	defer waiting.Close()
	for waiting.Next() {
		w := &thunderdome.ReviewCompletionWaiting{}
		if err := waiting.Scan(&w.ID, &w.Name, &w.Count, &w.Overdue); err != nil {
			return nil, fmt.Errorf("review waiting scan error: %w", err)
		}
		found.Waiting = append(found.Waiting, w)
	}
	if err := waiting.Err(); err != nil {
		return nil, fmt.Errorf("review waiting rows error: %w", err)
	}

	return found, nil
}

// logRead records that an HR reviewer read what was written about the subject
func (s *Service) logRead(ctx context.Context, cycleID string, subjectID string, readerID string) error {
	if _, err := s.DB.ExecContext(ctx, `INSERT INTO thunderdome.review_read_log (cycle_id, subject_id, reader_id)
		VALUES ($1, $2, $3)`, cycleID, subjectID, readerID); err != nil {
		return fmt.Errorf("log review read error: %w", err)
	}

	return nil
}

// ReviewRatings is how the cycle's ratings spread. Only its HR reviewers find it, and each subject counted is logged as
// read. No HR reviewer's own reviews are counted, so that two of them can't tell each other's by comparing.
func (s *Service) ReviewRatings(ctx context.Context, readerID string, cycleID string,
) (*thunderdome.ReviewRatings, error) {
	report := &thunderdome.ReviewRatings{
		Minimum: thunderdome.ReviewRatingMinimum, Groups: make([]*thunderdome.ReviewRatingSpread, 0),
	}
	var content []byte
	err := s.DB.QueryRowContext(ctx, `SELECT c.name, c.content FROM thunderdome.review_cycle c
		WHERE c.id = $1 AND `+db.ReviewWriterCurrent("c", "$2")+` AND EXISTS (SELECT 1
			FROM thunderdome.review_cycle_hr_reviewer h WHERE h.cycle_id = c.id AND h.user_id = $2)`, cycleID, readerID,
	).Scan(&report.CycleName, &content)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrReviewNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get review ratings error: %w", err)
	}
	template := thunderdome.ReviewTemplateContent{}
	if err := json.Unmarshal(content, &template); err != nil {
		return nil, fmt.Errorf("get review questions error: %w", err)
	}

	// upward answers only as frozen at release, so that watching them change doesn't tell whose they are
	rows, err := s.DB.QueryContext(ctx, `SELECT p.review_type, p.subject_id::text,
			CASE WHEN p.review_type = 'upward' THEN p.released_answers
				WHEN p.submitted_date IS NOT NULL THEN p.answers END
		FROM thunderdome.review_pairing p
		JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
		WHERE p.cycle_id = $1 AND `+db.ReviewHRReader("c", "$2", "p.subject_id")+`
			AND NOT EXISTS (SELECT 1 FROM thunderdome.review_cycle_hr_reviewer own
				WHERE own.cycle_id = c.id AND own.user_id = p.subject_id)
			-- upward answers about someone count only where their results would show them
			AND (p.review_type <> 'upward' OR (SELECT COUNT(*) FROM thunderdome.review_pairing u
				WHERE u.cycle_id = c.id AND u.subject_id = p.subject_id AND u.review_type = 'upward'
					AND u.released_answers IS NOT NULL) >= $3)`, cycleID, readerID, thunderdome.ReviewAnonymousMinimum)
	if err != nil {
		return nil, fmt.Errorf("review ratings error: %w", err)
	}
	defer rows.Close()

	type rated struct {
		subject string
		answers thunderdome.ReviewAnswers
	}
	byType := map[string][]rated{}
	for rows.Next() {
		var kind, subject string
		var encoded []byte
		if err := rows.Scan(&kind, &subject, &encoded); err != nil {
			return nil, fmt.Errorf("review ratings scan error: %w", err)
		}
		if encoded == nil {
			continue
		}
		r := rated{subject: subject, answers: thunderdome.ReviewAnswers{}}
		if err := json.Unmarshal(encoded, &r.answers); err != nil {
			return nil, fmt.Errorf("review ratings answers error: %w", err)
		}
		byType[kind] = append(byType[kind], r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("review ratings rows error: %w", err)
	}

	read := map[string]bool{}
	for _, question := range template.Questions {
		labels := template.RatingScale
		switch question.AnswerType {
		case thunderdome.ReviewAnswerRating, thunderdome.ReviewAnswerRatingText:
		case thunderdome.ReviewAnswerCompetency:
			labels = question.Choices
		default:
			continue
		}
		for _, kind := range []string{
			thunderdome.ReviewTypeSelf, thunderdome.ReviewTypeReporting, thunderdome.ReviewTypePeer,
			thunderdome.ReviewTypeUpward,
		} {
			if !slices.Contains(question.ReviewTypes, kind) {
				continue
			}
			counts := make([]int, len(labels))
			people := map[string]bool{}
			for _, r := range byType[kind] {
				rating := r.answers[question.ID].Rating
				if rating < 1 || rating > len(labels) {
					continue
				}
				counts[rating-1]++
				people[r.subject] = true
			}
			group := &thunderdome.ReviewRatingSpread{
				QuestionID: question.ID, Heading: question.Heading, Type: kind, Labels: labels, Counts: counts,
				People: len(people),
			}
			if len(people) < thunderdome.ReviewRatingMinimum {
				group.Withheld, group.People, group.Counts = true, 0, []int{}
			} else {
				for subject := range people {
					read[subject] = true
				}
			}
			report.Groups = append(report.Groups, group)
		}
	}

	for subject := range read {
		if err := s.logRead(ctx, cycleID, subject, readerID); err != nil {
			return nil, err
		}
	}

	return report, nil
}
