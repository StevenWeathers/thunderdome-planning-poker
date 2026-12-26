package sketchboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// visible is the condition that a row of an alias belongs to the owner or to one above it, with its arguments numbered
// from $1. Labels and templates are seen that way.
func visible(ctx context.Context, db querier, scope thunderdome.SketchboardScope, alias string) (string, []any, error) {
	var query, id string
	switch {
	case scope.ProjectID != "":
		query, id = `SELECT COALESCE(p.team_id::text, ''), COALESCE(p.department_id::text, t.department_id::text, ''),
				COALESCE(p.organization_id::text, t.organization_id::text, od.organization_id::text, '')
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			WHERE p.id = $1`, scope.ProjectID
	case scope.TeamID != "":
		query, id = `SELECT t.id::text, COALESCE(t.department_id::text, ''),
				COALESCE(t.organization_id::text, od.organization_id::text, '')
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = $1`, scope.TeamID
	case scope.DepartmentID != "":
		query, id = `SELECT '', od.id::text, od.organization_id::text FROM thunderdome.organization_department od
			WHERE od.id = $1`, scope.DepartmentID
	default:
		query, id = `SELECT '', '', $1::text`, scope.OrganizationID
	}

	var team, department, organization string
	if err := db.QueryRowContext(ctx, query, id).Scan(&team, &department, &organization); err != nil {
		return "", nil, fmt.Errorf("get sketchboard owners error: %w", err)
	}

	where := fmt.Sprintf(`(%[1]s.project_id = NULLIF($1, '')::uuid OR %[1]s.team_id = NULLIF($2, '')::uuid
		OR %[1]s.department_id = NULLIF($3, '')::uuid OR %[1]s.organization_id = NULLIF($4, '')::uuid)`, alias)

	return where, []any{scope.ProjectID, team, department, organization}, nil
}

func uniqueError(action string, exists error, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return exists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

func one(result sql.Result, err error, notFound error) error {
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(notFound, err)
	}

	return nil
}

// IsSketchboardFavorite says whether the user marked a board
func (s *Service) IsSketchboardFavorite(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string,
) (bool, error) {
	if err := s.owned(ctx, scope, id); err != nil {
		return false, err
	}
	var favorite bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.sketchboard_favorite WHERE sketchboard_id = $1 AND user_id = $2)`,
		id, userID,
	).Scan(&favorite); err != nil {
		return false, fmt.Errorf("get sketchboard favorite error: %w", err)
	}

	return favorite, nil
}

// SetSketchboardFavorite marks a board as a favorite of the user, or takes the mark back
func (s *Service) SetSketchboardFavorite(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, favorite bool,
) error {
	if _, err := s.GetSketchboard(ctx, scope, id, 1); err != nil {
		return err
	}
	query := `DELETE FROM thunderdome.sketchboard_favorite WHERE sketchboard_id = $1 AND user_id = $2`
	if favorite {
		query = `INSERT INTO thunderdome.sketchboard_favorite (sketchboard_id, user_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`
	}
	if _, err := s.DB.ExecContext(ctx, query, id, userID); err != nil {
		return fmt.Errorf("set sketchboard favorite error: %w", err)
	}

	return nil
}

// ListSketchboardLabels gets the labels an owner's sketchboards can carry, its own and those from above, by name
func (s *Service) ListSketchboardLabels(ctx context.Context, scope thunderdome.SketchboardScope,
) ([]*thunderdome.SketchboardLabel, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	where, args, err := visible(ctx, s.DB, scope, "l")
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT l.id, l.name, l.color, l.`+column+` IS DISTINCT FROM $5::uuid
		FROM thunderdome.sketchboard_label l WHERE `+where+` ORDER BY lower(l.name), l.id`,
		append(args, ownerID)...)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard labels error: %w", err)
	}
	defer rows.Close()

	labels := make([]*thunderdome.SketchboardLabel, 0)
	for rows.Next() {
		label := &thunderdome.SketchboardLabel{}
		if err := rows.Scan(&label.ID, &label.Name, &label.Color, &label.Inherited); err != nil {
			return nil, fmt.Errorf("scan sketchboard label error: %w", err)
		}
		labels = append(labels, label)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard labels error: %w", err)
	}

	return labels, nil
}

