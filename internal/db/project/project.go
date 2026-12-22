package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// Service represents a PostgreSQL implementation of thunderdome.ProjectDataSvc.
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

const projectColumns = `id, project_key, name, color, logo_version, COALESCE(description, ''), organization_id, department_id, team_id,
	created_at, updated_at, is_public, archived_at, archived_by,
	COALESCE((SELECT u.name FROM thunderdome.users u WHERE u.id = project.archived_by), ''),
	COALESCE((SELECT pu.health FROM thunderdome.project_update pu WHERE pu.project_id = project.id
		ORDER BY pu.created_at DESC, pu.id LIMIT 1), '')`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProject(row rowScanner, p *thunderdome.Project, extra ...any) error {
	return row.Scan(append([]any{
		&p.ID, &p.ProjectKey, &p.Name, &p.Color, &p.LogoVersion, &p.Description, &p.OrganizationID, &p.DepartmentID, &p.TeamID,
		&p.CreatedAt, &p.UpdatedAt, &p.IsPublic, &p.ArchivedAt, &p.ArchivedBy, &p.ArchivedByName, &p.Health,
	}, extra...)...)
}

// writeError maps the errors of a statement returning the written project to domain errors
func writeError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrProjectNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrProjectKeyExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// isFavorite is the condition that a project, queried as `project`, is a favorite of the user the parameter names,
// where an empty one has none
func isFavorite(param string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.project_favorite pf WHERE pf.project_id = project.id
		AND pf.user_id = NULLIF(` + param + `::text, '')::uuid)`
}

// listProjects returns a page of the projects matching the condition, along with the total count. The favorites of
// the user in the options are put first, and are all that is listed when they are asked for.
func (s *Service) listProjects(ctx context.Context, where string, limit int, offset int,
	opts thunderdome.ProjectListOptions, args ...any,
) ([]*thunderdome.Project, int, error) {
	projects := make([]*thunderdome.Project, 0)
	var count int

	favoriteParam := fmt.Sprintf("$%d", len(args)+1)
	// the count only takes the favorites' owner when it counts them
	countArgs := args
	args = append(slices.Clone(args), opts.FavoriteOf)
	if opts.FavoritesOnly {
		if where == "" {
			where = "WHERE " + isFavorite(favoriteParam)
		} else {
			where += " AND " + isFavorite(favoriteParam)
		}
		countArgs = args
	}

	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project `+where, countArgs...,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count projects error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		fmt.Sprintf(`SELECT %s, %s AS is_favorite FROM thunderdome.project %s
			ORDER BY is_favorite DESC, created_at DESC, id LIMIT $%d OFFSET $%d`,
			projectColumns, isFavorite(favoriteParam), where, len(args)+1, len(args)+2),
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list projects error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		p := &thunderdome.Project{}
		if err := scanProject(rows, p, &p.IsFavorite); err != nil {
			return nil, 0, fmt.Errorf("scan project error: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list projects error: %w", err)
	}

	return projects, count, nil
}

// ListProjects retrieves a paginated list of all projects along with who owns them
func (s *Service) ListProjects(ctx context.Context, limit int, offset int) ([]*thunderdome.Project, int, error) {
	projects, count, err := s.listProjects(ctx, "", limit, offset, thunderdome.ProjectListOptions{})
	if err != nil {
		return nil, 0, err
	}

	for _, p := range projects {
		if err := s.DB.QueryRowContext(ctx,
			`SELECT COALESCE(t.name, od.name, o.name, ''), o.id, COALESCE(o.name, '')
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			LEFT JOIN thunderdome.organization o
				ON o.id = COALESCE(p.organization_id, t.organization_id, od.organization_id)
			WHERE p.id = $1`,
			p.ID,
		).Scan(&p.OwnerName, &p.OwnerOrganizationID, &p.OwnerOrganizationName); err != nil {
			return nil, 0, fmt.Errorf("get project owner error: %w", err)
		}
	}

	return projects, count, nil
}

// Active is the condition that a project, queried as `project`, isn't archived. Everything that looks across
// projects, or offers one to work in, leaves out the archived ones.
const Active = `project.archived_at IS NULL`

// archivedFilter is the addition to a listing's conditions that leaves out archived projects, unless they are asked for
func archivedFilter(includeArchived bool) string {
	if includeArchived {
		return ""
	}

	return " AND " + Active
}

