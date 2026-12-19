// Package reviewcycle keeps periodic review cycles and who reviews whom in them.
package reviewcycle

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the review cycle database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// owned is true of a cycle c that the organization, department or team, $1, manages. An organization's admins manage
// every cycle in it. Only these are ever put in a statement.
var owned = map[thunderdome.ScopeFeatureKind]string{
	thunderdome.ScopeFeatureOrganization: `c.organization_id = $1 AND c.scope <> 'project'`,
	thunderdome.ScopeFeatureDepartment: `c.department_id = $1 AND c.scope <> 'project' AND c.organization_id =
		(SELECT organization_id FROM thunderdome.organization_department WHERE id = $1)`,
	thunderdome.ScopeFeatureTeam: `c.team_id = $1 AND c.scope <> 'project' AND c.organization_id =
		(SELECT COALESCE(t.organization_id, od.organization_id) FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id WHERE t.id = $1)`,
	thunderdome.ReviewScopeProject: `c.project_id = $1 AND c.scope = 'project'`,
}

// organizationOf finds the organization of what would run a cycle, and whether reviews are turned off there, $1 being
// its ID
var organizationOf = map[thunderdome.ScopeFeatureKind]string{
	thunderdome.ScopeFeatureOrganization: `SELECT o.id, ` + db.ReviewsHidden("o.id", "NULL::uuid", "NULL::uuid") + `
		FROM thunderdome.organization o WHERE o.id = $1`,
	thunderdome.ScopeFeatureDepartment: `SELECT od.organization_id, ` + db.ReviewsHidden("od.organization_id", "od.id", "NULL::uuid") + `
		FROM thunderdome.organization_department od WHERE od.id = $1`,
	thunderdome.ScopeFeatureTeam: `SELECT COALESCE(t.organization_id, od.organization_id), ` +
		db.ReviewsHidden("COALESCE(t.organization_id, od.organization_id)", "t.department_id", "t.id") + `
		FROM thunderdome.team t LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
		WHERE t.id = $1`,
}

// participants are the people a cycle reviews, $1 being its organization and $2 its department or team. Viewers only
// look on.
var participants = map[thunderdome.ScopeFeatureKind]string{
	thunderdome.ScopeFeatureOrganization: `SELECT m.user_id FROM members m
		WHERE $2::uuid IS NULL`,
	thunderdome.ScopeFeatureDepartment: `SELECT m.user_id FROM members m
		JOIN thunderdome.active_department_user du ON du.user_id = m.user_id AND du.department_id = $2 AND du.role <> 'VIEWER'`,
	thunderdome.ScopeFeatureTeam: `SELECT m.user_id FROM members m
		JOIN thunderdome.active_team_user tu ON tu.user_id = m.user_id AND tu.team_id = $2 AND tu.role <> 'VIEWER'`,
}

// candidates is every pairing the reporting lines allow now, as candidate(review_type, reviewer_id, subject_id).
// $3 lists the kinds of review and $4 is how many reports upward reviews need.
func candidates(kind thunderdome.ScopeFeatureKind) string {
	return fmt.Sprintf(`WITH members AS (
		SELECT ou.user_id FROM thunderdome.active_organization_user ou
		JOIN thunderdome.users u ON u.id = ou.user_id AND u.type <> 'GUEST'
		WHERE ou.organization_id = $1 AND ou.role <> 'VIEWER'
			AND NOT EXISTS (SELECT 1 FROM thunderdome.active_department_user du
				JOIN thunderdome.organization_department od ON od.id = du.department_id AND od.organization_id = $1
				JOIN thunderdome.department_hidden_feature h ON h.department_id = od.id AND h.feature = 'reviews'
				WHERE du.user_id = ou.user_id)
	), participants AS (%s),
	links AS (
		SELECT l.user_id, l.lead_id, l.role_kind, COALESCE(r.can_write_reviews, FALSE) AS writes
		FROM thunderdome.organization_reporting_link l
		JOIN thunderdome.organization o ON o.id = l.organization_id AND o.structure_enabled
		LEFT JOIN thunderdome.organization_role r ON r.id = l.role_id
		WHERE l.organization_id = $1 AND l.ended_at IS NULL
			AND l.user_id IN (SELECT user_id FROM members) AND l.lead_id IN (SELECT user_id FROM members)
	), upward AS (
		SELECT DISTINCT user_id AS reviewer_id, lead_id AS subject_id FROM links
		WHERE role_kind = 'reporting' AND lead_id IN (SELECT user_id FROM participants)
	), candidate AS (
		SELECT kinds.review_type, pairs.reviewer_id, pairs.subject_id
		FROM (
			SELECT 'self' AS review_type, user_id AS reviewer_id, user_id AS subject_id FROM participants
			UNION
			SELECT 'reporting', lead_id, user_id FROM links
				WHERE writes AND user_id IN (SELECT user_id FROM participants)
			UNION
			SELECT 'upward', reviewer_id, subject_id FROM upward
				WHERE subject_id IN (SELECT subject_id FROM upward GROUP BY subject_id HAVING COUNT(*) >= $4)
		) pairs
		JOIN unnest($3::text[]) AS kinds(review_type) ON kinds.review_type = pairs.review_type
	)`, participants[kind])
}

