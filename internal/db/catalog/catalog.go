// Package catalog holds the service catalogs of teams, departments and organizations: what services they run, who owns
// them, where they are and what they depend on.
package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the PostgreSQL implementation of the service catalog data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// scopeColumn is the service column holding the owner, and the owner's ID
func scopeColumn(scope thunderdome.CatalogScope) (string, string, error) {
	switch {
	case scope.TeamID != "":
		return "team_id", scope.TeamID, nil
	case scope.DepartmentID != "":
		return "department_id", scope.DepartmentID, nil
	case scope.OrganizationID != "":
		return "organization_id", scope.OrganizationID, nil
	}

	return "", "", thunderdome.ErrCatalogServiceNotFound
}

// ownerTeams is the condition over the team `t` that it is the owner, or is in it, the owner's ID being the SQL
// expression
func ownerTeams(column string, owner string) string {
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

// viewerParam is the viewer ID for the access conditions, empty for a global admin who can open everything
func viewerParam(viewer thunderdome.ItemViewer) string {
	if viewer.IsAdmin {
		return ""
	}

	return viewer.UserID
}

const serviceColumns = `s.id, s.name, s.description, s.lifecycle, s.tier, COALESCE(s.owner_team_id::text, ''),
	COALESCE(ot.name, ''), array_to_json(s.labels)::text, COALESCE(s.team_id::text, ''),
	COALESCE(s.department_id::text, ''),
	COALESCE(s.organization_id::text, (SELECT od.organization_id::text FROM thunderdome.organization_department od
		WHERE od.id = s.department_id), ''),
	(SELECT COUNT(*) FROM thunderdome.catalog_service_dependency d WHERE d.service_id = s.id),
	(SELECT COUNT(*) FROM thunderdome.catalog_service_dependency d WHERE d.depends_on_id = s.id),
	s.created_at, s.updated_at`

const serviceFrom = `thunderdome.catalog_service s LEFT JOIN thunderdome.team ot ON ot.id = s.owner_team_id`

func scanService(row interface{ Scan(dest ...any) error }) (*thunderdome.CatalogService, error) {
	service := &thunderdome.CatalogService{}
	var labels string
	if err := row.Scan(&service.ID, &service.Name, &service.Description, &service.Lifecycle, &service.Tier,
		&service.OwnerTeamID, &service.OwnerTeamName, &labels, &service.TeamID, &service.DepartmentID,
		&service.OrganizationID, &service.DependsOnCount, &service.UsedByCount, &service.CreatedAt,
		&service.UpdatedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(labels), &service.Labels); err != nil || service.Labels == nil {
		service.Labels = make([]string, 0)
	}

	return service, nil
}

// likePattern is the text as a pattern that finds it anywhere, matching what it says and not what LIKE would make of it
func likePattern(text string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
}

// ListServices gets the services of an owner by name, those the filter lets through
func (s *Service) ListServices(ctx context.Context, scope thunderdome.CatalogScope, filter thunderdome.CatalogFilter,
) ([]*thunderdome.CatalogService, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if err := filter.Normalize(); err != nil {
		return nil, err
	}

	args := []any{ownerID}
	where := `s.` + column + ` = $1`
	add := func(condition string, value any) {
		args = append(args, value)
		where += ` AND ` + fmt.Sprintf(condition, len(args))
	}
	if filter.Text != "" {
		add(`(s.name ILIKE $%[1]d ESCAPE '\' OR s.description ILIKE $%[1]d ESCAPE '\')`, likePattern(filter.Text))
	}
	if filter.OwnerTeamID != "" {
		add(`s.owner_team_id = $%d`, filter.OwnerTeamID)
	}
	if filter.Unowned {
		where += ` AND s.owner_team_id IS NULL`
	}
	if filter.Tier != 0 {
		add(`s.tier = $%d`, filter.Tier)
	}
	if filter.Lifecycle != "" {
		add(`s.lifecycle = $%d`, filter.Lifecycle)
	}
	if filter.Label != "" {
		add(`$%d = ANY(s.labels)`, filter.Label)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+serviceColumns+` FROM `+serviceFrom+` WHERE `+where+` ORDER BY LOWER(s.name), s.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list catalog services error: %w", err)
	}
	defer rows.Close()

	services := make([]*thunderdome.CatalogService, 0)
	for rows.Next() {
		service, err := scanService(rows)
		if err != nil {
			return nil, fmt.Errorf("scan catalog service error: %w", err)
		}
		services = append(services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list catalog services error: %w", err)
	}

	return services, nil
}

// getService gets one of an owner's services without what it is tied to
func (s *Service) getService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string,
) (*thunderdome.CatalogService, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	service, err := scanService(s.DB.QueryRowContext(ctx,
		`SELECT `+serviceColumns+` FROM `+serviceFrom+` WHERE s.`+column+` = $1 AND s.id = $2`, ownerID, serviceID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrCatalogServiceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get catalog service error: %w", err)
	}

	return service, nil
}

func serviceWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrCatalogServiceExists
	}

	return fmt.Errorf("%s catalog service error: %w", action, err)
}

// CreateService adds a service to an owner. The input must be normalized.
func (s *Service) CreateService(ctx context.Context, scope thunderdome.CatalogScope, userID string,
	input thunderdome.CatalogServiceInput,
) (*thunderdome.CatalogService, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create catalog service error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var id string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.catalog_service (`+column+`, name, description, lifecycle, tier, labels, created_by)
		VALUES ($1, $2, $3, $4, $5, $6::text[], $7) RETURNING id`,
		ownerID, input.Name, input.Description, input.Lifecycle, input.Tier, input.Labels, userID,
	).Scan(&id); err != nil {
		return nil, serviceWriteError("create", err)
	}
	if err := fill(ctx, tx, column, ownerID, id, input); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create catalog service error: %w", err)
	}

	return s.getService(ctx, scope, id)
}

