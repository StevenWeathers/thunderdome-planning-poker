package diagram

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func labelError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrDiagramLabelExists
	}

	return fmt.Errorf("%s diagram label error: %w", action, err)
}

// ListDiagramLabels gets the labels of an owner's diagrams, by name
func (s *Service) ListDiagramLabels(ctx context.Context, scope thunderdome.DiagramScope) ([]*thunderdome.DiagramLabel, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, name, color FROM thunderdome.diagram_label WHERE `+column+` = $1 ORDER BY lower(name), id`,
		ownerID)
	if err != nil {
		return nil, fmt.Errorf("list diagram labels error: %w", err)
	}
	defer rows.Close()

	labels := make([]*thunderdome.DiagramLabel, 0)
	for rows.Next() {
		l := &thunderdome.DiagramLabel{}
		if err := rows.Scan(&l.ID, &l.Name, &l.Color); err != nil {
			return nil, fmt.Errorf("scan diagram label error: %w", err)
		}
		labels = append(labels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram labels error: %w", err)
	}

	return labels, nil
}

// CreateDiagramLabel adds a label to an owner that has room for it
func (s *Service) CreateDiagramLabel(ctx context.Context, scope thunderdome.DiagramScope, name string,
	color string) (*thunderdome.DiagramLabel, error) {
	l := &thunderdome.DiagramLabel{Name: name, Color: color}
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	err = s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.diagram_label (`+column+`, name, color)
		SELECT $1, $2, $3
		WHERE (SELECT COUNT(*) FROM thunderdome.diagram_label WHERE `+column+` = $1) < $4
		RETURNING id`, ownerID, name, color, thunderdome.DiagramLabelsMax,
	).Scan(&l.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrDiagramLabelLimitReached
	}
	if err != nil {
		return nil, labelError("create", err)
	}

	return l, nil
}

// UpdateDiagramLabel renames or recolors a label of the owner
func (s *Service) UpdateDiagramLabel(ctx context.Context, scope thunderdome.DiagramScope, labelID string, name string,
	color string) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.diagram_label SET name = $3, color = $4 WHERE `+column+` = $1 AND id = $2`,
		ownerID, labelID, name, color)
	if err != nil {
		return labelError("update", err)
	}

	return oneLabel(result)
}

// DeleteDiagramLabel removes a label of the owner, from its diagrams too
func (s *Service) DeleteDiagramLabel(ctx context.Context, scope thunderdome.DiagramScope, labelID string) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_label WHERE `+column+` = $1 AND id = $2`, ownerID, labelID)
	if err != nil {
		return labelError("delete", err)
	}

	return oneLabel(result)
}

func oneLabel(result sql.Result) error {
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("change diagram label error: %w", err)
	} else if count == 0 {
		return thunderdome.ErrDiagramLabelNotFound
	}

	return nil
}

// SetDiagramDetails replaces what is said about a diagram, which is not part of its drawing: its description and which
// of the owner's labels it has
func (s *Service) SetDiagramDetails(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, description string,
	labelIDs []string) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set diagram details error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.diagram SET description = $3, updated_at = NOW() WHERE `+column+` = $1 AND id = $2`,
		ownerID, diagramID, description)
	if err != nil {
		return fmt.Errorf("set diagram details error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("set diagram details error: %w", err)
	} else if count == 0 {
		return thunderdome.ErrDiagramNotFound
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_label_link WHERE diagram_id = $1`, diagramID); err != nil {
		return fmt.Errorf("set diagram labels error: %w", err)
	}
	added, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.diagram_label_link (diagram_id, label_id)
		SELECT $2, id FROM thunderdome.diagram_label WHERE `+column+` = $1 AND id = ANY($3::uuid[])`,
		ownerID, diagramID, labelIDs)
	if err != nil {
		return fmt.Errorf("set diagram labels error: %w", err)
	}
	if count, err := added.RowsAffected(); err != nil {
		return fmt.Errorf("set diagram labels error: %w", err)
	} else if int(count) != len(labelIDs) {
		return thunderdome.ErrDiagramLabelNotFound
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set diagram details error: %w", err)
	}

	return nil
}
