// Package objective holds the objectives and key results of teams, departments and organizations, and how far along
// they are.
package objective

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the PostgreSQL implementation of the objectives data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	// ProjectsOff is whether the instance has Projects turned off
	ProjectsOff bool
	// RisksOff is whether the instance has risk registers turned off
	RisksOff bool
}

// queryer is what a query is run on, the database or a transaction
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// scopeColumn is the objective column holding the owner, and the owner's ID
func scopeColumn(scope thunderdome.ObjectiveScope) (string, string, error) {
	switch {
	case scope.TeamID != "":
		return "team_id", scope.TeamID, nil
	case scope.DepartmentID != "":
		return "department_id", scope.DepartmentID, nil
	case scope.OrganizationID != "":
		return "organization_id", scope.OrganizationID, nil
	}

	return "", "", thunderdome.ErrObjectiveNotFound
}

// viewerParam is the viewer ID for the access conditions, empty for a global admin who can open everything
func viewerParam(viewer thunderdome.ItemViewer) string {
	if viewer.IsAdmin {
		return ""
	}

	return viewer.UserID
}

// inScope is the condition over the objective `o` that it is owned by the team, department or organization the column
// names, or by one in it, the owner's ID being the SQL expression
func inScope(column string, owner string) string {
	switch column {
	case "team_id":
		return `o.team_id = ` + owner
	case "department_id":
		return `(o.department_id = ` + owner + ` OR o.team_id IN (
			SELECT id FROM thunderdome.team WHERE department_id = ` + owner + `))`
	default:
		return `(o.organization_id = ` + owner + `
			OR o.department_id IN (SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `)
			OR o.team_id IN (SELECT id FROM thunderdome.team WHERE organization_id = ` + owner + `
				OR department_id IN (SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `)))`
	}
}

// aboveScope is the condition over the objective `a` that it is owned by the scope the column names or one above it,
// the scope's ID being the SQL expression
func aboveScope(a string, column string, owner string) string {
	switch column {
	case "team_id":
		return `(` + a + `.team_id = ` + owner + ` OR ` + a + `.department_id = (SELECT department_id FROM thunderdome.team
				WHERE id = ` + owner + `)
			OR ` + a + `.organization_id = (SELECT COALESCE(t.organization_id, od.organization_id) FROM thunderdome.team t
				LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id WHERE t.id = ` + owner + `))`
	case "department_id":
		return `(` + a + `.department_id = ` + owner + ` OR ` + a + `.organization_id = (SELECT organization_id
			FROM thunderdome.organization_department WHERE id = ` + owner + `))`
	default:
		return a + `.organization_id = ` + owner
	}
}

// access is the condition that the user, an SQL expression for their ID as text, is in the team, department or
// organization the SQL expressions name, or is an admin of one above it. adminOnly asks for an admin of the scope
// itself. allowAll lets an empty user through, who is a global admin.
func access(team string, department string, organization string, user string, adminOnly bool, allowAll bool) string {
	viewer := `NULLIF(` + user + `::text, '')::uuid`
	role := ""
	if adminOnly {
		role = ` AND x.role = 'ADMIN'`
	}
	all := ""
	if allowAll {
		all = user + `::text = '' OR `
	}

	return `(` + all + `
		EXISTS (SELECT 1 FROM thunderdome.active_team_user x WHERE x.team_id = ` + team + ` AND x.user_id = ` + viewer + role + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_department_user x WHERE x.department_id = ` + department + `
			AND x.user_id = ` + viewer + role + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user x WHERE x.organization_id = ` + organization + `
			AND x.user_id = ` + viewer + role + `)
		OR EXISTS (SELECT 1 FROM thunderdome.team tt WHERE tt.id = ` + team + ` AND (
			EXISTS (SELECT 1 FROM thunderdome.active_department_user x WHERE x.department_id = tt.department_id
				AND x.user_id = ` + viewer + ` AND x.role = 'ADMIN')
			OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user x WHERE x.user_id = ` + viewer + ` AND x.role = 'ADMIN'
				AND x.organization_id = COALESCE(tt.organization_id,
					(SELECT organization_id FROM thunderdome.organization_department WHERE id = tt.department_id)))))
		OR EXISTS (SELECT 1 FROM thunderdome.organization_department dd WHERE dd.id = ` + department + `
			AND EXISTS (SELECT 1 FROM thunderdome.active_organization_user x WHERE x.organization_id = dd.organization_id
				AND x.user_id = ` + viewer + ` AND x.role = 'ADMIN')))`
}

// readable is the condition over the objective `alias` that the viewer, named by the SQL expression, can open it: they
// are in what owns it, or an admin of what is above that, or in a team or department that is below what owns it, so that
// everyone sees the objectives of the department and organization theirs roll up to
// Readable is the condition that the viewer, a parameter that is empty for an application admin, can open the
// objective or initiative `alias`
func Readable(alias string, viewer string) string {
	user := `NULLIF(` + viewer + `::text, '')::uuid`

	return `(` + access(alias+`.team_id`, alias+`.department_id`, alias+`.organization_id`, viewer, false, true) + `
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user x JOIN thunderdome.team tt ON tt.id = x.team_id
			WHERE x.user_id = ` + user + ` AND (tt.department_id = ` + alias + `.department_id
				OR tt.organization_id = ` + alias + `.organization_id
				OR tt.department_id IN (SELECT id FROM thunderdome.organization_department
					WHERE organization_id = ` + alias + `.organization_id)))
		OR EXISTS (SELECT 1 FROM thunderdome.active_department_user x
			JOIN thunderdome.organization_department dd ON dd.id = x.department_id
			WHERE x.user_id = ` + user + ` AND dd.organization_id = ` + alias + `.organization_id))`
}

// scopeExpressions are the SQL expressions of the team, department and organization an owner is, the owner's ID being
// the SQL expression
func scopeExpressions(column string, owner string) (string, string, string) {
	team, department, organization := "NULL::uuid", "NULL::uuid", "NULL::uuid"
	switch column {
	case "team_id":
		team = owner + "::uuid"
	case "department_id":
		department = owner + "::uuid"
	default:
		organization = owner + "::uuid"
	}

	return team, department, organization
}

// All queries here take the viewer as $1, the global admin being an empty one
func objectiveColumns() string {
	// the parent is named only to those who can open it
	parentReadable := Readable("po", "$1")

	return `o.id, o.title, o.description, COALESCE(o.owner_user_id::text, ''), COALESCE(ow.name, ''),
	CASE WHEN po.id IS NOT NULL AND ` + parentReadable + ` THEN po.id::text ELSE '' END,
	CASE WHEN po.id IS NOT NULL AND ` + parentReadable + ` THEN po.title ELSE '' END,
	o.period_kind, to_char(o.period_start, 'YYYY-MM-DD'), to_char(o.period_end, 'YYYY-MM-DD'), o.status, o.status_note,
	COALESCE(o.team_id::text, ''), COALESCE(o.department_id::text, ''),
	COALESCE(o.organization_id::text, (SELECT od.organization_id::text FROM thunderdome.organization_department od
		WHERE od.id = o.department_id), ''),
	COALESCE(t.name, d.name, org.name, ''),
	(SELECT COUNT(*) FROM thunderdome.objective_key_result k WHERE k.objective_id = o.id),
	(SELECT COUNT(*) FROM thunderdome.objective c WHERE c.parent_id = o.id), o.created_at, o.updated_at`
}

const objectiveFrom = `thunderdome.objective o
	LEFT JOIN thunderdome.users ow ON ow.id = o.owner_user_id
	LEFT JOIN thunderdome.objective po ON po.id = o.parent_id
	LEFT JOIN thunderdome.team t ON t.id = o.team_id
	LEFT JOIN thunderdome.organization_department d ON d.id = o.department_id
	LEFT JOIN thunderdome.organization org ON org.id = o.organization_id`

// selectObjectives is the SELECT of objectives from the conditions
func selectObjectives(where string, tail string) string {
	return `SELECT ` + objectiveColumns() + ` FROM ` + objectiveFrom + ` WHERE ` + where + ` ` + tail
}

func scanObjective(row interface{ Scan(dest ...any) error }) (*thunderdome.Objective, error) {
	o := &thunderdome.Objective{}
	if err := row.Scan(&o.ID, &o.Title, &o.Description, &o.OwnerID, &o.OwnerName, &o.ParentID, &o.ParentTitle,
		&o.PeriodKind, &o.PeriodStart, &o.PeriodEnd, &o.Status, &o.StatusNote, &o.TeamID, &o.DepartmentID,
		&o.OrganizationID, &o.ScopeName, &o.KeyResultCount, &o.ChildCount, &o.CreatedAt, &o.UpdatedAt); err != nil {
		return nil, err
	}

	return o, nil
}

func queryObjectives(ctx context.Context, q queryer, action string, query string, args ...any,
) ([]*thunderdome.Objective, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s error: %w", action, err)
	}
	defer rows.Close()

	objectives := make([]*thunderdome.Objective, 0)
	for rows.Next() {
		o, err := scanObjective(rows)
		if err != nil {
			return nil, fmt.Errorf("scan %s error: %w", action, err)
		}
		objectives = append(objectives, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s error: %w", action, err)
	}

	return objectives, nil
}

// ListObjectives gets the objectives of an owner and of the teams and departments in it that the viewer can open, those
// the filter lets through, with the objectives above them that they roll up to
func (s *Service) ListObjectives(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	filter thunderdome.ObjectiveFilter,
) ([]*thunderdome.Objective, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if err := filter.Normalize(); err != nil {
		return nil, err
	}

	args := []any{viewerParam(viewer), ownerID}
	where := inScope(column, "$2::uuid") + ` AND ` + Readable("o", "$1")
	add := func(condition string, value any) {
		args = append(args, value)
		where += ` AND ` + fmt.Sprintf(condition, len(args))
	}
	if filter.PeriodFrom != "" {
		add(`o.period_end >= $%d::date`, filter.PeriodFrom)
	}
	if filter.PeriodTo != "" {
		add(`o.period_start <= $%d::date`, filter.PeriodTo)
	}
	if filter.OwnerID != "" {
		add(`o.owner_user_id::text = $%d`, filter.OwnerID)
	}
	if filter.TeamID != "" {
		add(`o.team_id::text = $%d`, filter.TeamID)
	}
	if filter.Status != "" {
		add(`o.status = $%d`, filter.Status)
	}

	objectives, err := queryObjectives(ctx, s.DB, "list objectives",
		selectObjectives(where, `ORDER BY o.period_start DESC, LOWER(o.title), o.id`), args...)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(objectives))
	for _, o := range objectives {
		ids = append(ids, o.ID)
	}
	// what they roll up to, which may be of an owner above that has nothing else listed
	context, err := queryObjectives(ctx, s.DB, "list objective context", selectObjectives(
		`o.id IN (WITH RECURSIVE up AS (
				SELECT p.id, p.parent_id, 1 AS depth FROM thunderdome.objective p WHERE p.id = ANY($2::uuid[])
				UNION ALL
				SELECT p.id, p.parent_id, up.depth + 1 FROM thunderdome.objective p JOIN up ON p.id = up.parent_id
				WHERE up.depth <= `+fmt.Sprint(thunderdome.ObjectiveMaxDepth)+`
			) SELECT id FROM up) AND NOT (o.id = ANY($2::uuid[])) AND `+Readable("o", "$1"),
		`ORDER BY o.period_start DESC, LOWER(o.title), o.id`), viewerParam(viewer), ids)
	if err != nil {
		return nil, err
	}
	for _, o := range context {
		o.Context = true
	}
	objectives = append(objectives, context...)

	if err := s.fillProgress(ctx, s.DB, objectives); err != nil {
		return nil, err
	}

	return objectives, nil
}

