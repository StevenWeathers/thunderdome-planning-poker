package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ChangeItems makes the same changes to several of a project's items at once: all of them, or none when any can't be
// made. Each item follows the rules of changing it alone.
func (s *Service) ChangeItems(ctx context.Context, projectID string, itemIDs []string,
	change thunderdome.ItemBulkChange,
) error {
	addLabels, err := thunderdome.NormalizeItemLabels(change.AddLabels)
	if err != nil {
		return err
	}
	change.AddLabels = addLabels

	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if change.Edits() {
			// checked once for all the items, and before any is changed
			customFields, err := s.normalizeCustomFields(ctx, tx, projectID, "", change.CustomFields)
			if err != nil {
				return err
			}
			var fields []*thunderdome.CustomField
			if len(customFields) > 0 {
				if fields, err = s.projectCustomFields(ctx, tx, projectID); err != nil {
					return err
				}
			}
			for _, itemID := range itemIDs {
				if err := s.editItem(ctx, tx, projectID, itemID, change, customFields, fields); err != nil {
					return err
				}
			}
		}
		if !change.Archive {
			return nil
		}
		// after every edit, as archiving an item takes those under it along and they could not be edited after that
		for _, itemID := range itemIDs {
			if err := archiveItem(ctx, tx, projectID, itemID, change.ActorID); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}
	s.pruneAfterChange(ctx, projectID)

	return nil
}

// editItem applies the field changes of a bulk change to one active item, leaving one they don't differ from untouched
func (s *Service) editItem(ctx context.Context, tx *sql.Tx, projectID string, itemID string,
	change thunderdome.ItemBulkChange, customFields map[string]any, fields []*thunderdome.CustomField,
) error {
	if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
		return err
	}
	input, err := storedInput(ctx, tx, projectID, itemID)
	if err != nil {
		return err
	}
	var releaseID, sprintID, cooldownID string
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(release_id::text, ''), COALESCE(sprint_id::text, ''), COALESCE(cooldown_sprint_id::text, '')
		FROM thunderdome.project_item WHERE id = $1`,
		itemID,
	).Scan(&releaseID, &sprintID, &cooldownID); err != nil {
		return fmt.Errorf("get item to change error: %w", err)
	}

	before := input
	before.Labels, before.AssigneeIDs = slices.Clone(input.Labels), slices.Clone(input.AssigneeIDs)
	description := input.Description

	patch := thunderdome.ItemPatch{
		StatusID: change.StatusID, ReleaseID: change.ReleaseID, SprintID: change.SprintID,
		CooldownSprintID: change.CooldownSprintID, TypeID: change.TypeID,
		PriorityID: change.PriorityID, ParentID: change.ParentID, StartDate: change.StartDate, EndDate: change.EndDate,
		OriginalEstimateHours: change.OriginalEstimateHours,
		TechDebt:              change.TechDebt, DebtImpact: change.DebtImpact, DebtEffort: change.DebtEffort,
		ActorID: change.ActorID, ActorIsAdmin: change.ActorIsAdmin, ActorIsProjectAdmin: change.ActorIsProjectAdmin,
	}
	if change.AssigneeIDs != nil {
		// each item gets its own copy, as saving sorts them
		assignees := slices.Clone(*change.AssigneeIDs)
		patch.AssigneeIDs = &assignees
	}
	patch.Apply(&input)

	input.Labels = slices.DeleteFunc(input.Labels, func(label string) bool {
		return slices.ContainsFunc(change.RemoveLabels, func(removed string) bool {
			return strings.EqualFold(label, strings.Join(strings.Fields(removed), " "))
		})
	})
	input.Labels = append(input.Labels, change.AddLabels...)
	if err := input.Normalize(); err != nil {
		return err
	}
	slices.Sort(before.AssigneeIDs)

	unchanged := input.StatusID == before.StatusID && slices.Equal(input.Labels, before.Labels) &&
		slices.Equal(input.AssigneeIDs, before.AssigneeIDs) && input.TypeID == before.TypeID &&
		input.PriorityID == before.PriorityID && input.ParentID == before.ParentID &&
		input.StartDate == before.StartDate && input.EndDate == before.EndDate &&
		input.OriginalEstimateHours == before.OriginalEstimateHours &&
		input.TechDebt == before.TechDebt && input.DebtImpact == before.DebtImpact && input.DebtEffort == before.DebtEffort &&
		(change.ReleaseID == nil || *change.ReleaseID == releaseID) &&
		(change.SprintID == nil || *change.SprintID == sprintID) &&
		(change.CooldownSprintID == nil || *change.CooldownSprintID == cooldownID)
	// first, so that a status the workflow lets an item enter once its fields are filled in can be given with them. A
	// field that items of the type don't have is left out, so that a mixed selection can still be changed.
	if values := customFieldsOfType(fields, input.TypeID, customFields); len(values) > 0 {
		if _, err := writeCustomFields(ctx, tx, itemID, change.ActorID, values); err != nil {
			return err
		}
	}
	if unchanged {
		return nil
	}

	return s.updateItem(ctx, tx, projectID, itemID, input, description)
}

// customFieldsOfType gives the values for the fields that items of the type have
func customFieldsOfType(fields []*thunderdome.CustomField, typeID string, values map[string]any) map[string]any {
	kept := make(map[string]any, len(values))
	for _, field := range fields {
		if value, ok := values[field.ID]; ok && field.AppliesTo(typeID) {
			kept[field.ID] = value
		}
	}

	return kept
}
