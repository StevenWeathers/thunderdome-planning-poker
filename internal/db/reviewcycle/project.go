package reviewcycle

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectOwner finds the organization, department and team a project's reviews come under, and whether reviews are
// turned off there
var projectOwner = `WITH owner AS (
		SELECT COALESCE(p.organization_id, t.organization_id, od.organization_id) AS organization_id,
			p.department_id, p.team_id, COALESCE(p.department_id, t.department_id) AS within
		FROM thunderdome.project p
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
		WHERE p.id = $1
	)
	SELECT organization_id, department_id, team_id, ` + db.ReviewsHidden("organization_id", "within", "team_id") + `
	FROM owner`

type projectScope struct {
	organizationID, departmentID, teamID sql.NullString
}

// openProject finds what the project's reviews come under, refusing one with reviews off
func openProject(ctx context.Context, q querier, projectID string) (projectScope, error) {
	scope := projectScope{}
	var off bool
	err := q.QueryRowContext(ctx, projectOwner, projectID).Scan(&scope.organizationID, &scope.departmentID,
		&scope.teamID, &off)
	if errors.Is(err, sql.ErrNoRows) {
		return scope, thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return scope, fmt.Errorf("project review scope error: %w", err)
	}
	if off {
		return scope, thunderdome.ErrReviewCycleOff
	}

	return scope, nil
}

// participant is true of those on the project of cycle c who can review and be reviewed in it
func participant(user string) string {
	return `(` + db.ReviewProjectMember("c.project_id", user) + ` AND ` + db.ReviewWriterCurrent("c", user) + `
		AND EXISTS (SELECT 1 FROM thunderdome.users WHERE id = ` + user + ` AND type <> 'GUEST'))`
}

// projectCandidates is every pairing those on the project of cycle $1 give, as candidate(review_type, reviewer_id,
// subject_id): each reviews themselves and all the others
var projectCandidates = `WITH people AS (
		SELECT u.id FROM thunderdome.review_cycle c
		JOIN thunderdome.users u ON ` + participant("u.id") + `
		WHERE c.id = $1
	), candidate AS (
		SELECT CASE WHEN a.id = b.id THEN 'self' ELSE 'peer' END AS review_type, a.id AS reviewer_id, b.id AS subject_id
		FROM people a, people b
	)`