// getObjective gets one of an owner's objectives without what it is made of
func (s *Service) getObjective(ctx context.Context, q queryer, scope thunderdome.ObjectiveScope,
	viewer thunderdome.ItemViewer, objectiveID string,
) (*thunderdome.Objective, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	o, err := scanObjective(q.QueryRowContext(ctx,
		selectObjectives(`o.`+column+` = $2 AND o.id = $3`, ``), viewerParam(viewer), ownerID, objectiveID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrObjectiveNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get objective error: %w", err)
	}
	if err := s.fillProgress(ctx, q, []*thunderdome.Objective{o}); err != nil {
		return nil, err
	}

	return o, nil
}

// keyResultSelect selects key results with how much of the work they count is done
const keyResultSelect = `SELECT k.id, k.objective_id, k.title, k.unit, k.source, k.start_value, k.target_value,
		k.current_value, k.position, work.total, work.done
	FROM thunderdome.objective_key_result k
	CROSS JOIN LATERAL (
		SELECT COUNT(*) AS total, COUNT(*) FILTER (WHERE s.category = 'done') AS done
		FROM (
			SELECT i.status_id FROM thunderdome.objective_key_result_item l
				JOIN thunderdome.project_item i ON i.id = l.item_id
				WHERE k.source = 'items' AND l.key_result_id = k.id AND i.archived_at IS NULL
			UNION ALL
			SELECT i.status_id FROM thunderdome.objective_key_result_item l
				JOIN thunderdome.project_item e ON e.id = l.item_id
				JOIN thunderdome.project_item i ON i.parent_id = e.id
					OR (i.id = e.id AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item c WHERE c.parent_id = e.id))
				WHERE k.source = 'epics' AND l.key_result_id = k.id AND i.archived_at IS NULL
			UNION ALL
			SELECT x.status_id FROM (
				SELECT DISTINCT i.id, i.status_id FROM thunderdome.objective_key_result_initiative l
				JOIN thunderdome.initiative_item ii ON ii.initiative_id = l.initiative_id
				JOIN thunderdome.project_item e ON e.id = ii.item_id
				JOIN thunderdome.project_item i ON i.parent_id = e.id
					OR (i.id = e.id AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item c WHERE c.parent_id = e.id))
				WHERE k.source = 'initiatives' AND l.key_result_id = k.id AND i.archived_at IS NULL
			) x
			UNION ALL
			SELECT i.status_id FROM thunderdome.objective_key_result_release l
				JOIN thunderdome.project_item i ON i.release_id = l.release_id
				WHERE k.source = 'releases' AND l.key_result_id = k.id AND i.archived_at IS NULL
		) w JOIN thunderdome.item_status s ON s.id = w.status_id AND NOT s.not_delivered
	) work`

func scanKeyResult(row interface{ Scan(dest ...any) error }) (*thunderdome.ObjectiveKeyResult, error) {
	k := &thunderdome.ObjectiveKeyResult{}
	if err := row.Scan(&k.ID, &k.ObjectiveID, &k.Title, &k.Unit, &k.Source, &k.StartValue, &k.TargetValue,
		&k.CurrentValue, &k.Position, &k.WorkTotal, &k.WorkDone); err != nil {
		return nil, err
	}
	if k.Source != thunderdome.KeyResultSourceManual {
		k.StartValue, k.TargetValue, k.CurrentValue = 0, 100, 0
		if k.WorkTotal > 0 {
			k.CurrentValue = float64(k.WorkDone) / float64(k.WorkTotal) * 100
		}
	}
	k.Progress = thunderdome.KeyResultProgress(k.StartValue, k.TargetValue, k.CurrentValue)

	return k, nil
}

func listKeyResults(ctx context.Context, q queryer, where string, args ...any) ([]*thunderdome.ObjectiveKeyResult, error) {
	rows, err := q.QueryContext(ctx, keyResultSelect+` WHERE `+where+` ORDER BY k.position, k.created_at, k.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list key results error: %w", err)
	}
	defer rows.Close()

	results := make([]*thunderdome.ObjectiveKeyResult, 0)
	for rows.Next() {
		k, err := scanKeyResult(rows)
		if err != nil {
			return nil, fmt.Errorf("scan key result error: %w", err)
		}
		results = append(results, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list key results error: %w", err)
	}

	return results, nil
}

// progressOf works out how far along the objectives are, and those that roll up to them, whether or not the viewer can
// open those. The result is by objective ID.
func (s *Service) progressOf(ctx context.Context, q queryer, ids []string) (map[string]float64, error) {
	progress := make(map[string]float64, len(ids))
	if len(ids) == 0 {
		return progress, nil
	}

	rows, err := q.QueryContext(ctx,
		`WITH RECURSIVE down AS (
			SELECT id, parent_id, 1 AS depth FROM thunderdome.objective WHERE id = ANY($1::uuid[])
			UNION
			SELECT o.id, o.parent_id, down.depth + 1 FROM thunderdome.objective o JOIN down ON o.parent_id = down.id
			WHERE down.depth <= `+fmt.Sprint(thunderdome.ObjectiveMaxDepth+1)+`
		) SELECT DISTINCT id, COALESCE(parent_id::text, '') FROM down`, ids)
	if err != nil {
		return nil, fmt.Errorf("list objective tree error: %w", err)
	}
	defer rows.Close()

	parents := make(map[string]string)
	children := make(map[string][]string)
	all := make([]string, 0)
	for rows.Next() {
		var id, parent string
		if err := rows.Scan(&id, &parent); err != nil {
			return nil, fmt.Errorf("scan objective tree error: %w", err)
		}
		parents[id] = parent
		all = append(all, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list objective tree error: %w", err)
	}
	for _, id := range all {
		if parent := parents[id]; parent != "" {
			if _, known := parents[parent]; known {
				children[parent] = append(children[parent], id)
			}
		}
	}

	results, err := listKeyResults(ctx, q, `k.objective_id = ANY($1::uuid[])`, all)
	if err != nil {
		return nil, err
	}
	own := make(map[string][]float64)
	for _, k := range results {
		own[k.ObjectiveID] = append(own[k.ObjectiveID], k.Progress)
	}

	var compute func(id string, depth int) float64
	compute = func(id string, depth int) float64 {
		if value, done := progress[id]; done {
			return value
		}
		kids := make([]float64, 0, len(children[id]))
		if depth <= thunderdome.ObjectiveMaxDepth+1 {
			for _, child := range children[id] {
				kids = append(kids, compute(child, depth+1))
			}
		}
		progress[id] = thunderdome.ObjectiveProgress(own[id], kids)

		return progress[id]
	}
	for _, id := range all {
		compute(id, 1)
	}

	return progress, nil
}

func (s *Service) fillProgress(ctx context.Context, q queryer, objectives []*thunderdome.Objective) error {
	ids := make([]string, 0, len(objectives))
	for _, o := range objectives {
		ids = append(ids, o.ID)
	}
	progress, err := s.progressOf(ctx, q, ids)
	if err != nil {
		return err
	}
	for _, o := range objectives {
		o.Progress = progress[o.ID]
	}

	return nil
}

func writeError(action string, err error) error {
	return fmt.Errorf("%s objective error: %w", action, err)
}

// checkOwnerAndParent makes sure the objective's owner is someone in the scope, and its parent an objective of the
// scope or above it that the viewer can open, which isn't below the objective itself
func checkOwnerAndParent(ctx context.Context, tx queryer, column string, ownerID string, viewer thunderdome.ItemViewer,
	objectiveID string, input thunderdome.ObjectiveInput,
) error {
	if input.OwnerID != "" {
		team, department, organization := scopeExpressions(column, "$2")
		var found bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.users u WHERE u.id = $1::uuid AND `+
				access(team, department, organization, "u.id::text", false, false)+`)`,
			input.OwnerID, ownerID).Scan(&found); err != nil {
			return writeError("check owner of", err)
		}
		if !found {
			return thunderdome.ErrObjectiveInvalid
		}
	}

	if input.ParentID != "" {
		if input.ParentID == objectiveID {
			return thunderdome.ErrObjectiveInvalid
		}
		var found bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.objective p WHERE p.id = $2::uuid AND `+
				Readable("p", "$1")+` AND `+aboveScope("p", column, "$3::uuid")+`)`,
			viewerParam(viewer), input.ParentID, ownerID).Scan(&found); err != nil {
			return writeError("check parent of", err)
		}
		if !found {
			return thunderdome.ErrObjectiveInvalid
		}

		// the parent isn't below this objective, and doesn't sit too deep to roll up through
		var depth int
		var cycle bool
		if err := tx.QueryRowContext(ctx,
			`WITH RECURSIVE up AS (
				SELECT id, parent_id, 1 AS depth FROM thunderdome.objective WHERE id = $1::uuid
				UNION ALL
				SELECT p.id, p.parent_id, up.depth + 1 FROM thunderdome.objective p JOIN up ON p.id = up.parent_id
				WHERE up.depth <= `+fmt.Sprint(thunderdome.ObjectiveMaxDepth)+`
			) SELECT COALESCE(MAX(depth), 0), COALESCE(bool_or(id = NULLIF($2, '')::uuid), FALSE) FROM up`,
			input.ParentID, objectiveID).Scan(&depth, &cycle); err != nil {
			return writeError("check parent of", err)
		}
		if cycle || depth >= thunderdome.ObjectiveMaxDepth {
			return thunderdome.ErrObjectiveInvalid
		}
	}

	return nil
}

// CreateObjective adds an objective to an owner. The input must be normalized.
func (s *Service) CreateObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	input thunderdome.ObjectiveInput,
) (*thunderdome.Objective, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, writeError("create", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := checkOwnerAndParent(ctx, tx, column, ownerID, viewer, "", input); err != nil {
		return nil, err
	}

	var id string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.objective (`+column+`, title, description, owner_user_id, parent_id, period_kind,
			period_start, period_end, created_by)
		VALUES ($1, $2, $3, NULLIF($4, '')::uuid, NULLIF($5, '')::uuid, $6, $7::date, $8::date, NULLIF($9, '')::uuid)
		RETURNING id`,
		ownerID, input.Title, input.Description, input.OwnerID, input.ParentID, input.PeriodKind, input.PeriodStart,
		input.PeriodEnd, viewer.UserID).Scan(&id); err != nil {
		return nil, writeError("create", err)
	}
	created, err := s.getObjective(ctx, tx, scope, viewer, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, writeError("create", err)
	}

	return created, nil
}

