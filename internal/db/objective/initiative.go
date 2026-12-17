package objective

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// pointsText matches story points that are a number
const pointsText = `^([0-9]+([.][0-9]+)?|[.][0-9]+)$`

// initiativeWork is the SQL over the initiative `o` for how many items its work is, and how many are done: each epic or
// work item grouped counts the items under it, or itself when it has none, once however it is reached
const initiativeWork = `CROSS JOIN LATERAL (
		SELECT COUNT(*) AS total, COUNT(*) FILTER (WHERE s.category = 'done') AS done
		FROM (
			SELECT DISTINCT i.id, i.status_id FROM thunderdome.initiative_item l
			JOIN thunderdome.project_item e ON e.id = l.item_id
			JOIN thunderdome.project_item i ON i.parent_id = e.id
				OR (i.id = e.id AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item c WHERE c.parent_id = e.id))
			WHERE l.initiative_id = o.id AND i.archived_at IS NULL
		) w JOIN thunderdome.item_status s ON s.id = w.status_id AND NOT s.not_delivered
	) work`

// All initiative queries take the viewer as $1, the global admin being an empty one
const initiativeColumns = `o.id, o.title, o.description, COALESCE(o.owner_user_id::text, ''), COALESCE(ow.name, ''),
	to_char(o.start_date, 'YYYY-MM-DD'), to_char(o.end_date, 'YYYY-MM-DD'), o.status,
	COALESCE(o.team_id::text, ''), COALESCE(o.department_id::text, ''),
	COALESCE(o.organization_id::text, (SELECT od.organization_id::text FROM thunderdome.organization_department od
		WHERE od.id = o.department_id), ''),
	COALESCE(t.name, d.name, org.name, ''), work.total, work.done,
	(SELECT COUNT(*) FROM thunderdome.initiative_item l WHERE l.initiative_id = o.id), o.created_at, o.updated_at`

const initiativeFrom = `thunderdome.initiative o
	LEFT JOIN thunderdome.users ow ON ow.id = o.owner_user_id
	LEFT JOIN thunderdome.team t ON t.id = o.team_id
	LEFT JOIN thunderdome.organization_department d ON d.id = o.department_id
	LEFT JOIN thunderdome.organization org ON org.id = o.organization_id
	` + initiativeWork

func selectInitiatives(where string, tail string) string {
	return `SELECT ` + initiativeColumns + ` FROM ` + initiativeFrom + ` WHERE ` + where + ` ` + tail
}

func scanInitiative(row interface{ Scan(dest ...any) error }) (*thunderdome.Initiative, error) {
	i := &thunderdome.Initiative{TeamIDs: make([]string, 0)}
	if err := row.Scan(&i.ID, &i.Title, &i.Description, &i.OwnerID, &i.OwnerName, &i.StartDate, &i.EndDate,
		&i.Status, &i.TeamID, &i.DepartmentID, &i.OrganizationID, &i.ScopeName, &i.WorkTotal, &i.WorkDone,
		&i.ItemCount, &i.CreatedAt, &i.UpdatedAt); err != nil {
		return nil, err
	}
	i.Progress = thunderdome.InitiativeProgress(i.WorkDone, i.WorkTotal)

	return i, nil
}

func queryInitiatives(ctx context.Context, q queryer, action string, query string, args ...any,
) ([]*thunderdome.Initiative, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s error: %w", action, err)
	}
	defer rows.Close()

	initiatives := make([]*thunderdome.Initiative, 0)
	for rows.Next() {
		i, err := scanInitiative(rows)
		if err != nil {
			return nil, fmt.Errorf("%s error: %w", action, err)
		}
		initiatives = append(initiatives, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s error: %w", action, err)
	}

	return initiatives, nil
}