type cycleScope struct {
	organizationID string
	// within names the department or team, none for the organization
	within sql.NullString
}

// scopeFor finds the organization a cycle of the scope belongs to, and whether reviews are turned off there
func scopeFor(ctx context.Context, q querier, kind thunderdome.ScopeFeatureKind, id string) (cycleScope, bool, error) {
	scope := cycleScope{}
	query, ok := organizationOf[kind]
	if !ok {
		return scope, false, fmt.Errorf("no review cycles are run by %q", kind)
	}
	var organizationID sql.NullString
	var off bool
	err := q.QueryRowContext(ctx, query, id).Scan(&organizationID, &off)
	if errors.Is(err, sql.ErrNoRows) {
		return scope, false, thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return scope, false, fmt.Errorf("review cycle scope error: %w", err)
	}
	if !organizationID.Valid {
		return scope, false, thunderdome.ErrReviewCycleNoOrganization
	}
	scope.organizationID = organizationID.String
	if kind != thunderdome.ScopeFeatureOrganization {
		scope.within = sql.NullString{String: id, Valid: true}
	}

	return scope, off, nil
}

// the cycle's kind of scope and what names it
const cycleColumns = `c.id,
	CASE WHEN c.scope = 'project' THEN 'project' WHEN c.team_id IS NOT NULL THEN 'team' WHEN c.department_id IS NOT NULL THEN 'department'
		ELSE 'organization' END,
	COALESCE(pj.name, t.name, d.name, o.name, ''), c.name, c.period_kind, c.start_date::text, c.end_date::text, c.due_dates,
	c.content->>'name', c.created_date,
	(SELECT COUNT(*) FROM thunderdome.review_pairing a WHERE a.cycle_id = c.id
		AND NOT (a.review_type = 'upward' AND a.subject_id = $2)),
	(SELECT COUNT(*) FROM thunderdome.review_pairing a WHERE a.cycle_id = c.id
		AND (a.submitted_date IS NOT NULL OR (a.review_type = 'upward' AND a.reopened_date IS NOT NULL))
		AND NOT (a.review_type IN ('upward', 'peer') AND a.subject_id = $2)),
	c.closed_date, c.peer_count, c.peer_cap, c.released_date, c.anonymous`

const cycleJoins = `thunderdome.review_cycle c
	LEFT JOIN thunderdome.organization o ON o.id = c.organization_id
	LEFT JOIN thunderdome.project pj ON pj.id = c.project_id
	LEFT JOIN thunderdome.organization_department d ON d.id = c.department_id
	LEFT JOIN thunderdome.team t ON t.id = c.team_id`

func scanCycle(row interface{ Scan(...any) error }) (*thunderdome.ReviewCycle, error) {
	cycle := &thunderdome.ReviewCycle{HRReviewers: make([]*thunderdome.ReviewPerson, 0)}
	var due []byte
	if err := row.Scan(&cycle.ID, &cycle.Scope, &cycle.ScopeName, &cycle.Name, &cycle.PeriodKind, &cycle.StartDate,
		&cycle.EndDate, &due, &cycle.TemplateName, &cycle.CreatedDate, &cycle.PairingCount,
		&cycle.SubmittedCount, &cycle.ClosedDate, &cycle.PeerCount, &cycle.PeerCap,
		&cycle.ReleasedDate, &cycle.Anonymous); err != nil {
		return nil, err
	}

	return cycle, json.Unmarshal(due, &cycle.DueDates)
}

