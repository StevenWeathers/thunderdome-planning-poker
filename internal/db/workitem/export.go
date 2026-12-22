package workitem

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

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
	if err := addPitches(ctx, s.DB, items, true); err != nil {
		return nil, err
	}

	fields, err := s.GetProjectCustomFields(ctx, projectID)
	if err != nil {
		return nil, err
	}

	for index, item := range items {
		out := exported[index]
		out.Key, out.Title, out.StoryPoints, out.ParentKey = item.ItemKey, item.Title, item.StoryPoints, item.ParentKey
		out.Release, out.Sprint, out.Labels = item.ReleaseName, item.SprintName, item.Labels
		out.Cooldown = item.CooldownSprintName
		out.StartDate, out.EndDate = item.StartDate, item.EndDate
		out.ExternalReferenceID, out.ExternalReferenceLink = item.ExternalReferenceID, item.ExternalReferenceLink
		out.CreatedAt, out.UpdatedAt, out.ArchivedAt = item.CreatedAt, item.UpdatedAt, item.ArchivedAt
		// who was mentioned is of no use outside the project, the name stays as text
		out.Approval = item.ApprovalStatus
		out.TechDebt, out.DebtImpact, out.DebtEffort = item.TechDebt, item.DebtImpact, item.DebtEffort
		out.Score = item.Score
		out.NiceToHave = item.NiceToHave
		out.HillPosition = item.HillPosition
		out.Description = s.exportedText(item.Description)
		if pitch := item.Pitch; pitch != nil {
			out.Solution, out.RabbitHoles = s.exportedText(pitch.Solution), s.exportedText(pitch.RabbitHoles)
			out.NoGos, out.Appetite, out.PitchState = s.exportedText(pitch.NoGos), pitch.Appetite, pitch.State
		}
		out.Assignees = make([]string, 0, len(item.Assignees))
		for _, assignee := range item.Assignees {
			out.Assignees = append(out.Assignees, assignee.Name)
		}
		out.CustomFields, err = s.exportedCustomFields(ctx, fields, item.CustomFields)
		if err != nil {
			return nil, err
		}
		if item.Reporter != nil {
			out.Reporter = item.Reporter.Name
		}
		out.AcceptanceCriteria = make([]thunderdome.ExportedAcceptanceCriterion, 0, item.AcceptanceTotal)
		if item.AcceptanceTotal > 0 {
			criteria, err := listAcceptance(ctx, s.DB, item.ID)
			if err != nil {
				return nil, err
			}
			for _, c := range criteria {
				out.AcceptanceCriteria = append(out.AcceptanceCriteria, thunderdome.ExportedAcceptanceCriterion{
					Text: c.Text, Given: c.Given, When: c.When, Then: c.Then, Met: c.Met, MetBy: c.MetByName, MetAt: c.MetAt,
				})
			}
		}
	}

	return exported, nil
}

// exportedText is rich text as it leaves the project: without its pictures, and with those mentioned as plain names
func (s *Service) exportedText(html string) string {
	return imageTags.ReplaceAllString(mentionAttributes.ReplaceAllString(s.sanitize(html), ""), "")
}

// exportedCustomFields lists every field with the value the item holds, so that each item has the same columns
func (s *Service) exportedCustomFields(ctx context.Context, fields []*thunderdome.CustomField, values map[string]any,
) ([]thunderdome.ExportedCustomField, error) {
	types := make(map[string]thunderdome.CustomFieldType, len(fields))
	for _, field := range fields {
		types[field.ID] = field.Type
	}
	values, err := resolvePeople(ctx, s.DB, types, values)
	if err != nil {
		return nil, err
	}

	out := make([]thunderdome.ExportedCustomField, 0, len(fields))
	for _, field := range fields {
		text := ""
		if value := customFieldHistoryValue(values[field.ID]); len(value) > 0 {
			names := make([]string, 0, len(value))
			for _, part := range value {
				names = append(names, part.Name)
			}
			text = strings.Join(names, ", ")
		} else if field.Type == thunderdome.CustomFieldCheckbox {
			text = "false"
		}
		out = append(out, thunderdome.ExportedCustomField{Name: field.Name, Type: field.Type, Value: text})
	}

	return out, nil
}