// fillTeams sets the teams the initiatives are placed in on the planning board: those they are placed in, and those
// their work is
func fillTeams(ctx context.Context, q queryer, initiatives []*thunderdome.Initiative) error {
	if len(initiatives) == 0 {
		return nil
	}
	ids := make([]string, 0, len(initiatives))
	byID := make(map[string]*thunderdome.Initiative, len(initiatives))
	for _, i := range initiatives {
		ids = append(ids, i.ID)
		byID[i.ID] = i
	}

	rows, err := q.QueryContext(ctx,
		`SELECT initiative_id, team_id FROM (
			SELECT initiative_id, team_id FROM thunderdome.initiative_team
			UNION SELECT initiative_id, team_id FROM thunderdome.initiative_item WHERE team_id IS NOT NULL
		) p WHERE initiative_id = ANY($1::uuid[]) ORDER BY team_id`, ids)
	if err != nil {
		return fmt.Errorf("list initiative teams error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var initiativeID, teamID string
		if err := rows.Scan(&initiativeID, &teamID); err != nil {
			return fmt.Errorf("scan initiative team error: %w", err)
		}
		byID[initiativeID].TeamIDs = append(byID[initiativeID].TeamIDs, teamID)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list initiative teams error: %w", err)
	}

	return nil
}

// teamInScope is the condition over the team `t` that it is the owner's team, or in the owner, the owner's ID being the
// SQL expression
func teamInScope(column string, owner string) string {
	switch column {
	case "team_id":
		return `t.id = ` + owner
	case "department_id":
		return `t.department_id = ` + owner
	default:
		return `(t.organization_id = ` + owner + ` OR t.department_id IN (
			SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `))`
	}
}

// ListInitiatives gets the initiatives of an owner, and of the teams and departments in it, that the viewer can open
func (s *Service) ListInitiatives(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, filter thunderdome.InitiativeFilter,
) ([]*thunderdome.Initiative, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if err := filter.Normalize(); err != nil {
		return nil, err
	}

	args := []any{viewerParam(viewer), ownerID}
	where := inScope(column, "$2::uuid") + ` AND ` + readable("o", "$1")
	add := func(condition string, value any) {
		args = append(args, value)
		where += ` AND ` + fmt.Sprintf(condition, len(args))
	}
	if filter.PeriodFrom != "" {
		add(`o.end_date >= $%d::date`, filter.PeriodFrom)
	}
	if filter.PeriodTo != "" {
		add(`o.start_date <= $%d::date`, filter.PeriodTo)
	}
	if filter.OwnerID != "" {
		add(`o.owner_user_id::text = $%d`, filter.OwnerID)
	}
	if filter.Status != "" {
		add(`o.status = $%d`, filter.Status)
	}

	initiatives, err := queryInitiatives(ctx, s.DB, "list initiatives",
		selectInitiatives(where, `ORDER BY o.start_date, LOWER(o.title), o.id`), args...)
	if err != nil {
		return nil, err
	}
	if err := fillTeams(ctx, s.DB, initiatives); err != nil {
		return nil, err
	}

	return initiatives, nil
}

// ListItemInitiatives gets the initiatives the viewer can open that group a work item of a project: itself or the epic
// it is under
func (s *Service) ListItemInitiatives(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.Initiative, error) {
	initiatives, err := queryInitiatives(ctx, s.DB, "list item initiatives", selectInitiatives(
		readable("o", "$1")+` AND EXISTS (SELECT 1 FROM thunderdome.project_item it
				WHERE it.id = $2 AND it.project_id = $3)
			AND EXISTS (SELECT 1 FROM thunderdome.initiative_item l WHERE l.initiative_id = o.id
				AND l.item_id IN (SELECT id FROM thunderdome.project_item WHERE id = $2
					UNION SELECT parent_id FROM thunderdome.project_item WHERE id = $2 AND parent_id IS NOT NULL))`,
		`ORDER BY o.start_date, LOWER(o.title), o.id`), viewerParam(viewer), itemID, projectID)
	if err != nil {
		return nil, err
	}
	if err := fillTeams(ctx, s.DB, initiatives); err != nil {
		return nil, err
	}

	return initiatives, nil
}

// getInitiative gets one of an owner's initiatives without its items
func getInitiative(ctx context.Context, q queryer, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer,
	initiativeID string,
) (*thunderdome.Initiative, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	i, err := scanInitiative(q.QueryRowContext(ctx,
		selectInitiatives(`o.`+column+` = $2 AND o.id = $3 AND `+readable("o", "$1"), ``),
		viewerParam(viewer), ownerID, initiativeID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrInitiativeNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get initiative error: %w", err)
	}
	if err := fillTeams(ctx, q, []*thunderdome.Initiative{i}); err != nil {
		return nil, err
	}

	return i, nil
}

// GetInitiative gets an initiative with the work it groups that the viewer can open, and how many it groups that they
// can't
func (s *Service) GetInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer,
	initiativeID string,
) (*thunderdome.InitiativeDetail, error) {
	i, err := getInitiative(ctx, s.DB, scope, viewer, initiativeID)
	if err != nil {
		return nil, err
	}
	detail := &thunderdome.InitiativeDetail{Initiative: *i, Items: make([]thunderdome.InitiativeItem, 0)}

	objectives, err := queryObjectives(ctx, s.DB, "list initiative objectives", selectObjectives(
		readable("o", "$1")+` AND EXISTS (SELECT 1 FROM thunderdome.objective_key_result k
			JOIN thunderdome.objective_key_result_initiative l ON l.key_result_id = k.id
			WHERE k.objective_id = o.id AND l.initiative_id = $2)`,
		`ORDER BY o.period_start DESC, LOWER(o.title), o.id`), viewerParam(viewer), initiativeID)
	if err != nil {
		return nil, err
	}
	if err := s.fillProgress(ctx, s.DB, objectives); err != nil {
		return nil, err
	}
	detail.Objectives = objectives

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, i.title, COALESCE(i.item_key, ''), project.id::text, project.name,
			(SELECT COUNT(*) FROM thunderdome.project_item c JOIN thunderdome.item_status cs ON cs.id = c.status_id
				AND NOT cs.not_delivered AND cs.category = 'done' WHERE c.archived_at IS NULL
				AND (c.parent_id = i.id OR (c.id = i.id AND NOT EXISTS (
					SELECT 1 FROM thunderdome.project_item x WHERE x.parent_id = i.id)))),
			(SELECT COUNT(*) FROM thunderdome.project_item c JOIN thunderdome.item_status cs ON cs.id = c.status_id
				AND NOT cs.not_delivered WHERE c.archived_at IS NULL
				AND (c.parent_id = i.id OR (c.id = i.id AND NOT EXISTS (
					SELECT 1 FROM thunderdome.project_item x WHERE x.parent_id = i.id)))),
			CASE WHEN i.story_points ~ '`+pointsText+`' THEN i.story_points::numeric::float8 ELSE 0 END,
			COALESCE(l.team_id::text, '')
		FROM thunderdome.initiative_item l JOIN thunderdome.project_item i ON i.id = l.item_id
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE l.initiative_id = $2 AND `+project.VisibleTo("$1")+` AND `+project.Active+`
		ORDER BY i.item_key, i.id`, viewerParam(viewer), initiativeID)
	if err != nil {
		return nil, fmt.Errorf("list initiative items error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item thunderdome.InitiativeItem
		if err := rows.Scan(&item.ID, &item.Title, &item.Key, &item.ProjectID, &item.Project, &item.Done,
			&item.Total, &item.Points, &item.TeamID); err != nil {
			return nil, fmt.Errorf("scan initiative item error: %w", err)
		}
		detail.Items = append(detail.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list initiative items error: %w", err)
	}
	detail.HiddenCount = max(detail.ItemCount-len(detail.Items), 0)

	return detail, nil
}

func initiativeWriteError(action string, err error) error {
	return fmt.Errorf("%s initiative error: %w", action, err)
}

// checkInitiativeOwner makes sure the person accountable is someone in the scope
func checkInitiativeOwner(ctx context.Context, q queryer, column string, ownerID string,
	input thunderdome.InitiativeInput,
) error {
	if input.OwnerID == "" {
		return nil
	}
	team, department, organization := scopeExpressions(column, "$2")
	var found bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users u WHERE u.id = $1::uuid AND `+
			access(team, department, organization, "u.id::text", false, false)+`)`,
		input.OwnerID, ownerID).Scan(&found); err != nil {
		return initiativeWriteError("check owner of", err)
	}
	if !found {
		return thunderdome.ErrInitiativeInvalid
	}

	return nil
}

// CreateInitiative adds an initiative to an owner. The input must be normalized.
func (s *Service) CreateInitiative(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, input thunderdome.InitiativeInput,
) (*thunderdome.Initiative, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if err := checkInitiativeOwner(ctx, s.DB, column, ownerID, input); err != nil {
		return nil, err
	}

	var id string
	if err := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.initiative (`+column+`, title, description, owner_user_id, start_date, end_date,
			status, created_by)
		VALUES ($1, $2, $3, NULLIF($4, '')::uuid, $5::date, $6::date, $7, NULLIF($8, '')::uuid)
		RETURNING id`,
		ownerID, input.Title, input.Description, input.OwnerID, input.StartDate, input.EndDate, input.Status,
		viewer.UserID).Scan(&id); err != nil {
		return nil, initiativeWriteError("create", err)
	}

	return getInitiative(ctx, s.DB, scope, viewer, id)
}

