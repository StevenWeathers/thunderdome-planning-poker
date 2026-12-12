package workitem

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetEpicTimeline gives what the project timeline draws on its epics, the items of the types at the top of the
// hierarchy: how far along the work directly under each is, and which epics block which. Work closed without being
// delivered is left out of the progress, as archived items are.
func (s *Service) GetEpicTimeline(ctx context.Context, projectID string) (*thunderdome.EpicTimeline, error) {
	timeline := &thunderdome.EpicTimeline{
		Progress:  make(map[string]*thunderdome.ItemProgress),
		BlockedBy: make(map[string][]string),
	}

	progress, err := s.DB.QueryContext(ctx,
		`SELECT e.id, s.category::text, COUNT(*)
		FROM thunderdome.project_item e
		JOIN thunderdome.item_type et ON et.id = e.type_id AND et.hierarchy_level = 0
		JOIN thunderdome.project_item c ON c.parent_id = e.id AND c.archived_at IS NULL
		JOIN thunderdome.item_status s ON s.id = c.status_id AND NOT s.not_delivered
		WHERE e.project_id = $1 AND e.archived_at IS NULL
		GROUP BY e.id, s.category`, projectID)
	if err != nil {
		return nil, fmt.Errorf("get epic timeline progress error: %w", err)
	}
	defer progress.Close()

	for progress.Next() {
		var id, category string
		var count int
		if err := progress.Scan(&id, &category, &count); err != nil {
			return nil, fmt.Errorf("scan epic timeline progress error: %w", err)
		}
		if timeline.Progress[id] == nil {
			timeline.Progress[id] = &thunderdome.ItemProgress{}
		}
		switch category {
		case thunderdome.ItemCategoryDone:
			timeline.Progress[id].Done += count
		case thunderdome.ItemCategoryInProgress:
			timeline.Progress[id].InProgress += count
		default:
			timeline.Progress[id].ToDo += count
		}
	}
	if err := progress.Err(); err != nil {
		return nil, fmt.Errorf("get epic timeline progress error: %w", err)
	}

	links, err := s.DB.QueryContext(ctx,
		`SELECT l.target_item_id, l.source_item_id
		FROM thunderdome.project_item_link l
		JOIN thunderdome.project_item blocker ON blocker.id = l.source_item_id AND blocker.archived_at IS NULL
		JOIN thunderdome.item_type bt ON bt.id = blocker.type_id AND bt.hierarchy_level = 0
		JOIN thunderdome.project_item blocked ON blocked.id = l.target_item_id AND blocked.archived_at IS NULL
		JOIN thunderdome.item_type dt ON dt.id = blocked.type_id AND dt.hierarchy_level = 0
		WHERE l.link_type = 'blocks' AND blocker.project_id = $1 AND blocked.project_id = $1
		ORDER BY blocker.rank, blocker.id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("get epic timeline dependencies error: %w", err)
	}
	defer links.Close()

	for links.Next() {
		var blocked, blocker string
		if err := links.Scan(&blocked, &blocker); err != nil {
			return nil, fmt.Errorf("scan epic timeline dependency error: %w", err)
		}
		timeline.BlockedBy[blocked] = append(timeline.BlockedBy[blocked], blocker)
	}
	if err := links.Err(); err != nil {
		return nil, fmt.Errorf("get epic timeline dependencies error: %w", err)
	}

	return timeline, nil
}
