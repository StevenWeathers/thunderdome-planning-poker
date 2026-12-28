package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem/itemtransfer"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// movingItems reads an item and the sub-items under it, archived ones included, the item first
func movingItems(ctx context.Context, q querier, projectID string, itemID string) ([]*itemtransfer.Item, error) {
	rows, err := q.QueryContext(ctx,
		`WITH RECURSIVE tree AS (
			SELECT i.id, 0 AS depth FROM thunderdome.project_item i WHERE i.project_id = $1 AND i.id = $2
			UNION ALL
			SELECT c.id, t.depth + 1 FROM thunderdome.project_item c JOIN tree t ON c.parent_id = t.id
			WHERE c.project_id = $1
		)
		SELECT i.id, i.rank, i.item_key, COALESCE(i.parent_id::text, ''), t.depth, i.type_id, i.status_id,
			COALESCE(i.priority_id::text, '')
		FROM tree t JOIN thunderdome.project_item i ON i.id = t.id
		ORDER BY t.depth, i.rank, i.id`,
		projectID, itemID,
	)
	if err != nil {
		return nil, fmt.Errorf("list moving items error: %w", err)
	}
	defer rows.Close()

	items := make([]*itemtransfer.Item, 0)
	for rows.Next() {
		m := &itemtransfer.Item{}
		if err := rows.Scan(&m.ID, &m.Rank, &m.Key, &m.ParentID, &m.Depth, &m.TypeID, &m.StatusID,
			&m.PriorityID); err != nil {
			return nil, fmt.Errorf("scan moving item error: %w", err)
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list moving items error: %w", err)
	}
	if len(items) == 0 {
		return nil, thunderdome.ErrItemNotFound
	}

	return items, nil
}

// PreviewItemMove shows what moving an item and its sub-items to another project takes along, and what the target
// project offers in place of the types, statuses and priorities they use
func (s *Service) PreviewItemMove(ctx context.Context, projectID string, itemID string, targetProjectID string,
) (*thunderdome.ItemMovePreview, error) {
	if projectID == targetProjectID {
		return nil, thunderdome.ErrItemMoveInvalid
	}
	items, err := movingItems(ctx, s.DB, projectID, itemID)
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

	return itemtransfer.Preview(items, source, target), nil
}

// makeEntry adds a type, status or priority a move copies to the target's owner
func makeEntry(ctx context.Context, tx *sql.Tx, c chain, kind thunderdome.ItemLookupKind,
	entry *thunderdome.ItemLookup,
) (string, error) {
	t, err := table(kind)
	if err != nil {
		return "", err
	}
	if err := insertLookup(ctx, tx, c, kind, t, entry); err != nil {
		return "", err
	}

	return entry.ID, nil
}

// CopyImage copies an image of a project to another, giving nothing when the source has no such image
func CopyImage(ctx context.Context, tx *sql.Tx, source string, target string, imageID string) (string, error) {
	var copied string
	err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.project_image (project_id, created_by, content_type, size, data, storage,
			storage_key, created_at)
		SELECT $1, created_by, content_type, size, data, storage, storage_key, created_at
		FROM thunderdome.project_image WHERE project_id = $2 AND id = $3
		RETURNING id`,
		target, source, imageID,
	).Scan(&copied)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("copy project image error: %w", err)
	}

	return copied, nil
}

// MoveItemToProject moves an item and its sub-items to another project. They take the next keys of the target, which
// they are ranked last in, and keep their old keys as ways to find them. Their comments, links, attachments, history
// and watchers go with them. A type, status or priority the target doesn't offer under the same key is replaced as the
// mapping says, which may make a copy of it there when allowCreate. Sprint and release are cleared, as are links from feedback posts and the skills of another organization, and people who
// can't open the target are no longer assigned or watching. The item's own parent stays behind.
func (s *Service) MoveItemToProject(ctx context.Context, projectID string, itemID string, userID string,
	targetProjectID string, mapping thunderdome.ItemMoveMapping, allowCreate bool,
) (*thunderdome.Item, error) {
	if projectID == targetProjectID {
		return nil, thunderdome.ErrItemMoveInvalid
	}

	err := s.changeProjects(ctx, []string{projectID, targetProjectID}, func(tx *sql.Tx) error {
		items, err := movingItems(ctx, tx, projectID, itemID)
		if err != nil {
			return err
		}
		ids := make([]string, len(items))
		for i, m := range items {
			ids[i] = m.ID
		}

		if _, err := tx.ExecContext(ctx,
			`SELECT pg_advisory_xact_lock(hashtext('thunderdome.item_lookup'))`,
		); err != nil {
			return fmt.Errorf("lock item lookups error: %w", err)
		}
		source, err := s.projectLookups(ctx, tx, projectID)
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
		// what is made for the move is shared by everything its owner has, not kept by the project
		c = c.withoutProject()

		// what each entry in use becomes
		choices, err := itemtransfer.Plan(items, source, target, mapping, allowCreate)
		if err != nil {
			return err
		}
		becomes := map[thunderdome.ItemLookupKind]map[string]string{
			thunderdome.ItemLookupType:     {},
			thunderdome.ItemLookupStatus:   {},
			thunderdome.ItemLookupPriority: {},
		}
		for _, choice := range choices {
			id := choice.TargetID
			if choice.Create != nil {
				if id, err = makeEntry(ctx, tx, c, choice.Kind, choice.Create); err != nil {
					return err
				}
			}
			becomes[choice.Kind][choice.SourceID] = id
		}
		// made entries are offered too, they are only known now
		target, err = s.projectLookups(ctx, tx, targetProjectID)
		if err != nil {
			return err
		}

		if err := itemtransfer.CheckLevels(items, target.Types, becomes[thunderdome.ItemLookupType]); err != nil {
			return err
		}

		// the first of the moving items has no parent in the target
		stored := make(map[string]itemState, len(items))
		for _, m := range items {
			if stored[m.ID], err = readItemState(ctx, tx, m.ID); err != nil {
				return err
			}
		}

		var targetKey string
		var last int
		if err := tx.QueryRowContext(ctx,
			`UPDATE thunderdome.project SET last_item_number = last_item_number + $2 WHERE id = $1
			RETURNING project_key, last_item_number`,
			targetProjectID, len(items),
		).Scan(&targetKey, &last); err != nil {
			return fmt.Errorf("number moved items error: %w", err)
		}
		first := last - len(items) + 1

		var lastRank string
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(MAX(rank), '') FROM thunderdome.project_item WHERE project_id = $1`, targetProjectID,
		).Scan(&lastRank); err != nil {
			return fmt.Errorf("get last item rank error: %w", err)
		}

		ranks, err := itemtransfer.Ranks(items, lastRank)
		if err != nil {
			return err
		}

		var sourceName, targetName string
		if err := tx.QueryRowContext(ctx,
			`SELECT (SELECT name FROM thunderdome.project WHERE id = $1),
				(SELECT name FROM thunderdome.project WHERE id = $2)`, projectID, targetProjectID,
		).Scan(&sourceName, &targetName); err != nil {
			return fmt.Errorf("get project names error: %w", err)
		}

		images := itemtransfer.NewImages(projectID, targetProjectID, func(imageID string) (string, error) {
			return CopyImage(ctx, tx, projectID, targetProjectID, imageID)
		})
		newKeys := make(map[string]string, len(items))
		for index, m := range items {
			if newKeys[m.ID], err = itemKey(ctx, tx, becomes[thunderdome.ItemLookupType][m.TypeID], targetKey,
				first+index); err != nil {
				return err
			}

			var description string
			if err := tx.QueryRowContext(ctx,
				`SELECT description FROM thunderdome.project_item WHERE id = $1`, m.ID,
			).Scan(&description); err != nil {
				return fmt.Errorf("get moving item description error: %w", err)
			}
			if description, err = images.Rewrite(description); err != nil {
				return err
			}
			if err := movePitchImages(ctx, tx, m.ID, images.Rewrite); err != nil {
				return err
			}

			labels, err := labelsOf(ctx, tx, m.ID)
			if err != nil {
				return err
			}
			if labels, err = managedLabels(ctx, tx, targetProjectID, labels); err != nil {
				return err
			}

			parent := m.ParentID
			if index == 0 {
				parent = ""
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.project_item_former_key (project_id, item_key, item_id) VALUES ($1, $2, $3)
				ON CONFLICT (project_id, item_key) DO UPDATE SET item_id = EXCLUDED.item_id, moved_at = CURRENT_TIMESTAMP`,
				projectID, m.Key, m.ID,
			); err != nil {
				return fmt.Errorf("keep former item key error: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.project_item SET project_id = $2, item_key = $3, rank = $4,
					parent_id = NULLIF($5, '')::uuid, type_id = $6, status_id = $7, priority_id = NULLIF($8, '')::uuid,
					release_id = NULL, sprint_id = NULL, cooldown_sprint_id = NULL, labels = $9::text[], description = $10,
					updated_at = CURRENT_TIMESTAMP
				WHERE id = $1`,
				m.ID, targetProjectID, newKeys[m.ID], ranks[m.ID], parent, becomes[thunderdome.ItemLookupType][m.TypeID],
				becomes[thunderdome.ItemLookupStatus][m.StatusID], becomes[thunderdome.ItemLookupPriority][m.PriorityID],
				labels, description,
			); err != nil {
				return fmt.Errorf("move item error: %w", err)
			}
		}

		if err := moveComments(ctx, tx, ids, projectID, images); err != nil {
			return err
		}
		for _, table := range []string{"project_item_attachment", "project_item_web_link", "project_item_worklog",
			"project_item_checklist_entry", "project_item_acceptance_criterion"} {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.`+table+` SET project_id = $1 WHERE item_id = ANY($2::text[]::uuid[])`,
				targetProjectID, ids,
			); err != nil {
				return fmt.Errorf("move %s error: %w", table, err)
			}
		}

		// test cases belong to the project left behind
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.test_case_item WHERE item_id = ANY($1::text[]::uuid[])`, ids,
		); err != nil {
			return fmt.Errorf("unlink test cases error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.test_result_bug WHERE item_id = ANY($1::text[]::uuid[])`, ids,
		); err != nil {
			return fmt.Errorf("unlink test bugs error: %w", err)
		}

		// a feedback portal belongs to the project left behind, whose posts keep the status they had
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.feedback_post SET item_id = NULL, updated_at = NOW()
			WHERE item_id = ANY($1::text[]::uuid[])`, ids,
		); err != nil {
			return fmt.Errorf("unlink feedback posts error: %w", err)
		}

		// skills belong to an organization, so those of another are left behind
		if err := dropForeignSkills(ctx, tx, c.organizationID, ids); err != nil {
			return err
		}

		// those who can't open the target neither work on the items nor follow them
		members, err := assignableUsers(ctx, tx, targetProjectID, nil)
		if err != nil {
			return err
		}
		memberIDs := make([]string, len(members))
		for i, member := range members {
			memberIDs[i] = member.ID
		}
		for _, table := range []string{"project_item_assignee", "project_item_watcher"} {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.`+table+` WHERE item_id = ANY($1::text[]::uuid[])
					AND NOT (user_id = ANY($2::text[]::uuid[]))`,
				ids, memberIDs,
			); err != nil {
				return fmt.Errorf("remove people from moved items error: %w", err)
			}
		}

		for _, m := range items {
			if err := recordChanges(ctx, tx, m.ID, userID, stored[m.ID]); err != nil {
				return err
			}
			if err := addHistory(ctx, tx, m.ID, userID, thunderdome.ItemHistoryProject,
				[]thunderdome.ItemHistoryValue{{ID: projectID, Name: sourceName, Key: m.Key}},
				[]thunderdome.ItemHistoryValue{{ID: targetProjectID, Name: targetName, Key: newKeys[m.ID]}},
			); err != nil {
				return err
			}
		}

		from, err := projectChain(ctx, tx, projectID)
		if err != nil {
			return err
		}
		if from.organizationID != c.organizationID {
			return forgetSkillHistory(ctx, tx, ids)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	s.pruneAfterChange(ctx, projectID)

	return s.GetItem(ctx, targetProjectID, itemID)
}