// UpdateInitiative replaces what an initiative says of itself. Its work and placement stay. The input must be
// normalized.
func (s *Service) UpdateInitiative(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string, input thunderdome.InitiativeInput,
) (*thunderdome.Initiative, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if err := checkInitiativeOwner(ctx, s.DB, column, ownerID, input); err != nil {
		return nil, err
	}

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.initiative SET title = $3, description = $4, owner_user_id = NULLIF($5, '')::uuid,
			start_date = $6::date, end_date = $7::date, status = $8, updated_at = NOW()
		WHERE `+column+` = $1 AND id = $2`,
		ownerID, initiativeID, input.Title, input.Description, input.OwnerID, input.StartDate, input.EndDate,
		input.Status)
	if err != nil {
		return nil, initiativeWriteError("update", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return nil, errors.Join(thunderdome.ErrInitiativeNotFound, err)
	}

	return getInitiative(ctx, s.DB, scope, viewer, initiativeID)
}

// DeleteInitiative removes an initiative, and not the work it grouped
func (s *Service) DeleteInitiative(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.initiative WHERE `+column+` = $1 AND id = $2`, ownerID, initiativeID)
	if err != nil {
		return initiativeWriteError("delete", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrInitiativeNotFound, err)
	}

	return nil
}

// initiativeCandidates is the SQL over the epics and work items of the projects an owner has, where $1 is the owner's
// ID, $2 the viewer's, empty for a global admin, and $3 the text to find them by. The columns are the ID, title, key,
// project's name and project's ID.
func initiativeCandidates(column string) string {
	return `SELECT i.id, i.title, COALESCE(i.item_key, ''), project.name, project.id::text
		FROM thunderdome.project_item i JOIN thunderdome.project ON project.id = i.project_id
		WHERE ` + project.OwnerProjects(column, "$1::uuid") + ` AND ` + project.OpenTo("$2") + ` AND ` +
		project.Active + ` AND i.archived_at IS NULL
			AND ($3::text = '' OR strpos(lower(i.item_key), $3::text) > 0 OR strpos(lower(i.title), $3::text) > 0)`
}

