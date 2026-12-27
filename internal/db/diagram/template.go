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

// ListDiagramTemplates gets an owner's diagram templates by name
func (s *Service) ListDiagramTemplates(ctx context.Context,
	scope thunderdome.DiagramScope) ([]*thunderdome.DiagramTemplate, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, name, data, created_at FROM thunderdome.diagram_template
		WHERE `+column+` = $1 ORDER BY lower(name), id`, ownerID)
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

// CreateDiagramTemplate keeps a diagram's drawing, as it is, as a template of its owner. The shapes' links are
// left out, as a template's copies are not about the same things.
func (s *Service) CreateDiagramTemplate(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	name string) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("create diagram template error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// held so that two made at once don't pass the limit
	if err := hold(ctx, tx, scope); err != nil {
		return err
	}
	var id string
	source, err := lock(ctx, tx, scope, diagramID)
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
		`INSERT INTO thunderdome.diagram_template (`+column+`, name, data, created_by)
		SELECT $1, $2, $3, $4
		WHERE (SELECT COUNT(*) FROM thunderdome.diagram_template WHERE `+column+` = $1) < $5
		RETURNING id`,
		ownerID, name, string(encoded), userID, thunderdome.DiagramTemplatesMax,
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

// RenameDiagramTemplate gives an owner's template another name
func (s *Service) RenameDiagramTemplate(ctx context.Context, scope thunderdome.DiagramScope, templateID string, name string) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.diagram_template SET name = $3 WHERE `+column+` = $1 AND id = $2`,
		ownerID, templateID, name)
	if err != nil {
		return templateError("rename diagram template", err)
	}

	return oneTemplate(result)
}

// DeleteDiagramTemplate removes an owner's template, leaving the diagrams made from it
func (s *Service) DeleteDiagramTemplate(ctx context.Context, scope thunderdome.DiagramScope, templateID string) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_template WHERE `+column+` = $1 AND id = $2`, ownerID, templateID)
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