// labelsOf reads an item's labels
func labelsOf(ctx context.Context, tx *sql.Tx, itemID string) ([]string, error) {
	labels := make([]string, 0)
	rows, err := tx.QueryContext(ctx,
		`SELECT label FROM thunderdome.project_item i, unnest(i.labels) WITH ORDINALITY AS l(label, n)
		WHERE i.id = $1 ORDER BY n`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item labels error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var label string
		if err := rows.Scan(&label); err != nil {
			return nil, fmt.Errorf("scan item label error: %w", err)
		}
		labels = append(labels, label)
	}

	return labels, rows.Err()
}

// moveComments points the images in the items' comments to the target project
func moveComments(ctx context.Context, tx *sql.Tx, itemIDs []string, sourceProjectID string,
	images *itemtransfer.Images,
) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, content FROM thunderdome.project_item_comment
		WHERE item_id = ANY($1::text[]::uuid[]) AND strpos(content, $2) > 0`,
		itemIDs, "/api/projects/"+sourceProjectID+"/images/",
	)
	if err != nil {
		return fmt.Errorf("list moving comments error: %w", err)
	}
	type comment struct{ id, content string }
	var comments []comment
	for rows.Next() {
		var c comment
		if err := rows.Scan(&c.id, &c.content); err != nil {
			rows.Close()
			return fmt.Errorf("scan moving comment error: %w", err)
		}
		comments = append(comments, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list moving comments error: %w", err)
	}

	for _, c := range comments {
		content, err := images.Rewrite(c.content)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_comment SET content = $2 WHERE id = $1`, c.id, content,
		); err != nil {
			return fmt.Errorf("move comment images error: %w", err)
		}
	}

	return nil
}

