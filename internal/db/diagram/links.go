package diagram

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// DropForeignDiagramLinks removes the links of shapes to work items, services and diagrams the project doesn't have,
// and the images it doesn't have, for a drawing made elsewhere
func (s *Service) DropForeignDiagramLinks(ctx context.Context, projectID string, data *thunderdome.DiagramData) error {
	linked := make([]string, 0)
	for _, node := range data.Nodes {
		if node.Link != nil {
			linked = append(linked, node.Link.ID)
		}
		if node.Image != "" {
			linked = append(linked, node.Image)
		}
	}
	if len(linked) == 0 {
		return nil
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT 'workItem', id::text FROM thunderdome.project_item WHERE project_id = $1 AND id::text = ANY($2::text[])
		UNION ALL SELECT 'service', service_id::text FROM thunderdome.catalog_service_project
			WHERE project_id = $1 AND service_id::text = ANY($2::text[])
		UNION ALL SELECT 'image', id::text FROM thunderdome.project_image WHERE project_id = $1 AND id::text = ANY($2::text[])
		UNION ALL SELECT 'diagram', id::text FROM thunderdome.diagram WHERE project_id = $1 AND id::text = ANY($2::text[])`,
		projectID, linked)
	if err != nil {
		return fmt.Errorf("find diagram links error: %w", err)
	}
	defer rows.Close()

	found := make(map[[2]string]bool)
	for rows.Next() {
		var key [2]string
		if err := rows.Scan(&key[0], &key[1]); err != nil {
			return fmt.Errorf("scan diagram link error: %w", err)
		}
		found[key] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("find diagram links error: %w", err)
	}
	for i := range data.Nodes {
		if link := data.Nodes[i].Link; link != nil && !found[[2]string{link.Type, link.ID}] {
			data.Nodes[i].Link = nil
		}
		if image := data.Nodes[i].Image; image != "" && !found[[2]string{"image", image}] {
			data.Nodes[i].Image = ""
		}
	}

	return nil
}