// CreateSketchboardLabel adds a label to an owner that has room for it
func (s *Service) CreateSketchboardLabel(ctx context.Context, scope thunderdome.SketchboardScope, name string,
	color string,
) (*thunderdome.SketchboardLabel, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	label := &thunderdome.SketchboardLabel{Name: name, Color: color}
	err = s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.sketchboard_label (`+column+`, name, color)
		SELECT $1, $2, $3
		WHERE (SELECT COUNT(*) FROM thunderdome.sketchboard_label WHERE `+column+` = $1) < $4
		RETURNING id`, ownerID, name, color, thunderdome.SketchboardLabelsMax,
	).Scan(&label.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSketchboardLabelLimitReached
	}
	if err != nil {
		return nil, uniqueError("create sketchboard label", thunderdome.ErrSketchboardLabelExists, err)
	}

	return label, nil
}

// UpdateSketchboardLabel renames or recolors one of the owner's own labels
func (s *Service) UpdateSketchboardLabel(ctx context.Context, scope thunderdome.SketchboardScope, labelID string,
	name string, color string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard_label SET name = $3, color = $4 WHERE `+column+` = $1 AND id = $2`,
		ownerID, labelID, name, color)
	if err != nil {
		return uniqueError("update sketchboard label", thunderdome.ErrSketchboardLabelExists, err)
	}

	return one(result, nil, thunderdome.ErrSketchboardLabelNotFound)
}

// DeleteSketchboardLabel removes one of the owner's own labels, from the sketchboards that carry it too
func (s *Service) DeleteSketchboardLabel(ctx context.Context, scope thunderdome.SketchboardScope,
	labelID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_label WHERE `+column+` = $1 AND id = $2`, ownerID, labelID)

	return one(result, err, thunderdome.ErrSketchboardLabelNotFound)
}

// SetSketchboardLabels replaces the labels of a sketchboard. Those its owner can't see are left out.
func (s *Service) SetSketchboardLabels(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	labelIDs []string,
) error {
	if len(labelIDs) > thunderdome.SketchboardLabelsPerBoard {
		return thunderdome.ErrSketchboardLabelLimitReached
	}
	if _, err := s.GetSketchboard(ctx, scope, id, 1); err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set sketchboard labels error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	where, args, err := visible(ctx, tx, scope, "l")
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_board_label WHERE sketchboard_id = $1`, id); err != nil {
		return fmt.Errorf("set sketchboard labels error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.sketchboard_board_label (sketchboard_id, label_id)
		SELECT $5, l.id FROM thunderdome.sketchboard_label l WHERE `+where+` AND l.id = ANY($6::text[]::uuid[])`,
		append(args, id, labelIDs)...); err != nil {
		return fmt.Errorf("set sketchboard labels error: %w", err)
	}

	return tx.Commit()
}

// ListSketchboardTemplates gets the templates an owner can start sketchboards from, its own and those from above
func (s *Service) ListSketchboardTemplates(ctx context.Context, scope thunderdome.SketchboardScope,
) ([]*thunderdome.SketchboardTemplate, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	where, args, err := visible(ctx, s.DB, scope, "t")
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT t.id, t.name, t.`+column+` IS DISTINCT FROM $5::uuid, t.created_at
		FROM thunderdome.sketchboard_template t WHERE `+where+` ORDER BY lower(t.name), t.id`,
		append(args, ownerID)...)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard templates error: %w", err)
	}
	defer rows.Close()

	templates := make([]*thunderdome.SketchboardTemplate, 0)
	for rows.Next() {
		t := &thunderdome.SketchboardTemplate{}
		if err := rows.Scan(&t.ID, &t.Name, &t.Inherited, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan sketchboard template error: %w", err)
		}
		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard templates error: %w", err)
	}

	return templates, nil
}

// GetSketchboardTemplate gets what a template the owner can see draws, and whose it is
func (s *Service) GetSketchboardTemplate(ctx context.Context, scope thunderdome.SketchboardScope, templateID string,
) (*thunderdome.SketchboardContent, thunderdome.SketchboardScope, error) {
	var owner thunderdome.SketchboardScope
	where, args, err := visible(ctx, s.DB, scope, "t")
	if err != nil {
		return nil, owner, err
	}
	var data []byte
	err = s.DB.QueryRowContext(ctx,
		`SELECT t.data, COALESCE(t.project_id::text, ''), COALESCE(t.team_id::text, ''),
			COALESCE(t.department_id::text, ''), COALESCE(t.organization_id::text, '')
		FROM thunderdome.sketchboard_template t WHERE `+where+` AND t.id = $5`, append(args, templateID)...,
	).Scan(&data, &owner.ProjectID, &owner.TeamID, &owner.DepartmentID, &owner.OrganizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, owner, thunderdome.ErrSketchboardTemplateNotFound
	}
	if err != nil {
		return nil, owner, fmt.Errorf("get sketchboard template error: %w", err)
	}
	content := &thunderdome.SketchboardContent{}
	if err := json.Unmarshal(data, content); err != nil {
		return nil, owner, fmt.Errorf("decode sketchboard template error: %w", err)
	}

	return content, owner, nil
}