// lockInitiative locks an owner's initiative, so that the limits hold for requests at the same time
func lockInitiative(ctx context.Context, tx *sql.Tx, column string, ownerID string, initiativeID string) error {
	var locked string
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.initiative WHERE `+column+` = $1 AND id = $2 FOR UPDATE`, ownerID, initiativeID,
	).Scan(&locked)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrInitiativeNotFound
	}
	if err != nil {
		return initiativeWriteError("lock", err)
	}

	return nil
}

// ListInitiativeCandidates finds the epics and work items an initiative may group that it doesn't yet, in what the
// owner has and that the viewer can open
func (s *Service) ListInitiativeCandidates(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string, text string,
) ([]thunderdome.InitiativeItem, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	var exists bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.initiative WHERE `+column+` = $1 AND id = $2)`,
		ownerID, initiativeID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("get initiative error: %w", err)
	}
	if !exists {
		return nil, thunderdome.ErrInitiativeNotFound
	}
	text = strings.ToLower(strings.TrimSpace(strings.ToValidUTF8(text, "")))
	if len([]rune(text)) > thunderdome.InitiativeSearchMaxLength {
		return nil, thunderdome.ErrInitiativeItemInvalid
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.id, c.title, c.key, c.project, c.project_id
		FROM (`+initiativeCandidates(column)+`) AS c(id, title, key, project, project_id)
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.initiative_item l WHERE l.initiative_id = $4 AND l.item_id = c.id)
		ORDER BY LOWER(c.title), c.id LIMIT `+fmt.Sprint(thunderdome.InitiativeCandidatesLimit),
		ownerID, viewerParam(viewer), text, initiativeID)
	if err != nil {
		return nil, fmt.Errorf("list initiative candidates error: %w", err)
	}
	defer rows.Close()

	found := make([]thunderdome.InitiativeItem, 0)
	for rows.Next() {
		var item thunderdome.InitiativeItem
		if err := rows.Scan(&item.ID, &item.Title, &item.Key, &item.Project, &item.ProjectID); err != nil {
			return nil, fmt.Errorf("scan initiative candidate error: %w", err)
		}
		found = append(found, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list initiative candidates error: %w", err)
	}

	return found, nil
}

// checkPlacementTeam makes sure a team is one of the owner's that the viewer can open
func checkPlacementTeam(ctx context.Context, q queryer, column string, ownerID string, viewer thunderdome.ItemViewer,
	teamID string,
) error {
	var found bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.team t WHERE t.id = $3::uuid AND `+teamInScope(column, "$2::uuid")+
			` AND `+access("t.id", "NULL::uuid", "NULL::uuid", "$1", false, true)+`)`,
		viewerParam(viewer), ownerID, teamID).Scan(&found); err != nil {
		return initiativeWriteError("check team of", err)
	}
	if !found {
		return thunderdome.ErrInitiativeTeamInvalid
	}

	return nil
}