// visibleTo is the condition limiting a project listing to those the user in the second parameter can open, matching
// IsUserProjectMember. The parameter names the user ID, an empty one lists every project.
func visibleTo(param string) string {
	viewer := "NULLIF(" + param + "::text, '')::uuid"

	return `(` + param + `::text = ''
		OR EXISTS (SELECT 1 FROM thunderdome.active_project_user pu WHERE pu.project_id = project.id AND pu.user_id = ` + viewer + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = project.team_id AND tu.user_id = ` + viewer + `)
		OR EXISTS (SELECT 1 FROM thunderdome.project_team pt
			JOIN thunderdome.team at ON at.id = pt.team_id
			JOIN thunderdome.active_team_user atu ON atu.team_id = pt.team_id AND atu.user_id = ` + viewer + `
			WHERE pt.project_id = project.id AND ` + teamEligible("project", "at") + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_department_user du
			WHERE du.user_id = ` + viewer + `
			AND du.department_id = COALESCE(project.department_id,
				(SELECT department_id FROM thunderdome.team WHERE id = project.team_id))
			AND (du.role = 'ADMIN' OR (project.is_public AND project.team_id IS NULL)))
		OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
			WHERE ou.user_id = ` + viewer + `
			AND ou.organization_id = COALESCE(project.organization_id,
				(SELECT COALESCE(t.organization_id, od.organization_id) FROM thunderdome.team t
					LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
					WHERE t.id = project.team_id),
				(SELECT organization_id FROM thunderdome.organization_department WHERE id = project.department_id))
			AND (ou.role = 'ADMIN'
				OR (project.is_public AND project.team_id IS NULL AND project.department_id IS NULL))))`
}

// VisibleTo is the access condition over thunderdome.project for the user named by an SQL expression, for queries
// outside this package that list who can open a project
func VisibleTo(user string) string {
	return visibleTo(user)
}

// Subscribed is the condition that a project, queried as `project`, is covered by an active subscription: its team's,
// or its organization's, matching subscription.ProjectIsSubscribed
func Subscribed() string {
	return `EXISTS (
		SELECT 1 FROM thunderdome.project p
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
		JOIN thunderdome.subscription sub ON sub.team_id = p.team_id
			OR sub.organization_id = COALESCE(p.organization_id, t.organization_id, od.organization_id)
		WHERE p.id = project.id AND sub.active = TRUE AND sub.expires > CURRENT_TIMESTAMP
	)`
}

// OpenTo is VisibleTo for searching across all projects: it narrows to those near the user before applying the access
// rules to each. An empty user is a global admin, who can open them all.
func OpenTo(user string) string {
	return "(" + user + "::text = '' OR " + nearUser("NULLIF("+user+"::text, '')::uuid") + ") AND " + visibleTo(user)
}

// GetProjectsByOrganization retrieves a paginated list of an organization's projects the viewer can open
func (s *Service) GetProjectsByOrganization(ctx context.Context, organizationID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error) {
	return s.listProjects(ctx, "WHERE project.organization_id = $1 AND "+visibleTo("$2")+archivedFilter(opts.IncludeArchived), limit, offset,
		opts, organizationID, viewerID)
}

// GetProjectsByDepartment retrieves a paginated list of a department's projects the viewer can open
func (s *Service) GetProjectsByDepartment(ctx context.Context, departmentID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error) {
	return s.listProjects(ctx, "WHERE project.department_id = $1 AND "+visibleTo("$2")+archivedFilter(opts.IncludeArchived), limit, offset,
		opts, departmentID, viewerID)
}

// GetProjectsByTeam retrieves a paginated list of the projects a team owns or takes part in that the viewer can open
func (s *Service) GetProjectsByTeam(ctx context.Context, teamID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error) {
	return s.listProjects(ctx, `WHERE `+TeamProjects("$1")+` AND `+visibleTo("$2")+archivedFilter(opts.IncludeArchived), limit, offset,
		opts, teamID, viewerID)
}

// TeamProjects is the condition over thunderdome.project that the team named by an SQL expression owns the project or
// takes part in it
func TeamProjects(team string) string {
	return `(project.team_id = ` + team + ` OR EXISTS (
		SELECT 1 FROM thunderdome.project_team pt
		JOIN thunderdome.team t ON t.id = pt.team_id
		WHERE pt.project_id = project.id AND pt.team_id = ` + team + ` AND ` + teamEligible("project", "t") + `))`
}