// UpdateService replaces what a service says of itself, its links and what it depends on. What it is linked to stays.
// The input must be normalized.
func (s *Service) UpdateService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string,
	input thunderdome.CatalogServiceInput,
) (*thunderdome.CatalogService, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("update catalog service error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.catalog_service SET name = $3, description = $4, lifecycle = $5, tier = $6,
			labels = $7::text[], updated_at = NOW()
		WHERE `+column+` = $1 AND id = $2`,
		ownerID, serviceID, input.Name, input.Description, input.Lifecycle, input.Tier, input.Labels)
	if err != nil {
		return nil, serviceWriteError("update", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return nil, errors.Join(thunderdome.ErrCatalogServiceNotFound, err)
	}
	if err := fill(ctx, tx, column, ownerID, serviceID, input); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("update catalog service error: %w", err)
	}

	return s.getService(ctx, scope, serviceID)
}

// fill sets the owning team, links and dependencies of a service, which must be of the owner
func fill(ctx context.Context, tx *sql.Tx, column string, ownerID string, serviceID string,
	input thunderdome.CatalogServiceInput,
) error {
	// the team that runs it is one of the owner's, or the owner itself
	if input.OwnerTeamID != "" {
		var found bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.team t WHERE t.id = $2 AND `+ownerTeams(column, "$1::uuid")+`)`,
			ownerID, input.OwnerTeamID).Scan(&found); err != nil {
			return fmt.Errorf("check catalog service team error: %w", err)
		}
		if !found {
			return thunderdome.ErrCatalogServiceInvalid
		}
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.catalog_service SET owner_team_id = NULLIF($2, '')::uuid WHERE id = $1`,
		serviceID, input.OwnerTeamID); err != nil {
		return fmt.Errorf("set catalog service team error: %w", err)
	}

	// what it depends on is of the same owner, and is not itself
	if len(input.DependsOn) > 0 {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.catalog_service
			WHERE `+column+` = $1 AND id = ANY($2::uuid[]) AND id <> $3`,
			ownerID, input.DependsOn, serviceID).Scan(&count); err != nil {
			return fmt.Errorf("check catalog service dependencies error: %w", err)
		}
		if count != len(input.DependsOn) {
			return thunderdome.ErrCatalogServiceInvalid
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.catalog_service_dependency WHERE service_id = $1`, serviceID); err != nil {
		return fmt.Errorf("set catalog service dependencies error: %w", err)
	}
	if len(input.DependsOn) > 0 {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.catalog_service_dependency (service_id, depends_on_id)
			SELECT $1, UNNEST($2::uuid[])`, serviceID, input.DependsOn); err != nil {
			return fmt.Errorf("set catalog service dependencies error: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.catalog_service_link WHERE service_id = $1`, serviceID); err != nil {
		return fmt.Errorf("set catalog service links error: %w", err)
	}
	for position, link := range input.Links {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.catalog_service_link (service_id, kind, name, url, position)
			VALUES ($1, $2, $3, $4, $5)`, serviceID, link.Kind, link.Name, link.URL, position); err != nil {
			return fmt.Errorf("set catalog service links error: %w", err)
		}
	}

	return nil
}

// DeleteService removes a service and what ties it to others, not the things it was linked to
func (s *Service) DeleteService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.catalog_service WHERE `+column+` = $1 AND id = $2`, ownerID, serviceID)
	if err != nil {
		return fmt.Errorf("delete catalog service error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrCatalogServiceNotFound, err)
	}

	return nil
}
