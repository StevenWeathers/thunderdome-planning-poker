package diagram

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsDiagramFavorite gets whether the user marked an owner's diagram as a favorite
func (s *Service) IsDiagramFavorite(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
	userID string) (bool, error) {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return false, err
	}

	var favorite bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.diagram_favorite WHERE diagram_id = $1 AND user_id = $2)`,
		diagramID, userID,
	).Scan(&favorite); err != nil {
		return false, fmt.Errorf("get diagram favorite error: %w", err)
	}

	return favorite, nil
}

// SetDiagramFavorite marks an owner's diagram as a favorite of the user, or takes the mark back
func (s *Service) SetDiagramFavorite(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	favorite bool) error {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return err
	}

	query := `DELETE FROM thunderdome.diagram_favorite WHERE diagram_id = $1 AND user_id = $2`
	if favorite {
		query = `INSERT INTO thunderdome.diagram_favorite (diagram_id, user_id) VALUES ($1, $2)
			ON CONFLICT (diagram_id, user_id) DO NOTHING`
	}
	if _, err := s.DB.ExecContext(ctx, query, diagramID, userID); err != nil {
		return fmt.Errorf("set diagram favorite error: %w", err)
	}

	return nil
}

// favorites gets which of an owner's diagrams the user marked
func (s *Service) favorites(ctx context.Context, scope thunderdome.DiagramScope, userID string) (map[string]bool, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT f.diagram_id FROM thunderdome.diagram_favorite f
		JOIN thunderdome.diagram d ON d.id = f.diagram_id
		WHERE d.`+column+` = $1 AND f.user_id = $2`, ownerID, userID)
	if err != nil {
		return nil, fmt.Errorf("list diagram favorites error: %w", err)
	}
	defer rows.Close()

	found := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan diagram favorite error: %w", err)
		}
		found[id] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram favorites error: %w", err)
	}

	return found, nil
}
