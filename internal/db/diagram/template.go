package diagram

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func templateError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrDiagramTemplateExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// ListDiagramTemplates gets a project's diagram templates by name
func (s *Service) ListDiagramTemplates(ctx context.Context,
	projectID string) ([]*thunderdome.DiagramTemplate, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, name, data, created_at FROM thunderdome.diagram_template
		WHERE project_id = $1 ORDER BY lower(name), id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list diagram templates error: %w", err)
	}
	defer rows.Close()

	templates := make([]*thunderdome.DiagramTemplate, 0)
	for rows.Next() {
		t := &thunderdome.DiagramTemplate{}
		var data []byte
		if err := rows.Scan(&t.ID, &t.Name, &data, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan diagram template error: %w", err)
		}
		if err := json.Unmarshal(data, &t.Data); err != nil {
			return nil, fmt.Errorf("decode diagram template error: %w", err)
		}
		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram templates error: %w", err)
	}

	return templates, nil
}

// CreateDiagramTemplate keeps a diagram's drawing, as it is, as a template of its project. The shapes' links are
// left out, as a template's copies are not about the same things.
func (s *Service) CreateDiagramTemplate(ctx context.Context, projectID string, diagramID string, userID string,
	name string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("create diagram template error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// held so that two made at once don't pass the limit
	var id string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.project WHERE id = $1 FOR NO KEY UPDATE`, projectID,
	).Scan(&id); err != nil {
		return fmt.Errorf("create diagram template error: %w", err)
	}
	source, err := lock(ctx, tx, projectID, diagramID)
	if err != nil {
		return err
	}
	data, err := source.decode()
	if err != nil {
		return err
	}
	data.Unlink()
	encoded, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("encode diagram template error: %w", err)
	}
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.diagram_template (project_id, name, data, created_by)
		SELECT $1, $2, $3, $4
		WHERE (SELECT COUNT(*) FROM thunderdome.diagram_template WHERE project_id = $1) < $5
		RETURNING id`,
		projectID, name, string(encoded), userID, thunderdome.DiagramTemplatesMax,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrDiagramTemplateLimitReached
	}
	if err != nil {
		return templateError("create diagram template", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("create diagram template error: %w", err)
	}

	return nil
}

// RenameDiagramTemplate gives a project's template another name
func (s *Service) RenameDiagramTemplate(ctx context.Context, projectID string, templateID string, name string) error {
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.diagram_template SET name = $3 WHERE project_id = $1 AND id = $2`,
		projectID, templateID, name)
	if err != nil {
		return templateError("rename diagram template", err)
	}

	return oneTemplate(result)
}

// DeleteDiagramTemplate removes a project's template, leaving the diagrams made from it
func (s *Service) DeleteDiagramTemplate(ctx context.Context, projectID string, templateID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_template WHERE project_id = $1 AND id = $2`, projectID, templateID)
	if err != nil {
		return fmt.Errorf("delete diagram template error: %w", err)
	}

	return oneTemplate(result)
}

func oneTemplate(result sql.Result) error {
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("diagram template error: %w", err)
	}
	if n == 0 {
		return thunderdome.ErrDiagramTemplateNotFound
	}

	return nil
}
