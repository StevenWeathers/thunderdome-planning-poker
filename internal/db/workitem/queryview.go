package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const queryViewScope = `CASE WHEN v.team_id IS NOT NULL THEN 'team' WHEN v.department_id IS NOT NULL THEN 'department'
	WHEN v.organization_id IS NOT NULL THEN 'organization' ELSE 'personal' END`

// queryViewAdmin is the condition for the user $1 being an admin of the team, department or organization a view is
// shared with, who may change it with its author
const queryViewAdmin = `(EXISTS (SELECT 1 FROM thunderdome.active_team_user m WHERE m.team_id = v.team_id AND m.user_id = $1 AND m.role = 'ADMIN')
	OR EXISTS (SELECT 1 FROM thunderdome.active_department_user m WHERE m.department_id = v.department_id AND m.user_id = $1 AND m.role = 'ADMIN')
	OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user m WHERE m.organization_id = v.organization_id AND m.user_id = $1 AND m.role = 'ADMIN'))`

// queryViewVisible is the condition for the user $1 seeing a view: their own, or one shared with a group they are in
const queryViewVisible = `((` + queryViewScope + ` = 'personal' AND v.user_id = $1)
	OR EXISTS (SELECT 1 FROM thunderdome.active_team_user m WHERE m.team_id = v.team_id AND m.user_id = $1)
	OR EXISTS (SELECT 1 FROM thunderdome.active_department_user m WHERE m.department_id = v.department_id AND m.user_id = $1)
	OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user m WHERE m.organization_id = v.organization_id AND m.user_id = $1))`

const queryViewColumns = `v.id, v.name, v.query, v.group_by, v.include_archived_projects, ` + queryViewScope + `,
	COALESCE(v.team_id, v.department_id, v.organization_id)::text, COALESCE(t.name, d.name, o.name, ''),
	(v.user_id = $1 OR ` + queryViewAdmin + `), v.created_at, v.updated_at`

const queryViewTables = `FROM thunderdome.item_query_view v
	LEFT JOIN thunderdome.team t ON t.id = v.team_id
	LEFT JOIN thunderdome.organization_department d ON d.id = v.department_id
	LEFT JOIN thunderdome.organization o ON o.id = v.organization_id`

func scanQueryView(row interface{ Scan(dest ...any) error }) (*thunderdome.QueryView, error) {
	v := &thunderdome.QueryView{}
	var scopeID sql.NullString
	if err := row.Scan(&v.ID, &v.Name, &v.Query, &v.GroupBy, &v.IncludeArchivedProjects, &v.Scope, &scopeID,
		&v.ScopeName, &v.CanEdit, &v.CreatedAt, &v.UpdatedAt); err != nil {
		return nil, err
	}
	v.ScopeID = scopeID.String

	return v, nil
}

func queryViewWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrQueryViewExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// ListQueryViews gets the views everyone has, then the person's own and those shared with a team, department or
// organization they are in
func (s *Service) ListQueryViews(ctx context.Context, userID string) ([]*thunderdome.QueryView, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+queryViewColumns+` `+queryViewTables+` WHERE `+queryViewVisible+`
		ORDER BY array_position(ARRAY['personal', 'team', 'department', 'organization'], `+queryViewScope+`),
			lower(v.name), v.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list query views error: %w", err)
	}
	defer rows.Close()

	views := thunderdome.SystemQueryViews()
	for rows.Next() {
		v, err := scanQueryView(rows)
		if err != nil {
			return nil, fmt.Errorf("scan query view error: %w", err)
		}
		views = append(views, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list query views error: %w", err)
	}

	return views, nil
}

// canShareQueryView says whether the user is an admin of the team, department or organization
func (s *Service) canShareQueryView(ctx context.Context, userID string, scope string, scopeID string) (bool, error) {
	tables := map[string][2]string{
		thunderdome.QueryViewScopeTeam:         {"active_team_user", "team_id"},
		thunderdome.QueryViewScopeDepartment:   {"active_department_user", "department_id"},
		thunderdome.QueryViewScopeOrganization: {"active_organization_user", "organization_id"},
	}
	table, column := tables[scope][0], tables[scope][1]
	if table == "" {
		return false, thunderdome.ErrQueryViewInvalid
	}

	var admin bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.`+table+` WHERE `+column+` = $1 AND user_id = $2 AND role = 'ADMIN')`,
		scopeID, userID).Scan(&admin); err != nil {
		return false, fmt.Errorf("check query view scope error: %w", err)
	}

	return admin, nil
}

