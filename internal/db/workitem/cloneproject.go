package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem/itemtransfer"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// cloningItem reads the item alone, without the status it has, as a clone takes the target's first
func cloningItem(ctx context.Context, q querier, projectID string, itemID string) ([]*itemtransfer.Item, error) {
	items, err := movingItems(ctx, q, projectID, itemID)
	if err != nil {
		return nil, err
	}
	items = items[:1]
	items[0].StatusID, items[0].ParentID = "", ""

	return items, nil
}

// PreviewItemClone shows what the target project offers in place of the type and priority of an item cloned into it,
// and who and what the clone would be without
func (s *Service) PreviewItemClone(ctx context.Context, projectID string, itemID string, targetProjectID string,
) (*thunderdome.ItemMovePreview, error) {
	if projectID == targetProjectID {
		return nil, thunderdome.ErrItemMoveInvalid
	}
	items, err := cloningItem(ctx, s.DB, projectID, itemID)
	if err != nil {
		return nil, err
	}
	source, err := s.projectLookups(ctx, s.DB, projectID)
	if err != nil {
		return nil, err
	}
	target, err := s.projectLookups(ctx, s.DB, targetProjectID)
	if err != nil {
		return nil, err
	}
	preview := itemtransfer.Preview(items, source, target)

	preview.DroppedAssignees, err = names(ctx, s.DB,
		`SELECT u.name FROM thunderdome.project_item_assignee a JOIN thunderdome.users u ON u.id = a.user_id
		WHERE a.item_id = $1 ORDER BY u.name, u.id`, itemID)
	if err != nil {
		return nil, err
	}
	members, err := assignableUsers(ctx, s.DB, targetProjectID, nil)
	if err != nil {
		return nil, err
	}
	for _, member := range members {
		preview.DroppedAssignees = without(preview.DroppedAssignees, member.Name)
	}

	organizationID, err := skillOrganization(ctx, s.DB, targetProjectID)
	if err != nil {
		return nil, err
	}
	preview.DroppedSkills, err = names(ctx, s.DB,
		`SELECT s.name FROM thunderdome.project_item_skill k
		JOIN thunderdome.organization_skill s ON s.id = k.skill_id
		WHERE k.item_id = $1 AND NOT (s.organization_id IS NOT DISTINCT FROM NULLIF($2, '')::uuid AND `+db.SkillOffered+`)
		ORDER BY s.name`, itemID, organizationID)
	if err != nil {
		return nil, err
	}

	return preview, nil
}

// without takes one of the names that is the one given out of the list
func without(list []string, name string) []string {
	for i, entry := range list {
		if entry == name {
			return append(list[:i], list[i+1:]...)
		}
	}

	return list
}

func names(ctx context.Context, q querier, query string, args ...any) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list names error: %w", err)
	}
	defer rows.Close()

	list := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan name error: %w", err)
		}
		list = append(list, name)
	}

	return list, rows.Err()
}