// UpdateObjective replaces what an objective says of itself, its owner, parent and period. Its key results and
// check-ins stay. The input must be normalized.
func (s *Service) UpdateObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	objectiveID string, input thunderdome.ObjectiveInput,
) (*thunderdome.Objective, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, writeError("update", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the row is locked so that two objectives moved under each other at the same time can't make a loop
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.objective WHERE `+column+` = $1 AND id = $2 FOR UPDATE`, ownerID, objectiveID,
	).Scan(&locked); errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrObjectiveNotFound
	} else if err != nil {
		return nil, writeError("update", err)
	}
	if _, err := tx.ExecContext(ctx, `LOCK TABLE thunderdome.objective IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return nil, writeError("update", err)
	}
	if err := checkOwnerAndParent(ctx, tx, column, ownerID, viewer, objectiveID, input); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.objective SET title = $3, description = $4, owner_user_id = NULLIF($5, '')::uuid,
			parent_id = NULLIF($6, '')::uuid, period_kind = $7, period_start = $8::date, period_end = $9::date,
			updated_at = NOW()
		WHERE `+column+` = $1 AND id = $2`,
		ownerID, objectiveID, input.Title, input.Description, input.OwnerID, input.ParentID, input.PeriodKind,
		input.PeriodStart, input.PeriodEnd); err != nil {
		return nil, writeError("update", err)
	}
	updated, err := s.getObjective(ctx, tx, scope, viewer, objectiveID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, writeError("update", err)
	}

	return updated, nil
}

// DeleteObjective removes an objective with its key results and check-ins, and not the work they counted. The
// objectives that rolled up to it are left without a parent.
func (s *Service) DeleteObjective(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.objective WHERE `+column+` = $1 AND id = $2`, ownerID, objectiveID)
	if err != nil {
		return writeError("delete", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrObjectiveNotFound, err)
	}

	return nil
}

// ListParentOptions gets the objectives an objective of the owner may roll up to: those of the owner and of the
// scopes above it that the viewer can open
func (s *Service) ListParentOptions(ctx context.Context, scope thunderdome.ObjectiveScope,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.Objective, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	options, err := queryObjectives(ctx, s.DB, "list objective parents", selectObjectives(
		aboveScope("o", column, "$2::uuid")+` AND `+Readable("o", "$1"),
		`ORDER BY o.period_start DESC, LOWER(o.title), o.id`), viewerParam(viewer), ownerID)
	if err != nil {
		return nil, err
	}
	if err := s.fillProgress(ctx, s.DB, options); err != nil {
		return nil, err
	}

	return options, nil
}
