package diagram

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// onShape is the condition that a shape of the diagram `d` is tied to the work item of the second parameter
const onShape = `d.data->'nodes' @> jsonb_build_array(jsonb_build_object('link',
	jsonb_build_object('type', 'workItem', 'id', $2::text)))`

// attached is the condition that the diagram `d` is attached to the work item of the second parameter
const attached = `EXISTS (SELECT 1 FROM thunderdome.diagram_item_link l
	WHERE l.diagram_id = d.id AND l.item_id = $2::uuid)`

// ListItemDiagrams gets the diagrams attached to a work item of the project, or with a shape tied to it
func (s *Service) ListItemDiagrams(ctx context.Context, projectID string,
	itemID string) ([]*thunderdome.ItemDiagram, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT d.id, d.name, d.data, `+attached+`, `+onShape+`
		FROM thunderdome.diagram d
		WHERE d.project_id = $1
			AND EXISTS (SELECT 1 FROM thunderdome.project_item i WHERE i.id = $2::uuid AND i.project_id = $1)
			AND (`+attached+` OR `+onShape+`)
		ORDER BY lower(d.name), d.id`, projectID, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item diagrams error: %w", err)
	}
	defer rows.Close()

	diagrams := make([]*thunderdome.ItemDiagram, 0)
	for rows.Next() {
		d := &thunderdome.ItemDiagram{}
		var data []byte
		if err := rows.Scan(&d.ID, &d.Name, &data, &d.Attached, &d.OnShape); err != nil {
			return nil, fmt.Errorf("scan item diagram error: %w", err)
		}
		if err := json.Unmarshal(data, &d.Data); err != nil {
			return nil, fmt.Errorf("decode diagram data error: %w", err)
		}
		diagrams = append(diagrams, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item diagrams error: %w", err)
	}

	return diagrams, nil
}

// AttachDiagram puts a diagram on a work item, both of the project. Attaching it again changes nothing.
func (s *Service) AttachDiagram(ctx context.Context, projectID string, itemID string, diagramID string,
	userID string) error {
	result, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.diagram_item_link (diagram_id, item_id, created_by)
		SELECT d.id, i.id, $4 FROM thunderdome.diagram d
		JOIN thunderdome.project_item i ON i.project_id = d.project_id AND i.id = $2 AND i.archived_at IS NULL
		WHERE d.project_id = $1 AND d.id = $3
		ON CONFLICT (diagram_id, item_id) DO UPDATE SET item_id = EXCLUDED.item_id`,
		projectID, itemID, diagramID, userID)
	if err != nil {
		return fmt.Errorf("attach diagram error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("attach diagram error: %w", err)
	} else if count == 0 {
		return thunderdome.ErrDiagramNotFound
	}

	return nil
}

// DetachDiagram takes a diagram off a work item of the project. A shape tied to the item is left as it is.
func (s *Service) DetachDiagram(ctx context.Context, projectID string, itemID string, diagramID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_item_link l
		USING thunderdome.diagram d, thunderdome.project_item i
		WHERE l.diagram_id = d.id AND l.item_id = i.id AND i.project_id = d.project_id AND i.archived_at IS NULL
			AND d.project_id = $1 AND i.id = $2 AND d.id = $3`,
		projectID, itemID, diagramID)
	if err != nil {
		return fmt.Errorf("detach diagram error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("detach diagram error: %w", err)
	} else if count == 0 {
		return thunderdome.ErrDiagramNotFound
	}

	return nil
}