// ProjectReviewCreate sets up a peer review among those on the project. The settings and content must be normalized.
// templateID is empty for a starter.
func (s *Service) ProjectReviewCreate(ctx context.Context, projectID string, userID string,
	settings thunderdome.ReviewCycleSettings, anonymous bool, content thunderdome.ReviewTemplateContent,
	templateID string, templateVersion int,
) (string, error) {
	due, err := json.Marshal(settings.DueDates)
	if err != nil {
		return "", fmt.Errorf("project review due dates error: %w", err)
	}
	encoded, err := json.Marshal(content)
	if err != nil {
		return "", fmt.Errorf("project review content error: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("create project review begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	scope, err := openProject(ctx, tx, projectID)
	if err != nil {
		return "", err
	}

	var cycleID string
	if err := tx.QueryRowContext(ctx, `INSERT INTO thunderdome.review_cycle (organization_id, department_id, team_id,
			project_id, anonymous, name, period_kind, start_date, end_date, due_dates, template_id, template_version,
			content, created_by, scope, peer_count, peer_cap)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11, '')::uuid, NULLIF($12, 0), $13, $14, 'project',
			$15, $16)
		RETURNING id`,
		scope.organizationID, scope.departmentID, scope.teamID, projectID, anonymous, settings.Name,
		settings.PeriodKind, settings.StartDate, settings.EndDate, string(due), templateID, templateVersion,
		string(encoded), userID, settings.PeerCount, settings.PeerCap,
	).Scan(&cycleID); err != nil {
		return "", fmt.Errorf("create project review error: %w", err)
	}

	result, err := tx.ExecContext(ctx, projectCandidates+`
		INSERT INTO thunderdome.review_pairing (cycle_id, review_type, reviewer_id, subject_id)
		SELECT $1, review_type, reviewer_id, subject_id FROM candidate`, cycleID)
	if err != nil {
		return "", fmt.Errorf("create project review pairings error: %w", err)
	}
	paired, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("create project review result error: %w", err)
	}
	// everyone with everyone, so as many as the people squared
	if paired > thunderdome.ReviewProjectMaximum*thunderdome.ReviewProjectMaximum {
		return "", thunderdome.ErrReviewProjectSize
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("create project review commit error: %w", err)
	}

	return cycleID, nil
}

// ProjectReviews lists the project's peer reviews, newest first
func (s *Service) ProjectReviews(ctx context.Context, projectID string, readerID string,
) ([]*thunderdome.ReviewCycle, error) {
	return s.listCycles(ctx, owned[thunderdome.ReviewScopeProject], projectID, readerID)
}

// ProjectReview gets a project's peer review with who reviews whom, and who else could. It tells nothing of what was
// written.
func (s *Service) ProjectReview(ctx context.Context, projectID string, cycleID string, readerID string,
) (*thunderdome.ReviewCycleDetail, error) {
	if _, err := managed(ctx, s.DB, thunderdome.ReviewScopeProject, projectID, cycleID, ""); err != nil {
		return nil, err
	}
	detail, err := s.cycleDetail(ctx, cycleID, readerID)
	if err != nil {
		return nil, err
	}
	if detail.ReleasedDate != nil {
		return detail, nil
	}
	detail.Available, err = pairings(ctx, s.DB, projectCandidates+
		` SELECT '', p.review_type, rv.id::text, rv.name, su.id, su.name, '', FALSE FROM candidate p`+pairingJoins+`
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.review_pairing a WHERE a.cycle_id = $1
			AND a.review_type = p.review_type AND a.reviewer_id = p.reviewer_id AND a.subject_id = p.subject_id)
			AND p.subject_id <> $2`+pairingOrder, cycleID, readerID)
	if err != nil {
		return nil, err
	}

	return detail, nil
}

// ProjectReviewAddPairings puts back pairings among those on the project, until it is released. All are added or none.
func (s *Service) ProjectReviewAddPairings(ctx context.Context, projectID string, cycleID string, actorID string,
	keys []thunderdome.ReviewPairingKey,
) error {
	for _, key := range keys {
		if key.SubjectID == actorID {
			return thunderdome.ErrReviewCycleOwnReview
		}
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("add project review pairings begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	row, err := managed(ctx, tx, thunderdome.ReviewScopeProject, projectID, cycleID, "FOR UPDATE")
	if err != nil {
		return err
	}
	if row.closed {
		return thunderdome.ErrReviewCycleClosed
	}
	if _, err := openProject(ctx, tx, projectID); err != nil {
		return err
	}
	var released bool
	if err := tx.QueryRowContext(ctx, `SELECT released_date IS NOT NULL FROM thunderdome.review_cycle WHERE id = $1`,
		cycleID).Scan(&released); err != nil {
		return fmt.Errorf("add project review pairings error: %w", err)
	}
	if released {
		return thunderdome.ErrReviewCyclePairingInvalid
	}

	for _, key := range keys {
		var allowed bool
		if err := tx.QueryRowContext(ctx, projectCandidates+`, added AS (
			INSERT INTO thunderdome.review_pairing (cycle_id, review_type, reviewer_id, subject_id)
			SELECT $1, review_type, reviewer_id, subject_id FROM candidate
			WHERE review_type = $2 AND reviewer_id = $3 AND subject_id = $4
			ON CONFLICT DO NOTHING)
			SELECT EXISTS (SELECT 1 FROM candidate WHERE review_type = $2 AND reviewer_id = $3 AND subject_id = $4)`,
			cycleID, key.Type, key.ReviewerID, key.SubjectID,
		).Scan(&allowed); err != nil {
			return fmt.Errorf("add project review pairing error: %w", err)
		}
		if !allowed {
			return thunderdome.ErrReviewCyclePairingInvalid
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("add project review pairings commit error: %w", err)
	}

	return nil
}