func (s *Service) getQueryView(ctx context.Context, userID string, viewID string) (*thunderdome.QueryView, error) {
	v, err := scanQueryView(s.DB.QueryRowContext(ctx,
		`SELECT `+queryViewColumns+` `+queryViewTables+` WHERE v.id = $2 AND `+queryViewVisible, userID, viewID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrQueryViewNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get query view error: %w", err)
	}

	return v, nil
}

// CreateQueryView saves a view for the user, shared with a team, department or organization they are an admin of when
// the input says so. The input must be normalized and its query read.
func (s *Service) CreateQueryView(ctx context.Context, userID string, input thunderdome.QueryViewInput,
) (*thunderdome.QueryView, error) {
	shared := input.Scope != thunderdome.QueryViewScopePersonal
	if shared {
		admin, err := s.canShareQueryView(ctx, userID, input.Scope, input.ScopeID)
		if err != nil {
			return nil, err
		}
		if !admin {
			return nil, thunderdome.ErrQueryViewForbidden
		}
	}

	var team, department, organization any
	switch input.Scope {
	case thunderdome.QueryViewScopeTeam:
		team = input.ScopeID
	case thunderdome.QueryViewScopeDepartment:
		department = input.ScopeID
	case thunderdome.QueryViewScopeOrganization:
		organization = input.ScopeID
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create query view error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// the lock keeps simultaneous saves from passing the limit together
	lockKey := userID
	limit := thunderdome.QueryViewMaxPerUser
	count := `SELECT COUNT(*) FROM thunderdome.item_query_view WHERE user_id = $1 AND num_nonnulls(team_id, department_id, organization_id) = 0`
	if shared {
		lockKey, limit = input.ScopeID, thunderdome.QueryViewMaxPerScope
		count = `SELECT COUNT(*) FROM thunderdome.item_query_view WHERE COALESCE(team_id, department_id, organization_id) = $1`
	}
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "query-view:"+lockKey); err != nil {
		return nil, fmt.Errorf("create query view error: %w", err)
	}
	var existing int
	if err := tx.QueryRowContext(ctx, count, lockKey).Scan(&existing); err != nil {
		return nil, fmt.Errorf("count query views error: %w", err)
	}
	if existing >= limit {
		return nil, thunderdome.ErrQueryViewLimitReached
	}

	var id string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.item_query_view
			(user_id, name, query, group_by, include_archived_projects, team_id, department_id, organization_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		userID, input.Name, input.Query, input.GroupBy, input.IncludeArchivedProjects, team, department, organization,
	).Scan(&id); err != nil {
		return nil, queryViewWriteError("create query view", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create query view error: %w", err)
	}

	return s.getQueryView(ctx, userID, id)
}

// UpdateQueryView changes a view the user can change: their own, or one shared with a group they are an admin of. Who
// it is shared with stays.
func (s *Service) UpdateQueryView(ctx context.Context, userID string, viewID string, input thunderdome.QueryViewInput,
) (*thunderdome.QueryView, error) {
	current, err := s.getQueryView(ctx, userID, viewID)
	if err != nil {
		return nil, err
	}
	if !current.CanEdit {
		return nil, thunderdome.ErrQueryViewForbidden
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.item_query_view SET name = $2, query = $3, group_by = $4, include_archived_projects = $5,
			updated_at = CURRENT_TIMESTAMP WHERE id = $1`,
		viewID, input.Name, input.Query, input.GroupBy, input.IncludeArchivedProjects); err != nil {
		return nil, queryViewWriteError("update query view", err)
	}

	return s.getQueryView(ctx, userID, viewID)
}

// DeleteQueryView removes a view the user can change
func (s *Service) DeleteQueryView(ctx context.Context, userID string, viewID string) error {
	current, err := s.getQueryView(ctx, userID, viewID)
	if err != nil {
		return err
	}
	if !current.CanEdit {
		return thunderdome.ErrQueryViewForbidden
	}
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.item_query_view WHERE id = $1`, viewID); err != nil {
		return fmt.Errorf("delete query view error: %w", err)
	}

	return nil
}