// GetItemLocation finds where an item is now, when the viewer can open the project holding it
func (s *Service) GetItemLocation(ctx context.Context, viewer thunderdome.ItemViewer, itemID string,
) (*thunderdome.ItemLocation, error) {
	return s.findLocation(ctx, viewer, `i.id = $1`, itemID)
}

// FindItemByKey finds the item a project's key leads to, now or before the item was moved to another project
func (s *Service) FindItemByKey(ctx context.Context, viewer thunderdome.ItemViewer, projectID string, key string,
) (*thunderdome.ItemLocation, error) {
	return s.findLocation(ctx, viewer,
		`(i.project_id = $1 AND upper(i.item_key) = upper($2)) OR i.id = (
			SELECT f.item_id FROM thunderdome.project_item_former_key f
			WHERE f.project_id = $1 AND upper(f.item_key) = upper($2))`,
		projectID, key)
}

func (s *Service) findLocation(ctx context.Context, viewer thunderdome.ItemViewer, condition string, args ...any,
) (*thunderdome.ItemLocation, error) {
	location := &thunderdome.ItemLocation{}
	err := s.DB.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT i.project_id, i.id, i.item_key FROM thunderdome.project_item i
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE (%s) AND %s LIMIT 1`, condition, project.OpenTo(fmt.Sprintf("$%d", len(args)+1))),
		append(args, viewerParam(viewer))...,
	).Scan(&location.ProjectID, &location.ItemID, &location.ItemKey)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find item location error: %w", err)
	}

	return location, nil
}
