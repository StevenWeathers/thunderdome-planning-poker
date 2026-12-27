package diagram

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// DropForeignDiagramLinks removes the links of shapes to work items, services and diagrams the owner doesn't have,
// and the images it doesn't have, for a drawing made elsewhere. Only a project has work items and services.
func (s *Service) DropForeignDiagramLinks(ctx context.Context, scope thunderdome.DiagramScope,
	data *thunderdome.DiagramData) error {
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
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	query := `SELECT 'diagram', id::text FROM thunderdome.diagram WHERE ` + column + ` = $1 AND id::text = ANY($2::text[])`
	if scope.ProjectID != "" {
		query += ` UNION ALL SELECT 'workItem', id::text FROM thunderdome.project_item
				WHERE project_id = $1 AND id::text = ANY($2::text[])
			UNION ALL SELECT 'service', service_id::text FROM thunderdome.catalog_service_project
				WHERE project_id = $1 AND service_id::text = ANY($2::text[])
			UNION ALL SELECT 'image', id::text FROM thunderdome.project_image
				WHERE project_id = $1 AND id::text = ANY($2::text[])`
	} else {
		// the pictures of other owners are kept in their wikis
		query += ` UNION ALL SELECT 'image', f.id::text FROM thunderdome.wiki_file f
			JOIN thunderdome.wiki w ON w.id = f.wiki_id
			WHERE w.` + column + ` = $1 AND f.kind = 'image' AND f.id::text = ANY($2::text[])`
	}
	rows, err := s.DB.QueryContext(ctx, query, ownerID, linked)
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
