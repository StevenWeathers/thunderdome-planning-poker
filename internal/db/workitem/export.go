package workitem

import (
	"context"
	"fmt"
	"regexp"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// images stay in Thunderdome, so their tags would point at nothing the reader of a file can open
var imageTags = regexp.MustCompile(`<img\b[^>]*>`)

// ExportItems gets the listed items of a project, archived ones included, in rank order, failing unless all are found
func (s *Service) ExportItems(ctx context.Context, projectID string, itemIDs []string,
) ([]*thunderdome.ExportedItem, error) {
	ids := slices.Compact(slices.Sorted(slices.Values(itemIDs)))
	if len(ids) == 0 || len(ids) > thunderdome.ItemExportMaxItems {
		return nil, thunderdome.ErrItemExportInvalid
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+itemColumns+`, COALESCE(i.description, ''), type.name, status.name, status.category,
			COALESCE(priority.name, '') `+itemTables+`
		JOIN thunderdome.item_type type ON type.id = i.type_id
		JOIN thunderdome.item_status status ON status.id = i.status_id
		LEFT JOIN thunderdome.item_priority priority ON priority.id = i.priority_id
		WHERE i.project_id = $1 AND i.id = ANY($2::text[]::uuid[])
		ORDER BY i.rank, i.id`,
		projectID, ids,
	)
	if err != nil {
		return nil, fmt.Errorf("export items error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.Item, 0, len(ids))
	exported := make([]*thunderdome.ExportedItem, 0, len(ids))
	for rows.Next() {
		item := &thunderdome.Item{}
		out := &thunderdome.ExportedItem{}
		if err := scanItem(rows, item, &item.Description, &out.Type, &out.Status, &out.StatusCategory,
			&out.Priority); err != nil {
			return nil, fmt.Errorf("scan export item error: %w", err)
		}
		items = append(items, item)
		exported = append(exported, out)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("export items error: %w", err)
	}
	if len(items) != len(ids) {
		return nil, thunderdome.ErrItemNotFound
	}

	if err := s.addAssignees(ctx, items); err != nil {
		return nil, err
	}

	for index, item := range items {
		out := exported[index]
		out.Key, out.Title, out.StoryPoints, out.ParentKey = item.ItemKey, item.Title, item.StoryPoints, item.ParentKey
		out.Release, out.Sprint, out.Labels = item.ReleaseName, item.SprintName, item.Labels
		out.StartDate, out.EndDate = item.StartDate, item.EndDate
		out.ExternalReferenceID, out.ExternalReferenceLink = item.ExternalReferenceID, item.ExternalReferenceLink
		out.CreatedAt, out.UpdatedAt, out.ArchivedAt = item.CreatedAt, item.UpdatedAt, item.ArchivedAt
		// who was mentioned is of no use outside the project, the name stays as text
		out.Description = imageTags.ReplaceAllString(
			mentionAttributes.ReplaceAllString(s.sanitize(item.Description), ""), "")
		out.Assignees = make([]string, 0, len(item.Assignees))
		for _, assignee := range item.Assignees {
			out.Assignees = append(out.Assignees, assignee.Name)
		}
		if item.Reporter != nil {
			out.Reporter = item.Reporter.Name
		}
	}

	return exported, nil
}
