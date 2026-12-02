package workitem

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetLinkedItems gets work items by ID, as the viewer may see them: of one in a project they can't open only the key
// is given, and Restricted is set. Items that are gone are left out.
func (s *Service) GetLinkedItems(ctx context.Context, viewer thunderdome.ItemViewer, itemIDs []string,
) (map[string]*thunderdome.LinkedItem, error) {
	found := make(map[string]*thunderdome.LinkedItem, len(itemIDs))
	if len(itemIDs) == 0 {
		return found, nil
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+linkedColumns+`, `+project.VisibleTo("$2")+`
		FROM thunderdome.project_item i
		`+linkedTables+`
		WHERE i.id = ANY($1::text[]::uuid[])`,
		itemIDs, viewerParam(viewer),
	)
	if err != nil {
		return nil, fmt.Errorf("get linked items error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		item := &thunderdome.LinkedItem{}
		var open bool
		if err := scanLinked(rows, item, &open); err != nil {
			return nil, fmt.Errorf("scan linked item error: %w", err)
		}
		id := item.ID
		if !open {
			item = &thunderdome.LinkedItem{ItemKey: item.ItemKey, Restricted: true}
		}
		found[id] = item
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get linked items error: %w", err)
	}

	return found, nil
}