// GetProjectByID retrieves a project by its ID, returning nil when there is none
func (s *Service) GetProjectByID(ctx context.Context, projectID string) (*thunderdome.Project, error) {
	p := &thunderdome.Project{}

	err := scanProject(s.DB.QueryRowContext(ctx,
		`SELECT `+projectColumns+` FROM thunderdome.project WHERE id = $1`, projectID), p)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get project error: %w", err)
	}

	return p, nil
}

// GetProjectScope gets the project's team, department and organization, following the owner's parents
func (s *Service) GetProjectScope(ctx context.Context, projectID string) (*thunderdome.ProjectScope, error) {
	scope := &thunderdome.ProjectScope{}

	err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(p.team_id::text, ''),
			COALESCE(COALESCE(p.department_id, t.department_id)::text, ''),
			COALESCE(COALESCE(p.organization_id, t.organization_id, od.organization_id)::text, '')
		FROM thunderdome.project p
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
		WHERE p.id = $1`,
		projectID,
	).Scan(&scope.TeamID, &scope.DepartmentID, &scope.OrganizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get project scope error: %w", err)
	}

	return scope, nil
}

// CreateProject creates a new project and fills it with the stored values
func (s *Service) CreateProject(ctx context.Context, project *thunderdome.Project) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("create project begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := InsertProject(ctx, tx, project); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("create project commit error: %w", err)
	}

	return nil
}

// InsertProject adds a new project, and the features it starts with turned off, in the transaction. It fills the
// project with the stored values. The opt in features are turned off unless the project names them.
func InsertProject(ctx context.Context, tx *sql.Tx, project *thunderdome.Project) error {
	err := scanProject(tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.project (
			project_key, name, description, organization_id, department_id, team_id, is_public, color)
		VALUES ($1, $2, $3, NULLIF($4, '')::uuid, NULLIF($5, '')::uuid, NULLIF($6, '')::uuid, $7, $8)
		RETURNING `+projectColumns,
		project.ProjectKey,
		project.Name,
		project.Description,
		project.OrganizationID,
		project.DepartmentID,
		project.TeamID,
		project.IsPublic,
		thunderdome.EntityColorOrDefault(project.Color),
	), project)
	if err != nil {
		return writeError("create project", err)
	}
	for _, feature := range thunderdome.NewProjectDisabledFeatures(project.DisabledFeatures, project.EnabledFeatures) {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, $2)`,
			project.ID, feature); err != nil {
			return fmt.Errorf("create project features error: %w", err)
		}
	}

	return seedTimeCategories(ctx, tx, project.ID)
}

// seedTimeCategories gives a new project the time categories every project starts with
func seedTimeCategories(ctx context.Context, tx *sql.Tx, projectID string) error {
	for i, category := range thunderdome.DefaultTimeCategories {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_time_category (project_id, name, color, sort_order) VALUES ($1, $2, $3, $4)`,
			projectID, category.Name, category.Color, i+1,
		); err != nil {
			return fmt.Errorf("create project time categories error: %w", err)
		}
	}

	return nil
}