// AddInitiativeItem makes an initiative group an epic or work item that the viewer can open and the owner has, placing
// it in a team's column when a team is given
func (s *Service) AddInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string, itemID string, teamID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return initiativeWriteError("add item to", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockInitiative(ctx, tx, column, ownerID, initiativeID); err != nil {
		return err
	}
	var allowed bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM (`+initiativeCandidates(column)+`) AS c(id, title, key, project, project_id)
		WHERE c.id = $4::uuid)`, ownerID, viewerParam(viewer), "", itemID).Scan(&allowed); err != nil {
		return initiativeWriteError("check item of", err)
	}
	if !allowed {
		return thunderdome.ErrInitiativeItemInvalid
	}
	if teamID != "" {
		if err := checkPlacementTeam(ctx, tx, column, ownerID, viewer, teamID); err != nil {
			return err
		}
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.initiative_item WHERE initiative_id = $1`, initiativeID).Scan(&count); err != nil {
		return initiativeWriteError("count items of", err)
	}
	if count >= thunderdome.InitiativeMaxItems {
		return thunderdome.ErrInitiativeItemsFull
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.initiative_item (initiative_id, item_id, team_id, created_by)
		VALUES ($1, $2, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid) ON CONFLICT DO NOTHING`,
		initiativeID, itemID, teamID, viewer.UserID); err != nil {
		return initiativeWriteError("add item to", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.initiative SET updated_at = NOW() WHERE id = $1`, initiativeID); err != nil {
		return initiativeWriteError("add item to", err)
	}

	return tx.Commit()
}

// PlaceInitiativeItem moves an item of an initiative to a team's column of the planning board, or out of the columns
// when no team is given
func (s *Service) PlaceInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string, itemID string, teamID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	if teamID != "" {
		if err := checkPlacementTeam(ctx, s.DB, column, ownerID, viewer, teamID); err != nil {
			return err
		}
	}

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.initiative_item l SET team_id = NULLIF($4, '')::uuid
		FROM thunderdome.initiative o WHERE o.id = l.initiative_id AND o.`+column+` = $1 AND o.id = $2
			AND l.item_id = $3`, ownerID, initiativeID, itemID, teamID)
	if err != nil {
		return initiativeWriteError("place item of", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrInitiativeNotFound, err)
	}

	return nil
}

// RemoveInitiativeItem stops an initiative grouping an item
func (s *Service) RemoveInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string,
	itemID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.initiative_item l USING thunderdome.initiative o
		WHERE o.id = l.initiative_id AND o.`+column+` = $1 AND o.id = $2 AND l.item_id = $3`,
		ownerID, initiativeID, itemID)
	if err != nil {
		return initiativeWriteError("remove item of", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrInitiativeNotFound, err)
	}

	return nil
}

// PlaceInitiativeTeam places an initiative in a team's column of the planning board
func (s *Service) PlaceInitiativeTeam(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string, teamID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	if err := checkPlacementTeam(ctx, s.DB, column, ownerID, viewer, teamID); err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.initiative_team (initiative_id, team_id)
		SELECT o.id, $3::uuid FROM thunderdome.initiative o WHERE o.`+column+` = $1 AND o.id = $2
		ON CONFLICT DO NOTHING`, ownerID, initiativeID, teamID)
	if err != nil {
		return initiativeWriteError("place", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return initiativeWriteError("place", err)
	} else if count == 0 {
		// placed already, or not the owner's
		var exists bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.initiative WHERE `+column+` = $1 AND id = $2)`,
			ownerID, initiativeID).Scan(&exists); err != nil {
			return initiativeWriteError("place", err)
		}
		if !exists {
			return thunderdome.ErrInitiativeNotFound
		}
	}

	return nil
}