// addHRReviewers names the HR reviewers of the cycles
func (s *Service) addHRReviewers(ctx context.Context, cycles ...*thunderdome.ReviewCycle) error {
	byID := make(map[string]*thunderdome.ReviewCycle, len(cycles))
	ids := make([]string, 0, len(cycles))
	for _, cycle := range cycles {
		byID[cycle.ID] = cycle
		ids = append(ids, cycle.ID)
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT h.cycle_id, u.id, u.name
		FROM thunderdome.review_cycle_hr_reviewer h
		JOIN thunderdome.users u ON u.id = h.user_id
		JOIN thunderdome.review_cycle c ON c.id = h.cycle_id
		JOIN thunderdome.active_organization_user ou ON ou.organization_id = c.organization_id AND ou.user_id = h.user_id
			AND ou.role <> 'VIEWER'
		WHERE h.cycle_id = ANY($1::text[]::uuid[]) ORDER BY lower(u.name), u.id`, ids)
	if err != nil {
		return fmt.Errorf("review cycle HR reviewers error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var cycleID string
		person := &thunderdome.ReviewPerson{}
		if err := rows.Scan(&cycleID, &person.ID, &person.Name); err != nil {
			return fmt.Errorf("review cycle HR reviewers scan error: %w", err)
		}
		byID[cycleID].HRReviewers = append(byID[cycleID].HRReviewers, person)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("review cycle HR reviewers rows error: %w", err)
	}

	return nil
}

// ReviewCycles lists the cycles the organization, department or team manages, newest first
func (s *Service) ReviewCycles(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	readerID string,
) ([]*thunderdome.ReviewCycle, error) {
	condition, ok := owned[kind]
	if !ok {
		return nil, fmt.Errorf("no review cycles are run by %q", kind)
	}
	// says why when the scope can't run cycles at all
	if _, _, err := scopeFor(ctx, s.DB, kind, id); err != nil {
		return nil, err
	}

	return s.listCycles(ctx, condition, id, readerID)
}

// listCycles lists the cycles the condition selects, newest first
func (s *Service) listCycles(ctx context.Context, condition string, id string, readerID string,
) ([]*thunderdome.ReviewCycle, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+cycleColumns+` FROM `+cycleJoins+`
		WHERE `+condition+` ORDER BY c.created_date DESC, c.id`, id, readerID)
	if err != nil {
		return nil, fmt.Errorf("list review cycles error: %w", err)
	}
	defer rows.Close()

	cycles := make([]*thunderdome.ReviewCycle, 0)
	for rows.Next() {
		cycle, err := scanCycle(rows)
		if err != nil {
			return nil, fmt.Errorf("list review cycles scan error: %w", err)
		}
		cycles = append(cycles, cycle)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list review cycles rows error: %w", err)
	}

	return cycles, s.addHRReviewers(ctx, cycles...)
}

// cycleRow is what of a managed cycle is needed to work out its pairings
type cycleRow struct {
	kind  thunderdome.ScopeFeatureKind
	scope cycleScope
	types []string
	// closed takes no more writing, so nothing is taken from it either
	closed bool
}

// managed finds a cycle the organization, department or team manages
func managed(ctx context.Context, q querier, kind thunderdome.ScopeFeatureKind, id string, cycleID string,
	lock string,
) (cycleRow, error) {
	row := cycleRow{}
	condition, ok := owned[kind]
	if !ok {
		return row, fmt.Errorf("no review cycles are run by %q", kind)
	}
	var due []byte
	err := q.QueryRowContext(ctx, `SELECT COALESCE(c.organization_id::text, ''), c.scope, COALESCE(c.team_id, c.department_id), c.due_dates,
			c.closed_date IS NOT NULL
		FROM thunderdome.review_cycle c WHERE `+condition+` AND c.id = $2 `+lock, id, cycleID,
	).Scan(&row.scope.organizationID, &row.kind, &row.scope.within, &due, &row.closed)
	if errors.Is(err, sql.ErrNoRows) {
		return row, thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return row, fmt.Errorf("get review cycle error: %w", err)
	}
	settings := thunderdome.ReviewCycleSettings{}
	if err := json.Unmarshal(due, &settings.DueDates); err != nil {
		return row, fmt.Errorf("get review cycle due dates error: %w", err)
	}
	row.types = settings.ReviewTypes()

	return row, nil
}

func pairings(ctx context.Context, q querier, query string, args ...any) ([]*thunderdome.ReviewPairing, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("review pairings error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.ReviewPairing, 0)
	for rows.Next() {
		p := &thunderdome.ReviewPairing{}
		if err := rows.Scan(&p.ID, &p.Type, &p.Reviewer.ID, &p.Reviewer.Name, &p.Subject.ID, &p.Subject.Name,
			&p.Status, &p.Overdue); err != nil {
			return nil, fmt.Errorf("review pairings scan error: %w", err)
		}
		found = append(found, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("review pairings rows error: %w", err)
	}

	return found, nil
}

const pairingOrder = ` ORDER BY lower(su.name), su.id, p.review_type, lower(rv.name), rv.id, 1`

const pairingJoins = ` JOIN thunderdome.users rv ON rv.id = p.reviewer_id
	JOIN thunderdome.users su ON su.id = p.subject_id`

// ReviewCycle gets a cycle with who reviews whom, and what else the reporting lines would allow. The reader is not
// told who reviews them upward, nor offered pairings about themselves.
func (s *Service) ReviewCycle(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string,
	readerID string,
) (*thunderdome.ReviewCycleDetail, error) {
	row, err := managed(ctx, s.DB, kind, id, cycleID, "")
	if err != nil {
		return nil, err
	}
	detail, err := s.cycleDetail(ctx, cycleID, readerID)
	if err != nil {
		return nil, err
	}
	detail.Available, err = pairings(ctx, s.DB, candidates(row.kind)+
		` SELECT '', p.review_type, rv.id::text, rv.name, su.id, su.name, '', FALSE FROM candidate p`+pairingJoins+`
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.review_pairing a WHERE a.cycle_id = $5
			AND a.review_type = p.review_type AND a.reviewer_id = p.reviewer_id AND a.subject_id = p.subject_id)
			AND p.subject_id <> $6`+
		pairingOrder,
		row.scope.organizationID, row.scope.within, row.types, thunderdome.ReviewUpwardMinimum, cycleID, readerID)
	if err != nil {
		return nil, err
	}
	if slices.Contains(row.types, thunderdome.ReviewTypePeer) && !row.closed {
		if err := s.peerOptions(ctx, cycleID, readerID, detail); err != nil {
			return nil, err
		}
		if detail.PeerPending, err = s.pendingPeers(ctx, cycleID, readerID); err != nil {
			return nil, err
		}
	}

	return detail, nil
}

// cyclePairings lists who reviews whom, leaving out what the reader may not know about themselves
func (s *Service) cyclePairings(ctx context.Context, cycleID string, readerID string,
) ([]*thunderdome.ReviewPairing, error) {
	return pairings(ctx, s.DB,
		`SELECT p.id, p.review_type, COALESCE(rv.id::text, ''), COALESCE(rv.name, ''), su.id, su.name,
			CASE WHEN p.review_type = 'upward' OR (p.review_type = 'peer' AND p.subject_id = $2) THEN ''
				ELSE `+statusOf+` END,
			p.review_type <> 'upward' AND NOT (p.review_type = 'peer' AND p.subject_id = $2) AND `+overdue+`
		FROM thunderdome.review_pairing p
		JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
		LEFT JOIN thunderdome.users rv ON rv.id = p.reviewer_id
		JOIN thunderdome.users su ON su.id = p.subject_id
		WHERE p.cycle_id = $1
			AND NOT (p.review_type = 'upward' AND p.subject_id = $2)`+pairingOrder, cycleID, readerID)
}

// cycleDetail gets a managed cycle with its pairings, offering none to add
func (s *Service) cycleDetail(ctx context.Context, cycleID string, readerID string,
) (*thunderdome.ReviewCycleDetail, error) {
	cycle, err := scanCycle(s.DB.QueryRowContext(ctx,
		`SELECT `+cycleColumns+` FROM `+cycleJoins+` WHERE c.id = $1`, cycleID, readerID))
	if err != nil {
		return nil, fmt.Errorf("get review cycle error: %w", err)
	}
	if err := s.addHRReviewers(ctx, cycle); err != nil {
		return nil, err
	}

	detail := &thunderdome.ReviewCycleDetail{ReviewCycle: *cycle}
	detail.Pairings, err = s.cyclePairings(ctx, cycleID, readerID)
	if err != nil {
		return nil, err
	}
	detail.PeerSubjects, detail.PeerChoices = []*thunderdome.ReviewPerson{}, []*thunderdome.ReviewPeer{}
	detail.PeerPending = []*thunderdome.ReviewPairing{}
	detail.Sharing = []*thunderdome.ReviewSharing{}
	if detail.ReleasedDate != nil {
		if detail.Sharing, err = s.sharing(ctx, cycleID); err != nil {
			return nil, err
		}
		// leads share nothing in a project review, so who they are is not told
		if detail.Scope == thunderdome.ReviewScopeProject {
			for _, shared := range detail.Sharing {
				shared.Leads = []*thunderdome.ReviewPerson{}
			}
		}
	}
	detail.Available = []*thunderdome.ReviewPairing{}
	if detail.Completion, err = s.completion(ctx, cycleID, readerID); err != nil {
		return nil, err
	}

	return detail, nil
}

// ReviewCycleCreate sets up a cycle for the organization, department or team with the pairings its reporting lines
// give. The settings and content must be normalized. templateID is empty for a starter.
func (s *Service) ReviewCycleCreate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, userID string,
	settings thunderdome.ReviewCycleSettings, content thunderdome.ReviewTemplateContent, templateID string,
	templateVersion int,
) (string, error) {
	due, err := json.Marshal(settings.DueDates)
	if err != nil {
		return "", fmt.Errorf("review cycle due dates error: %w", err)
	}
	encoded, err := json.Marshal(content)
	if err != nil {
		return "", fmt.Errorf("review cycle content error: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("create review cycle begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	scope, off, err := scopeFor(ctx, tx, kind, id)
	if err != nil {
		return "", err
	}
	if off {
		return "", thunderdome.ErrReviewCycleOff
	}

	var departmentID, teamID sql.NullString
	switch kind {
	case thunderdome.ScopeFeatureDepartment:
		departmentID = scope.within
	case thunderdome.ScopeFeatureTeam:
		teamID = scope.within
	}

	var cycleID string
	if err := tx.QueryRowContext(ctx, `INSERT INTO thunderdome.review_cycle (organization_id, department_id, team_id,
			name, period_kind, start_date, end_date, due_dates, template_id, template_version, content, created_by, scope,
			peer_count, peer_cap)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, '')::uuid, NULLIF($10, 0), $11, $12, $13, $14, $15)
		RETURNING id`,
		scope.organizationID, departmentID, teamID, settings.Name, settings.PeriodKind, settings.StartDate,
		settings.EndDate, string(due), templateID, templateVersion, string(encoded), userID, string(kind), settings.PeerCount, settings.PeerCap,
	).Scan(&cycleID); err != nil {
		return "", fmt.Errorf("create review cycle error: %w", err)
	}

	if _, err := tx.ExecContext(ctx, candidates(kind)+`
		INSERT INTO thunderdome.review_pairing (cycle_id, review_type, reviewer_id, subject_id)
		SELECT $5, review_type, reviewer_id, subject_id FROM candidate`,
		scope.organizationID, scope.within, settings.ReviewTypes(), thunderdome.ReviewUpwardMinimum, cycleID); err != nil {
		return "", fmt.Errorf("create review cycle pairings error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("create review cycle commit error: %w", err)
	}

	return cycleID, nil
}

// ReviewCycleDelete removes a cycle and its pairings
func (s *Service) ReviewCycleDelete(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	cycleID string,
) error {
	condition, ok := owned[kind]
	if !ok {
		return fmt.Errorf("no review cycles are run by %q", kind)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete review cycle begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// locks out submissions while looking for them
	var found string
	err = tx.QueryRowContext(ctx,
		`SELECT c.id FROM thunderdome.review_cycle c WHERE `+condition+` AND c.id = $2 FOR UPDATE`, id, cycleID,
	).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return fmt.Errorf("delete review cycle error: %w", err)
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.review_cycle WHERE id = $1 AND NOT EXISTS
		(SELECT 1 FROM thunderdome.review_pairing WHERE cycle_id = $1
			AND (submitted_date IS NOT NULL OR reopened_date IS NOT NULL))
		AND released_date IS NULL`, cycleID)
	if err != nil {
		return fmt.Errorf("delete review cycle error: %w", err)
	}
	if err := affected(result, thunderdome.ErrReviewCycleHasReviews); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("delete review cycle commit error: %w", err)
	}

	return nil
}