// updateError explains why an update matched no row: the project isn't there, or the request named another key
func (s *Service) updateError(ctx context.Context, err error, where string, args ...any) error {
	if !errors.Is(err, sql.ErrNoRows) {
		return writeError("update project", err)
	}

	var exists, archived bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) > 0, COALESCE(BOOL_OR(archived_at IS NOT NULL), FALSE)
		FROM thunderdome.project WHERE `+where, args...,
	).Scan(&exists, &archived); err != nil {
		return fmt.Errorf("update project exists error: %w", err)
	}
	// an archived project is read only, however it is changed
	if archived {
		return thunderdome.ErrProjectArchived
	}
	if exists {
		return thunderdome.ErrProjectKeyImmutable
	}

	return thunderdome.ErrProjectNotFound
}

// itemLookupsAvailable fails when the project's items use a custom type, status or priority that its owner, and the
// owner's parents, don't have
func itemLookupsAvailable(ctx context.Context, tx *sql.Tx, projectID string) error {
	var unavailable bool
	if err := tx.QueryRowContext(ctx,
		`WITH owner AS (
			SELECT COALESCE(p.organization_id, t.organization_id, od.organization_id) AS organization_id,
				od.id AS department_id, t.id AS team_id
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			WHERE p.id = $1
		), used AS (
			SELECT l.organization_id, l.department_id, l.team_id FROM thunderdome.project_item i
			JOIN thunderdome.item_type l ON l.id = i.type_id WHERE i.project_id = $1
			UNION SELECT l.organization_id, l.department_id, l.team_id FROM thunderdome.project_item i
			JOIN thunderdome.item_status l ON l.id = i.status_id WHERE i.project_id = $1
			UNION SELECT l.organization_id, l.department_id, l.team_id FROM thunderdome.project_item i
			JOIN thunderdome.item_priority l ON l.id = i.priority_id WHERE i.project_id = $1
		)
		SELECT EXISTS (
			SELECT 1 FROM used l, owner o
			WHERE num_nonnulls(l.organization_id, l.department_id, l.team_id) > 0
				AND NOT COALESCE(
					(l.team_id IS NULL AND l.department_id IS NULL AND l.organization_id = o.organization_id)
					OR (l.team_id IS NULL AND l.department_id = o.department_id)
					OR l.team_id = o.team_id, FALSE)
		)`,
		projectID,
	).Scan(&unavailable); err != nil {
		return fmt.Errorf("check project item lookups error: %w", err)
	}
	if unavailable {
		return thunderdome.ErrProjectItemLookupsUnavailable
	}

	return nil
}

// projectOrganization is the organization a project belongs to, itself or through its department or team, empty when
// none or when there is no such project
func projectOrganization(ctx context.Context, tx *sql.Tx, projectID string) (string, error) {
	var organizationID string
	err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(COALESCE(p.organization_id, d.organization_id, t.organization_id, td.organization_id)::text, '')
		FROM thunderdome.project p
		LEFT JOIN thunderdome.organization_department d ON d.id = p.department_id
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department td ON td.id = t.department_id
		WHERE p.id = $1`,
		projectID,
	).Scan(&organizationID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("get project organization error: %w", err)
	}

	return organizationID, nil
}

// dropItemSkills forgets the skills of a project's work items, and their history, which are its old organization's
func dropItemSkills(ctx context.Context, tx *sql.Tx, projectID string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_skill k USING thunderdome.project_item i
		WHERE i.id = k.item_id AND i.project_id = $1`, projectID,
	); err != nil {
		return fmt.Errorf("drop project item skills error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_history h USING thunderdome.project_item i
		WHERE i.id = h.item_id AND i.project_id = $1 AND h.field = 'skills'`, projectID,
	); err != nil {
		return fmt.Errorf("drop project item skill history error: %w", err)
	}

	return nil
}

// UpdateProject updates a project, including what it belongs to. The key can't be changed, it may be left empty.
func (s *Service) UpdateProject(ctx context.Context, project *thunderdome.Project) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update project error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	organizationBefore, err := projectOrganization(ctx, tx, project.ID)
	if err != nil {
		return err
	}
	err = scanProject(tx.QueryRowContext(ctx,
		`UPDATE thunderdome.project
		SET name = $3, description = $4, organization_id = NULLIF($5, '')::uuid,
			department_id = NULLIF($6, '')::uuid, team_id = NULLIF($7, '')::uuid, is_public = $8,
			color = COALESCE(NULLIF($9, ''), color), updated_at = NOW()
		WHERE id = $1 AND archived_at IS NULL AND ($2::text = '' OR project_key = $2)
		RETURNING `+projectColumns,
		project.ID,
		project.ProjectKey,
		project.Name,
		project.Description,
		project.OrganizationID,
		project.DepartmentID,
		project.TeamID,
		project.IsPublic,
		project.Color,
	), project)
	if err != nil {
		_ = tx.Rollback()
		return s.updateError(ctx, err, "id = $1", project.ID)
	}
	if err := itemLookupsAvailable(ctx, tx, project.ID); err != nil {
		return err
	}
	organizationAfter, err := projectOrganization(ctx, tx, project.ID)
	if err != nil {
		return err
	}
	if organizationAfter != organizationBefore {
		if err := dropItemSkills(ctx, tx, project.ID); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update project error: %w", err)
	}

	return nil
}