// CreateSketchboardTemplate saves what is on one of the owner's sketchboards as a template
func (s *Service) CreateSketchboardTemplate(ctx context.Context, scope thunderdome.SketchboardScope, userID string,
	name string, boardID string,
) (*thunderdome.SketchboardTemplate, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	board, err := s.GetSketchboard(ctx, scope, boardID, 0)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(thunderdome.SketchboardContent{Background: board.Background, Elements: board.Elements})
	if err != nil {
		return nil, fmt.Errorf("encode sketchboard template error: %w", err)
	}

	t := &thunderdome.SketchboardTemplate{Name: name}
	err = s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.sketchboard_template (`+column+`, name, data, created_by)
		SELECT $1, $2, $3::jsonb, $4
		WHERE (SELECT COUNT(*) FROM thunderdome.sketchboard_template WHERE `+column+` = $1) < $5
		RETURNING id, created_at`, ownerID, name, string(data), userID, thunderdome.SketchboardTemplatesMax,
	).Scan(&t.ID, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSketchboardTemplateLimitReached
	}
	if err != nil {
		return nil, uniqueError("create sketchboard template", thunderdome.ErrSketchboardTemplateExists, err)
	}

	return t, nil
}

// RenameSketchboardTemplate renames one of the owner's own templates
func (s *Service) RenameSketchboardTemplate(ctx context.Context, scope thunderdome.SketchboardScope, templateID string,
	name string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard_template SET name = $3 WHERE `+column+` = $1 AND id = $2`,
		ownerID, templateID, name)
	if err != nil {
		return uniqueError("rename sketchboard template", thunderdome.ErrSketchboardTemplateExists, err)
	}

	return one(result, nil, thunderdome.ErrSketchboardTemplateNotFound)
}

// DeleteSketchboardTemplate removes one of the owner's own templates, leaving the boards made from it
func (s *Service) DeleteSketchboardTemplate(ctx context.Context, scope thunderdome.SketchboardScope,
	templateID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_template WHERE `+column+` = $1 AND id = $2`, ownerID, templateID)

	return one(result, err, thunderdome.ErrSketchboardTemplateNotFound)
}

// SketchboardTargets gets the owners a person belongs to or admins, directly or through what is above, leaving out
// archived projects. Whether they may draw there isn't told here.
func (s *Service) SketchboardTargets(ctx context.Context, userID string) ([]*thunderdome.SketchboardTarget, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH orgs AS (
			SELECT organization_id AS id, role FROM thunderdome.active_organization_user WHERE user_id = $1
		), depts AS (
			SELECT d.id, d.organization_id, d.name,
				d.organization_id IN (SELECT id FROM orgs WHERE role = 'ADMIN') OR EXISTS (
					SELECT 1 FROM thunderdome.active_department_user du
					WHERE du.department_id = d.id AND du.user_id = $1 AND du.role = 'ADMIN') AS admin
			FROM thunderdome.organization_department d
			WHERE d.organization_id IN (SELECT id FROM orgs WHERE role = 'ADMIN') OR EXISTS (
				SELECT 1 FROM thunderdome.active_department_user du WHERE du.department_id = d.id AND du.user_id = $1)
		), teams AS (
			SELECT t.id, t.name, t.department_id, COALESCE(t.organization_id, od.organization_id) AS organization_id
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.department_id IN (SELECT id FROM depts WHERE admin)
				OR COALESCE(t.organization_id, od.organization_id) IN (SELECT id FROM orgs WHERE role = 'ADMIN')
				OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = t.id AND tu.user_id = $1)
		), found AS (
			SELECT 1 AS kind_order, 'organization' AS kind, o.id, o.name, NULL::uuid AS department_id,
				o.id AS organization_id
			FROM orgs JOIN thunderdome.organization o ON o.id = orgs.id
			UNION ALL SELECT 2, 'department', id, name, id, organization_id FROM depts
			UNION ALL SELECT 3, 'team', id, name, department_id, organization_id FROM teams
			UNION ALL SELECT 4, 'project', p.id, p.name, COALESCE(p.department_id, t.department_id),
				COALESCE(p.organization_id, t.organization_id, od.organization_id)
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			WHERE p.archived_at IS NULL AND (
				p.team_id IN (SELECT id FROM teams) OR p.department_id IN (SELECT id FROM depts)
				OR p.organization_id IN (SELECT id FROM orgs)
				OR EXISTS (SELECT 1 FROM thunderdome.active_project_user pu WHERE pu.project_id = p.id AND pu.user_id = $1))
		)
		SELECT kind, id, name, COALESCE(department_id::text, ''), COALESCE(organization_id::text, '')
		FROM found ORDER BY kind_order, lower(name), id LIMIT $2`, userID, thunderdome.SketchboardTargetsMax)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard targets error: %w", err)
	}
	defer rows.Close()

	targets := make([]*thunderdome.SketchboardTarget, 0)
	for rows.Next() {
		t := &thunderdome.SketchboardTarget{}
		if err := rows.Scan(&t.Kind, &t.ID, &t.Name, &t.DepartmentID, &t.OrganizationID); err != nil {
			return nil, fmt.Errorf("scan sketchboard target error: %w", err)
		}
		targets = append(targets, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard targets error: %w", err)
	}

	return targets, nil
}