func affected(result sql.Result, none error) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("review cycle result error: %w", err)
	}
	if rows == 0 {
		return none
	}

	return nil
}

// pruneUpward drops the upward reviews of anyone left with too few to stay unnamed
func pruneUpward(ctx context.Context, q querier, cycleID string) error {
	_, err := q.ExecContext(ctx, `DELETE FROM thunderdome.review_pairing
		WHERE cycle_id = $1 AND review_type = 'upward' AND subject_id IN (
			SELECT subject_id FROM thunderdome.review_pairing WHERE cycle_id = $1 AND review_type = 'upward'
			GROUP BY subject_id HAVING COUNT(*) FILTER (
				WHERE reviewer_id IS NOT NULL OR submitted_date IS NOT NULL OR reopened_date IS NOT NULL OR released_answers IS NOT NULL) < $2)`, cycleID, thunderdome.ReviewUpwardMinimum)
	if err != nil {
		return fmt.Errorf("prune upward reviews error: %w", err)
	}

	return nil
}

// ReviewCycleAddPairings adds pairings the reporting lines allow. All are added or none.
func (s *Service) ReviewCycleAddPairings(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	cycleID string, actorID string, keys []thunderdome.ReviewPairingKey,
) error {
	for _, key := range keys {
		if key.SubjectID == actorID {
			return thunderdome.ErrReviewCycleOwnReview
		}
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("add review pairings begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	row, err := managed(ctx, tx, kind, id, cycleID, "FOR UPDATE")
	if err != nil {
		return err
	}
	if err := takesPairings(ctx, tx, row); err != nil {
		return err
	}

	for _, key := range keys {
		if key.Type == thunderdome.ReviewTypePeer {
			if !slices.Contains(row.types, thunderdome.ReviewTypePeer) {
				return thunderdome.ErrReviewCyclePairingInvalid
			}
			if err := addPeer(ctx, tx, cycleID, key.ReviewerID, key.SubjectID); err != nil {
				return err
			}
			continue
		}
		var allowed bool
		if err := tx.QueryRowContext(ctx, candidates(row.kind)+`, added AS (
			INSERT INTO thunderdome.review_pairing (cycle_id, review_type, reviewer_id, subject_id)
			SELECT $5, review_type, reviewer_id, subject_id FROM candidate
			WHERE review_type = $6 AND reviewer_id = $7 AND subject_id = $8
			ON CONFLICT DO NOTHING)
			SELECT EXISTS (SELECT 1 FROM candidate WHERE review_type = $6 AND reviewer_id = $7 AND subject_id = $8)`,
			row.scope.organizationID, row.scope.within, row.types, thunderdome.ReviewUpwardMinimum, cycleID,
			key.Type, key.ReviewerID, key.SubjectID,
		).Scan(&allowed); err != nil {
			return fmt.Errorf("add review pairing error: %w", err)
		}
		if !allowed {
			return thunderdome.ErrReviewCyclePairingInvalid
		}
	}

	if err := pruneUpward(ctx, tx, cycleID); err != nil {
		return err
	}
	// too few upward reviews added together leave nothing of them
	for _, key := range keys {
		var kept bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.review_pairing
			WHERE cycle_id = $1 AND review_type = $2 AND reviewer_id = $3 AND subject_id = $4)`,
			cycleID, key.Type, key.ReviewerID, key.SubjectID).Scan(&kept); err != nil {
			return fmt.Errorf("add review pairing check error: %w", err)
		}
		if !kept {
			return thunderdome.ErrReviewCyclePairingInvalid
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("add review pairings commit error: %w", err)
	}

	return nil
}

// takesPairings says why a cycle can't be paired any further
func takesPairings(ctx context.Context, q querier, row cycleRow) error {
	if row.closed {
		return thunderdome.ErrReviewCycleClosed
	}
	scopeID := row.scope.organizationID
	if row.kind != thunderdome.ScopeFeatureOrganization {
		// what set it up is gone, so there is no one left to pair
		if !row.scope.within.Valid {
			return thunderdome.ErrReviewCyclePairingInvalid
		}
		scopeID = row.scope.within.String
	}
	// reviews turned off since it was set up take no more
	_, off, err := scopeFor(ctx, q, row.kind, scopeID)
	if err != nil {
		return err
	}
	if off {
		return thunderdome.ErrReviewCycleOff
	}

	return nil
}

// ReviewCycleRemovePairing removes a pairing, and the other upward reviews of its subject when too few would be left
func (s *Service) ReviewCycleRemovePairing(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	cycleID string, actorID string, pairingID string,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("remove review pairing begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	row, err := managed(ctx, tx, kind, id, cycleID, "FOR UPDATE")
	if err != nil {
		return err
	}
	if row.closed {
		return thunderdome.ErrReviewCycleClosed
	}
	var subjectID, reviewType string
	var submitted bool
	err = tx.QueryRowContext(ctx, `DELETE FROM thunderdome.review_pairing WHERE cycle_id = $1 AND id = $2
		RETURNING subject_id, review_type,
			submitted_date IS NOT NULL OR reopened_date IS NOT NULL OR released_answers IS NOT NULL`, cycleID, pairingID,
	).Scan(&subjectID, &reviewType, &submitted)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return fmt.Errorf("remove review pairing error: %w", err)
	}
	// rolled back: in a project review only peer pairings are trimmed
	if kind == thunderdome.ReviewScopeProject && reviewType == thunderdome.ReviewTypeSelf {
		return thunderdome.ErrReviewCyclePairingInvalid
	}
	// rolled back, being the actor's own
	if subjectID == actorID {
		return thunderdome.ErrReviewCycleOwnReview
	}
	// an upward review is kept once any of that person's is submitted, so that refusing doesn't tell whose is in
	if reviewType == thunderdome.ReviewTypeUpward {
		if err := tx.QueryRowContext(ctx, `SELECT $3 OR EXISTS (SELECT 1 FROM thunderdome.review_pairing
			WHERE cycle_id = $1 AND subject_id = $2 AND review_type = 'upward'
				AND (submitted_date IS NOT NULL OR reopened_date IS NOT NULL OR released_answers IS NOT NULL))`,
			cycleID, subjectID, submitted).Scan(&submitted); err != nil {
			return fmt.Errorf("remove review pairing check error: %w", err)
		}
	}
	if submitted {
		return thunderdome.ErrReviewSubmitted
	}
	if err := pruneUpward(ctx, tx, cycleID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("remove review pairing commit error: %w", err)
	}

	return nil
}

// ReviewCycleSetHRReviewers replaces the HR reviewers of a cycle of the organization, who must be members of it.
// Only for the organization's admins.
func (s *Service) ReviewCycleSetHRReviewers(ctx context.Context, organizationID string, cycleID string,
	userIDs []string,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set HR reviewers begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := managed(ctx, tx, thunderdome.ScopeFeatureOrganization, organizationID, cycleID, "FOR UPDATE"); err != nil {
		return err
	}
	var late bool
	if err := tx.QueryRowContext(ctx, `SELECT (EXISTS (SELECT 1 FROM thunderdome.review_pairing
			WHERE cycle_id = $1 AND (submitted_date IS NOT NULL OR reopened_date IS NOT NULL))
		OR EXISTS (SELECT 1 FROM thunderdome.review_cycle WHERE id = $1 AND released_date IS NOT NULL))
		AND EXISTS (SELECT 1 FROM unnest($2::text[]::uuid[]) AS named(id) WHERE NOT EXISTS
			(SELECT 1 FROM thunderdome.review_cycle_hr_reviewer h WHERE h.cycle_id = $1 AND h.user_id = named.id))`,
		cycleID, userIDs).Scan(&late); err != nil {
		return fmt.Errorf("check HR reviewers error: %w", err)
	}
	if late {
		return thunderdome.ErrReviewCycleHRLate
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.review_cycle_hr_reviewer WHERE cycle_id = $1`, cycleID); err != nil {
		return fmt.Errorf("clear HR reviewers error: %w", err)
	}
	for _, userID := range userIDs {
		var member bool
		if err := tx.QueryRowContext(ctx, `WITH member AS (
				SELECT ou.user_id FROM thunderdome.active_organization_user ou
				JOIN thunderdome.users u ON u.id = ou.user_id AND u.type <> 'GUEST'
				WHERE ou.organization_id = $1 AND ou.user_id = $3 AND ou.role <> 'VIEWER'
			), added AS (
				INSERT INTO thunderdome.review_cycle_hr_reviewer (cycle_id, user_id)
				SELECT $2, user_id FROM member ON CONFLICT DO NOTHING
			)
			SELECT EXISTS (SELECT 1 FROM member)`, organizationID, cycleID, userID).Scan(&member); err != nil {
			return fmt.Errorf("add HR reviewer error: %w", err)
		}
		if !member {
			return thunderdome.ErrReviewCycleHRInvalid
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set HR reviewers commit error: %w", err)
	}

	return nil
}