// RemoveInitiativeTeam takes an initiative out of a team's column, and its work placed there out of the column too
func (s *Service) RemoveInitiativeTeam(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string,
	teamID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return initiativeWriteError("remove placement of", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockInitiative(ctx, tx, column, ownerID, initiativeID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.initiative_team WHERE initiative_id = $1 AND team_id = $2`,
		initiativeID, teamID); err != nil {
		return initiativeWriteError("remove placement of", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.initiative_item SET team_id = NULL WHERE initiative_id = $1 AND team_id = $2`,
		initiativeID, teamID); err != nil {
		return initiativeWriteError("remove placement of", err)
	}

	return tx.Commit()
}

// teamCapacities is the points each team can give in a period: for every sprint of the team that overlaps it, what each
// member entered, scaled to the working days of the sprint that fall in the period, then taken down by their
// allocation, focus factor, working days, time off and holidays in those days, as the sprint's own capacity is
func teamCapacities(ctx context.Context, q queryer, teamIDs []string, from string, to string,
) (map[string]float64, error) {
	capacities := make(map[string]float64)
	if len(teamIDs) == 0 {
		return capacities, nil
	}

	rows, err := q.QueryContext(ctx,
		`SELECT sp.id, sp.team_id, to_char(sp.start_date, 'YYYY-MM-DD'), to_char(sp.end_date, 'YYYY-MM-DD'),
			c.user_id, c.points::float8, c.days_off::float8, c.allocation_percent
		FROM thunderdome.project_sprint sp
		JOIN thunderdome.project ON project.id = sp.project_id AND `+project.Active+`
		JOIN thunderdome.project_sprint_capacity c ON c.sprint_id = sp.id
		WHERE sp.team_id = ANY($1::uuid[]) AND sp.start_date <= $3::date AND sp.end_date >= $2::date
			AND c.points > 0`, teamIDs, from, to)
	if err != nil {
		return nil, fmt.Errorf("list initiative plan capacity error: %w", err)
	}
	defer rows.Close()

	type entry struct {
		sprintID, teamID, userID string
		points, daysOff          float64
		allocation               int
		sprintDays, days         int
	}
	entries := make([]entry, 0)
	windows := make(map[string]availability.SprintWindow)
	userSeen := make(map[string]bool)
	userIDs := make([]string, 0)
	for rows.Next() {
		var e entry
		var start, end string
		if err := rows.Scan(&e.sprintID, &e.teamID, &start, &end, &e.userID, &e.points, &e.daysOff,
			&e.allocation); err != nil {
			return nil, fmt.Errorf("scan initiative plan capacity error: %w", err)
		}
		// the part of the sprint inside the period
		overlapStart, overlapEnd := max(start, from), min(end, to)
		e.sprintDays = thunderdome.WorkingDays(start, end)
		e.days = thunderdome.WorkingDays(overlapStart, overlapEnd)
		if e.sprintDays == 0 || e.days == 0 {
			continue
		}
		windows[e.sprintID] = availability.SprintWindow{ID: e.sprintID, Start: overlapStart, End: overlapEnd}
		if !userSeen[e.userID] {
			userSeen[e.userID] = true
			userIDs = append(userIDs, e.userID)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list initiative plan capacity error: %w", err)
	}
	_ = rows.Close()
	if len(entries) == 0 {
		return capacities, nil
	}

	list := make([]availability.SprintWindow, 0, len(windows))
	for _, w := range windows {
		list = append(list, w)
	}
	avail, err := availability.LoadSprintAvailability(ctx, q, list, userIDs)
	if err != nil {
		return nil, fmt.Errorf("list initiative plan availability error: %w", err)
	}
	for _, e := range entries {
		share := float64(e.days) / float64(e.sprintDays)
		capacities[e.teamID] += thunderdome.EffectiveWith(e.points*share, e.allocation,
			avail.Profile(e.userID).FocusPercent, avail.Days(e.sprintID, e.userID), e.daysOff*share, e.days)
	}
	for teamID, capacity := range capacities {
		capacities[teamID] = math.Round(capacity*100) / 100
	}

	return capacities, nil
}

// GetInitiativePlan builds the planning board of a period for an owner: a column for each of its teams that the viewer
// can open, with the initiatives placed there, the points of the work placed there, and the capacity the team's
// sprints of the period give. Initiatives placed in no column are listed apart.
func (s *Service) GetInitiativePlan(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, periodFrom string, periodTo string,
) (*thunderdome.InitiativePlan, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	filter := thunderdome.InitiativeFilter{PeriodFrom: periodFrom, PeriodTo: periodTo}
	if periodFrom == "" || periodTo == "" || filter.Normalize() != nil {
		return nil, thunderdome.ErrInitiativeInvalid
	}

	plan := &thunderdome.InitiativePlan{
		PeriodFrom: periodFrom, PeriodTo: periodTo,
		Columns: make([]*thunderdome.InitiativePlanColumn, 0), Unplaced: make([]*thunderdome.Initiative, 0),
	}
	columns := make(map[string]*thunderdome.InitiativePlanColumn)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT t.id, t.name FROM thunderdome.team t
		WHERE `+teamInScope(column, "$2::uuid")+` AND `+access("t.id", "NULL::uuid", "NULL::uuid", "$1", false, true)+`
		ORDER BY LOWER(t.name), t.id`, viewerParam(viewer), ownerID)
	if err != nil {
		return nil, fmt.Errorf("list initiative plan teams error: %w", err)
	}
	defer rows.Close()
	teamIDs := make([]string, 0)
	for rows.Next() {
		c := &thunderdome.InitiativePlanColumn{Initiatives: make([]thunderdome.InitiativePlanCard, 0)}
		if err := rows.Scan(&c.TeamID, &c.Team); err != nil {
			return nil, fmt.Errorf("scan initiative plan team error: %w", err)
		}
		plan.Columns = append(plan.Columns, c)
		columns[c.TeamID] = c
		teamIDs = append(teamIDs, c.TeamID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list initiative plan teams error: %w", err)
	}
	_ = rows.Close()

	capacities, err := teamCapacities(ctx, s.DB, teamIDs, periodFrom, periodTo)
	if err != nil {
		return nil, err
	}
	for teamID, capacity := range capacities {
		columns[teamID].Capacity = capacity
	}

	initiatives, err := s.ListInitiatives(ctx, scope, viewer, filter)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(initiatives))
	for _, i := range initiatives {
		ids = append(ids, i.ID)
	}

	// the points and number of items of each initiative's work placed in each column, all of it whether or not the
	// viewer can open it
	type placed struct {
		points float64
		count  int
	}
	work := make(map[string]placed)
	workRows, err := s.DB.QueryContext(ctx,
		`SELECT l.initiative_id, l.team_id, COUNT(*),
			COALESCE(SUM(CASE WHEN i.story_points ~ '`+pointsText+`' THEN i.story_points::numeric END), 0)::float8
		FROM thunderdome.initiative_item l JOIN thunderdome.project_item i ON i.id = l.item_id
		WHERE l.initiative_id = ANY($1::uuid[]) AND l.team_id IS NOT NULL AND i.archived_at IS NULL
		GROUP BY l.initiative_id, l.team_id`, ids)
	if err != nil {
		return nil, fmt.Errorf("list initiative plan work error: %w", err)
	}
	defer workRows.Close()
	for workRows.Next() {
		var initiativeID, teamID string
		var p placed
		if err := workRows.Scan(&initiativeID, &teamID, &p.count, &p.points); err != nil {
			return nil, fmt.Errorf("scan initiative plan work error: %w", err)
		}
		work[initiativeID+"|"+teamID] = p
	}
	if err := workRows.Err(); err != nil {
		return nil, fmt.Errorf("list initiative plan work error: %w", err)
	}
	_ = workRows.Close()

	for _, i := range initiatives {
		if len(i.TeamIDs) == 0 {
			plan.Unplaced = append(plan.Unplaced, i)
			continue
		}
		for _, teamID := range i.TeamIDs {
			c, ok := columns[teamID]
			if !ok {
				continue
			}
			p := work[i.ID+"|"+teamID]
			c.Initiatives = append(c.Initiatives, thunderdome.InitiativePlanCard{
				ID: i.ID, Title: i.Title, Status: i.Status, Points: p.points, ItemCount: p.count, Progress: i.Progress,
				TeamID: i.TeamID, DepartmentID: i.DepartmentID, OrganizationID: i.OrganizationID,
			})
			c.Planned += p.points
		}
	}
	for _, c := range plan.Columns {
		c.Over = c.Capacity > 0 && c.Planned > c.Capacity
	}

	return plan, nil
}