// MoveSketchboard gives a sketchboard to another owner that has room for it. images names the copies of its pictures
// made there, by the ID each element has now. Labels the new owner can't see come off it.
func (s *Service) MoveSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	target thunderdome.SketchboardScope, userID string, images map[string]string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	targetColumn, targetID, err := scopeColumn(target)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("move sketchboard error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := room(ctx, tx, targetColumn, targetID); err != nil {
		return err
	}
	owners := []string{"project_id", "team_id", "department_id", "organization_id"}
	set := make([]string, len(owners))
	for i, owner := range owners {
		set[i] = owner + " = NULL"
		if owner == targetColumn {
			set[i] = owner + " = $3"
		}
	}
	// its public link was the former owner's to give
	set = append(set, "share_token = NULL", "share_version = NULL")
	result, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard SET `+strings.Join(set, ", ")+`, revision = revision + 1, updated_by = $4,
			updated_at = NOW() WHERE `+column+` = $1 AND id = $2`, ownerID, id, targetID, userID)
	if err := one(result, err, thunderdome.ErrSketchboardNotFound); err != nil {
		return err
	}
	// it is no longer of the project whose work items it was attached to
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_item_link WHERE sketchboard_id = $1`, id); err != nil {
		return fmt.Errorf("move sketchboard work items error: %w", err)
	}
	for from, to := range images {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sketchboard_element SET data = jsonb_set(data, '{image}', to_jsonb($3::text))
			WHERE sketchboard_id = $1 AND data->>'image' = $2`, id, from, to); err != nil {
			return fmt.Errorf("move sketchboard pictures error: %w", err)
		}
		// what it can go back to names them too
		for _, query := range []string{
			`UPDATE thunderdome.sketchboard_history SET previous = replace(previous::text, $2, $3)::jsonb
			WHERE sketchboard_id = $1 AND strpos(previous::text, $2) > 0`,
			`UPDATE thunderdome.sketchboard_version SET data = replace(data::text, $2, $3)::jsonb
			WHERE sketchboard_id = $1 AND strpos(data::text, $2) > 0`,
		} {
			if _, err := tx.ExecContext(ctx, query, id, from, to); err != nil {
				return fmt.Errorf("move sketchboard pictures error: %w", err)
			}
		}
	}
	// comments show pictures by the board's address, which names the owner it had
	var address string
	if err := tx.QueryRowContext(ctx,
		`SELECT '/api/' || CASE
				WHEN s.project_id IS NOT NULL THEN 'projects/' || s.project_id
				WHEN s.team_id IS NOT NULL THEN 'teams/' || s.team_id
				WHEN s.organization_id IS NOT NULL THEN 'organizations/' || s.organization_id
				ELSE 'organizations/' || od.organization_id || '/departments/' || s.department_id
			END || '/sketchboards/' || s.id || '/images/'
		FROM thunderdome.sketchboard s
		LEFT JOIN thunderdome.organization_department od ON od.id = s.department_id
		WHERE s.id = $1`, id).Scan(&address); err != nil {
		return fmt.Errorf("move sketchboard comments error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard_comment
		SET comment = regexp_replace(comment, '/api/(projects|teams|organizations)/[^"<>]*?/sketchboards/' || $2 ||
			'/images/', $3, 'g')
		WHERE sketchboard_id = $1`, id, id, address); err != nil {
		return fmt.Errorf("move sketchboard comments error: %w", err)
	}
	for from, to := range images {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sketchboard_comment SET comment = replace(comment, $2, $3)
			WHERE sketchboard_id = $1 AND strpos(comment, $2) > 0`, id, from, to); err != nil {
			return fmt.Errorf("move sketchboard comments error: %w", err)
		}
	}
	where, args, err := visible(ctx, tx, target, "l")
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_board_label bl WHERE bl.sketchboard_id = $5 AND NOT EXISTS (
			SELECT 1 FROM thunderdome.sketchboard_label l WHERE l.id = bl.label_id AND `+where+`)`,
		append(args, id)...); err != nil {
		return fmt.Errorf("move sketchboard labels error: %w", err)
	}

	return tx.Commit()
}