// CloneItemToProject clones an item into another project, as CloneItem does within one, but without the parent, which
// stays behind. Its type and priority become what the mapping says, which may make a copy of one in the target's owner
// when allowCreate. Labels are matched by name, being made when the target lacks them, images are copied, and those who
// can't open the target and skills of another organization are left off.
func (s *Service) CloneItemToProject(ctx context.Context, projectID string, itemID string, userID string,
	title string, targetProjectID string, mapping thunderdome.ItemMoveMapping, allowCreate bool,
) (*thunderdome.Item, error) {
	if projectID == targetProjectID {
		return nil, thunderdome.ErrItemMoveInvalid
	}
	source, err := s.GetItem(ctx, projectID, itemID)
	if err != nil {
		return nil, err
	}
	input, err := itemtransfer.CloneInput(source, userID, title)
	if err != nil {
		return nil, err
	}

	var cloneID string
	err = s.changeItems(ctx, targetProjectID, func(tx *sql.Tx) error {
		items, err := cloningItem(ctx, tx, projectID, itemID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`SELECT pg_advisory_xact_lock(hashtext('thunderdome.item_lookup'))`,
		); err != nil {
			return fmt.Errorf("lock item lookups error: %w", err)
		}
		from, err := s.projectLookups(ctx, tx, projectID)
		if err != nil {
			return err
		}
		target, err := s.projectLookups(ctx, tx, targetProjectID)
		if err != nil {
			return err
		}
		c, err := projectChain(ctx, tx, targetProjectID)
		if err != nil {
			return err
		}
		choices, err := itemtransfer.Plan(items, from, target, mapping, allowCreate)
		if err != nil {
			return err
		}
		input.ParentID, input.PriorityID = "", ""
		for _, choice := range choices {
			id := choice.TargetID
			if choice.Create != nil {
				if id, err = makeEntry(ctx, tx, c.withoutProject(), choice.Kind, choice.Create); err != nil {
					return err
				}
			}
			switch choice.Kind {
			case thunderdome.ItemLookupType:
				input.TypeID = id
			case thunderdome.ItemLookupPriority:
				input.PriorityID = id
			}
		}

		members, err := assignableUsers(ctx, tx, targetProjectID, input.AssigneeIDs)
		if err != nil {
			return err
		}
		input.AssigneeIDs = make([]string, len(members))
		for i, member := range members {
			input.AssigneeIDs[i] = member.ID
		}

		images := itemtransfer.NewImages(projectID, targetProjectID, func(imageID string) (string, error) {
			return copyImage(ctx, tx, projectID, targetProjectID, imageID)
		})
		if input.Description, err = images.Rewrite(input.Description); err != nil {
			return err
		}
		if cloneID, err = s.createItem(ctx, tx, targetProjectID, userID, input); err != nil {
			return err
		}

		return copyContents(ctx, tx, projectID, targetProjectID, source, cloneID, images.Rewrite)
	})
	if err != nil {
		return nil, err
	}

	return s.GetItem(ctx, targetProjectID, cloneID)
}

// copyContents gives a clone in another project what of the original is kept apart from the item itself
func copyContents(ctx context.Context, tx *sql.Tx, projectID string, targetProjectID string, source *thunderdome.Item,
	cloneID string, rewrite func(string) (string, error),
) error {
	if source.Pitch != nil {
		var pitch bool
		if err := tx.QueryRowContext(ctx,
			`SELECT t.is_pitch FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id
			WHERE i.id = $1`, cloneID,
		).Scan(&pitch); err != nil {
			return fmt.Errorf("get clone item type error: %w", err)
		}
		if pitch {
			if err := copyPitch(ctx, tx, source.ID, cloneID); err != nil {
				return err
			}
			if err := movePitchImages(ctx, tx, cloneID, rewrite); err != nil {
				return err
			}
		}
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET nice_to_have = $2 WHERE id = $1`, cloneID, source.NiceToHave,
	); err != nil {
		return fmt.Errorf("copy item nice to have error: %w", err)
	}
	if err := copyItemSkills(ctx, tx, targetProjectID, source.ID, cloneID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_checklist_entry (project_id, item_id, text, position)
		SELECT $1, $3, text, position FROM thunderdome.project_item_checklist_entry
		WHERE item_id = $2 AND project_id = $4`, targetProjectID, source.ID, cloneID, projectID,
	); err != nil {
		return fmt.Errorf("copy item checklist error: %w", err)
	}
	if err := syncChecklistCounts(ctx, tx, cloneID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_acceptance_criterion (project_id, item_id, text, given, when_text, then_text, position)
		SELECT $1, $3, text, given, when_text, then_text, position FROM thunderdome.project_item_acceptance_criterion
		WHERE item_id = $2 AND project_id = $4`, targetProjectID, source.ID, cloneID, projectID,
	); err != nil {
		return fmt.Errorf("copy item criteria error: %w", err)
	}

	return syncAcceptanceCounts(ctx, tx, cloneID)
}