// updateScopedProject updates a project only when it belongs to the entity named by the column
func (s *Service) updateScopedProject(ctx context.Context, column string, entityID *string, project *thunderdome.Project) error {
	err := scanProject(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.project
		SET name = $4, description = $5, is_public = $6, color = COALESCE(NULLIF($7, ''), color), updated_at = NOW()
		WHERE id = $1 AND `+column+` = $2 AND archived_at IS NULL AND ($3::text = '' OR project_key = $3)
		RETURNING `+projectColumns,
		project.ID,
		entityID,
		project.ProjectKey,
		project.Name,
		project.Description,
		project.IsPublic,
		project.Color,
	), project)
	if err != nil {
		return s.updateError(ctx, err, "id = $1 AND "+column+" = $2", project.ID, entityID)
	}

	return nil
}

// UpdateOrganizationProject updates an existing organization project
func (s *Service) UpdateOrganizationProject(ctx context.Context, project *thunderdome.Project) error {
	return s.updateScopedProject(ctx, "organization_id", project.OrganizationID, project)
}

// UpdateDepartmentProject updates an existing department project
func (s *Service) UpdateDepartmentProject(ctx context.Context, project *thunderdome.Project) error {
	return s.updateScopedProject(ctx, "department_id", project.DepartmentID, project)
}

// UpdateTeamProject updates an existing team project
func (s *Service) UpdateTeamProject(ctx context.Context, project *thunderdome.Project) error {
	return s.updateScopedProject(ctx, "team_id", project.TeamID, project)
}

// deleteOne runs a statement that must remove a row, returning notFound when it removed none
func (s *Service) deleteOne(ctx context.Context, notFound error, query string, args ...any) error {
	result, err := s.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("delete error: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete rows affected error: %w", err)
	}
	if affected == 0 {
		return notFound
	}

	return nil
}

// DeleteProject deletes a project by its ID
func (s *Service) DeleteProject(ctx context.Context, projectID string) error {
	return s.deleteProjects(ctx, `id = $1`, projectID)
}

// DeleteOrganizationProject deletes an organization project by its ID
func (s *Service) DeleteOrganizationProject(ctx context.Context, orgID string, projectID string) error {
	return s.deleteProjects(ctx, `id = $1 AND organization_id = $2`, projectID, orgID)
}

// DeleteDepartmentProject deletes a department project by its ID
func (s *Service) DeleteDepartmentProject(ctx context.Context, deptID string, projectID string) error {
	return s.deleteProjects(ctx, `id = $1 AND department_id = $2`, projectID, deptID)
}

// DeleteTeamProject deletes a team project by its ID
func (s *Service) DeleteTeamProject(ctx context.Context, teamID string, projectID string) error {
	return s.deleteProjects(ctx, `id = $1 AND team_id = $2`, projectID, teamID)
}

// OwnerProjects is the condition over thunderdome.project that it is owned by, or takes part in, the team, department
// or organization the column names, the owner's ID being the SQL expression. The column is team_id, department_id or
// organization_id.
func OwnerProjects(column string, owner string) string {
	switch column {
	case "team_id":
		return TeamProjects(owner)
	case "department_id":
		return `(project.department_id = ` + owner + ` OR project.team_id IN (
			SELECT id FROM thunderdome.team WHERE department_id = ` + owner + `))`
	default:
		return `(project.organization_id = ` + owner + `
			OR project.department_id IN (
				SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `)
			OR project.team_id IN (SELECT id FROM thunderdome.team
				WHERE organization_id = ` + owner + ` OR department_id IN (
					SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `)))`
	}
}

// deleteProjects deletes the project matching the condition. Its peer reviews go with it, except released ones an
// organization still holds, as nothing could close or release the others afterwards.
func (s *Service) deleteProjects(ctx context.Context, where string, args ...any) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete project begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.review_cycle
		WHERE scope = 'project' AND (released_date IS NULL OR organization_id IS NULL)
			AND project_id IN (SELECT id FROM thunderdome.project WHERE `+where+`)`, args...); err != nil {
		return fmt.Errorf("delete project reviews error: %w", err)
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.project WHERE `+where, args...)
	if err != nil {
		return fmt.Errorf("delete project error: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete rows affected error: %w", err)
	}
	if affected == 0 {
		return thunderdome.ErrProjectNotFound
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("delete project commit error: %w", err)
	}

	return nil
}

// TeamEligible is the condition that a team attached to a project may still work in it, for queries outside this
// package
func TeamEligible(projectAlias string, teamAlias string) string {
	return teamEligible(projectAlias, teamAlias)
}
