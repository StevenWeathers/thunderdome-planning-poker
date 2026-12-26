package sketchboard

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// that an element of the board `s` links to the work item of the second parameter in the project of the first
const itemOnShape = `EXISTS (SELECT 1 FROM thunderdome.sketchboard_element e WHERE e.sketchboard_id = s.id
	AND e.data->>'link' = '/projects/' || $1::uuid::text || '/items/' || $2::uuid::text)`

// that the board `s` is attached to the work item of the second parameter
const itemAttached = `EXISTS (SELECT 1 FROM thunderdome.sketchboard_item_link l
	WHERE l.sketchboard_id = s.id AND l.item_id = $2::uuid)`

// ListItemSketchboards gets the project's boards attached to a work item of it, or with an element linking to it
func (s *Service) ListItemSketchboards(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.ItemSketchboard, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT s.id, s.name, `+itemAttached+`, `+itemOnShape+`
		FROM thunderdome.sketchboard s
		WHERE s.project_id = $1
			AND EXISTS (SELECT 1 FROM thunderdome.project_item i WHERE i.id = $2::uuid AND i.project_id = $1)
			AND (`+itemAttached+` OR `+itemOnShape+`)
		ORDER BY lower(s.name), s.id`, projectID, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item sketchboards error: %w", err)
	}
	defer rows.Close()

	boards := make([]*thunderdome.ItemSketchboard, 0)
	for rows.Next() {
		b := &thunderdome.ItemSketchboard{}
		if err := rows.Scan(&b.ID, &b.Name, &b.Attached, &b.OnShape); err != nil {
			return nil, fmt.Errorf("scan item sketchboard error: %w", err)
		}
		boards = append(boards, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item sketchboards error: %w", err)
	}

	return boards, nil
}

// AttachSketchboard puts a board on a work item, both of the project. Attaching it again changes nothing.
func (s *Service) AttachSketchboard(ctx context.Context, projectID string, itemID string, id string,
	userID string,
) error {
	result, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.sketchboard_item_link (sketchboard_id, item_id, created_by)
		SELECT s.id, i.id, $4 FROM thunderdome.sketchboard s
		JOIN thunderdome.project_item i ON i.project_id = s.project_id AND i.id = $2 AND i.archived_at IS NULL
		WHERE s.project_id = $1 AND s.id = $3
		ON CONFLICT (sketchboard_id, item_id) DO UPDATE SET item_id = EXCLUDED.item_id`,
		projectID, itemID, id, userID)
	if err != nil {
		return fmt.Errorf("attach sketchboard error: %w", err)
	}

	return one(result, nil, thunderdome.ErrSketchboardNotFound)
}

// DetachSketchboard takes a board off a work item of the project. An element linking to the item is left as it is.
func (s *Service) DetachSketchboard(ctx context.Context, projectID string, itemID string, id string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_item_link l
		USING thunderdome.sketchboard s, thunderdome.project_item i
		WHERE l.sketchboard_id = s.id AND l.item_id = i.id AND i.project_id = s.project_id AND i.archived_at IS NULL
			AND s.project_id = $1 AND i.id = $2 AND s.id = $3`,
		projectID, itemID, id)
	if err != nil {
		return fmt.Errorf("detach sketchboard error: %w", err)
	}

	return one(result, nil, thunderdome.ErrSketchboardNotFound)
}
