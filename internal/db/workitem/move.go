package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// movingItem is an item going to another project, with what it uses there
type movingItem struct {
	id, rank, key                string
	parentID                     string
	depth                        int
	typeID, statusID, priorityID string
}

// movingItems reads an item and the sub-items under it, archived ones included, the item first
func movingItems(ctx context.Context, q querier, projectID string, itemID string) ([]*movingItem, error) {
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

	items := make([]*movingItem, 0)
	for rows.Next() {
		m := &movingItem{}
		if err := rows.Scan(&m.id, &m.rank, &m.key, &m.parentID, &m.depth, &m.typeID, &m.statusID,
			&m.priorityID); err != nil {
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

// usedLookups lists the entries of a kind the items use, with how many do
func usedLookups(entries []*thunderdome.ItemLookup, items []*movingItem, kind thunderdome.ItemLookupKind,
	target []*thunderdome.ItemLookup,
) []*thunderdome.ItemMoveLookup {
	counts := make(map[string]int)
	order := make([]string, 0)
	for _, m := range items {
		id := m.typeID
		switch kind {
		case thunderdome.ItemLookupStatus:
			id = m.statusID
		case thunderdome.ItemLookupPriority:
			id = m.priorityID
		}
		if id == "" {
			continue
		}
		if counts[id] == 0 {
			order = append(order, id)
		}
		counts[id]++
	}

	used := make([]*thunderdome.ItemMoveLookup, 0, len(order))
	for _, id := range order {
		entry := findEntry(entries, id)
		if entry == nil {
			continue
		}
		used = append(used, &thunderdome.ItemMoveLookup{
			ItemLookup: *entry, Count: counts[id], SuggestedID: suggestedMatch(entry, target),
		})
	}

	return used
}

// suggestedMatch finds the entry of the target offered under the same key, as the item would be kept
func suggestedMatch(entry *thunderdome.ItemLookup, target []*thunderdome.ItemLookup) string {
	index := slices.IndexFunc(target, func(e *thunderdome.ItemLookup) bool {
		return !e.Hidden && e.Key == entry.Key && e.HierarchyLevel == entry.HierarchyLevel
	})
	if index < 0 {
		return ""
	}

	return target[index].ID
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

	return &thunderdome.ItemMovePreview{
		Count:      len(items),
		Types:      usedLookups(source.Types, items, thunderdome.ItemLookupType, target.Types),
		Statuses:   usedLookups(source.Statuses, items, thunderdome.ItemLookupStatus, target.Statuses),
		Priorities: usedLookups(source.Priorities, items, thunderdome.ItemLookupPriority, target.Priorities),
		Target:     *target,
	}, nil
}

// choose decides which entry of the target an entry of the source becomes. Without a choice that is the one under the
// same key, and a priority may become none. Entries are made in the target only when created allows.
func choose(ctx context.Context, tx *sql.Tx, c chain, kind thunderdome.ItemLookupKind, source *thunderdome.ItemLookup,
	choices map[string]thunderdome.ItemMoveChoice, target []*thunderdome.ItemLookup, allowCreate bool,
) (string, error) {
	choice, chosen := choices[source.ID]
	if !chosen {
		if match := suggestedMatch(source, target); match != "" {
			return match, nil
		}
		if kind == thunderdome.ItemLookupPriority {
			return "", nil
		}

		return "", thunderdome.ErrItemMoveMappingRequired
	}

	if choice.Create {
		// a type is only made at the standard level
		if !allowCreate || (kind == thunderdome.ItemLookupType && source.HierarchyLevel != thunderdome.ItemLevelStandard) {
			return "", thunderdome.ErrItemMoveInvalid
		}
		t, err := table(kind)
		if err != nil {
			return "", err
		}
		entry := &thunderdome.ItemLookup{
			Name: source.Name, Description: source.Description, Color: source.Color, SortOrder: source.SortOrder,
			Category: source.Category, NotDelivered: source.NotDelivered,
		}
		if err := thunderdome.NormalizeItemLookup(entry); err != nil {
			return "", err
		}
		if err := insertLookup(ctx, tx, c, kind, t, entry); err != nil {
			return "", err
		}

		return entry.ID, nil
	}

	if choice.ID == "" {
		if kind == thunderdome.ItemLookupPriority {
			return "", nil
		}

		return "", thunderdome.ErrItemMoveInvalid
	}
	entry := findEntry(target, choice.ID)
	if entry == nil || entry.Hidden {
		return "", thunderdome.ErrItemMoveInvalid
	}

	return entry.ID, nil
}

// imagePath matches the address of a project's image in rich text, capturing the image's ID
func imagePath(projectID string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)/api/projects/` + regexp.QuoteMeta(projectID) + `/images/` +
		`([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)
}

// imageCopier makes copies of a project's images in another, once for each image
type imageCopier struct {
	tx             *sql.Tx
	source, target string
	pattern        *regexp.Regexp
	copies         map[string]string
}

// rewrite points the images in rich text to copies in the target project. Images stay where they are for the items
// that don't move.
func (c *imageCopier) rewrite(ctx context.Context, text string) (string, error) {
	var failure error
	rewritten := c.pattern.ReplaceAllStringFunc(text, func(match string) string {
		id := strings.ToLower(c.pattern.FindStringSubmatch(match)[1])
		copied, done := c.copies[id]
		if !done {
			err := c.tx.QueryRowContext(ctx,
				`INSERT INTO thunderdome.project_image (project_id, created_by, content_type, size, data, storage,
					storage_key, created_at)
				SELECT $1, created_by, content_type, size, data, storage, storage_key, created_at
				FROM thunderdome.project_image WHERE project_id = $2 AND id = $3
				RETURNING id`,
				c.target, c.source, id,
			).Scan(&copied)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				failure = fmt.Errorf("copy project image error: %w", err)
				return match
			}
			c.copies[id] = copied
		}
		if copied == "" {
			return match
		}

		return "/api/projects/" + c.target + "/images/" + copied
	})

	return rewritten, failure
}

// MoveItemToProject moves an item and its sub-items to another project. They take the next keys of the target, which
// they are ranked last in, and keep their old keys as ways to find them. Their comments, links, attachments, history
// and watchers go with them. A type, status or priority the target doesn't offer under the same key is replaced as the
// mapping says, which may make a copy of it there when allowCreate. Sprint and release are cleared, as are the skills of another organization, and people who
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
			ids[i] = m.id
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
		becomes := make(map[thunderdome.ItemLookupKind]map[string]string)
		for kind, set := range map[thunderdome.ItemLookupKind]struct {
			from, to []*thunderdome.ItemLookup
			choices  map[string]thunderdome.ItemMoveChoice
		}{
			thunderdome.ItemLookupType:     {source.Types, target.Types, mapping.Types},
			thunderdome.ItemLookupStatus:   {source.Statuses, target.Statuses, mapping.Statuses},
			thunderdome.ItemLookupPriority: {source.Priorities, target.Priorities, mapping.Priorities},
		} {
			becomes[kind] = make(map[string]string)
			for _, used := range usedLookups(set.from, items, kind, set.to) {
				id, err := choose(ctx, tx, c, kind, &used.ItemLookup, set.choices, set.to, allowCreate)
				if err != nil {
					return err
				}
				becomes[kind][used.ID] = id
			}
		}
		// made entries are offered too, they are only known now
		target, err = s.projectLookups(ctx, tx, targetProjectID)
		if err != nil {
			return err
		}

		// sub-items keep sitting one level under their parent
		levels := make(map[string]int, len(items))
		for _, m := range items {
			entry := findEntry(target.Types, becomes[thunderdome.ItemLookupType][m.typeID])
			if entry == nil {
				return thunderdome.ErrItemMoveInvalid
			}
			levels[m.id] = entry.HierarchyLevel
		}
		for _, m := range items[1:] {
			if levels[m.id] != levels[m.parentID]+1 {
				return thunderdome.ErrItemMoveInvalid
			}
		}

		// the first of the moving items has no parent in the target
		stored := make(map[string]itemState, len(items))
		for _, m := range items {
			if stored[m.id], err = readItemState(ctx, tx, m.id); err != nil {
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

		// they keep the order they had among themselves
		byRank := slices.Clone(items)
		slices.SortFunc(byRank, func(a *movingItem, b *movingItem) int { return strings.Compare(a.rank, b.rank) })
		ranks := make(map[string]string, len(items))
		for _, m := range byRank {
			if lastRank, err = fracdex.KeyBetween(lastRank, ""); err != nil {
				return fmt.Errorf("rank moved item error: %w", err)
			}
			ranks[m.id] = lastRank
		}

		var sourceName, targetName string
		if err := tx.QueryRowContext(ctx,
			`SELECT (SELECT name FROM thunderdome.project WHERE id = $1),
				(SELECT name FROM thunderdome.project WHERE id = $2)`, projectID, targetProjectID,
		).Scan(&sourceName, &targetName); err != nil {
			return fmt.Errorf("get project names error: %w", err)
		}

		images := &imageCopier{
			tx: tx, source: projectID, target: targetProjectID, pattern: imagePath(projectID),
			copies: make(map[string]string),
		}
		newKeys := make(map[string]string, len(items))
		for index, m := range items {
			if newKeys[m.id], err = itemKey(ctx, tx, becomes[thunderdome.ItemLookupType][m.typeID], targetKey,
				first+index); err != nil {
				return err
			}

			var description string
			if err := tx.QueryRowContext(ctx,
				`SELECT description FROM thunderdome.project_item WHERE id = $1`, m.id,
			).Scan(&description); err != nil {
				return fmt.Errorf("get moving item description error: %w", err)
			}
			if description, err = images.rewrite(ctx, description); err != nil {
				return err
			}

			labels, err := labelsOf(ctx, tx, m.id)
			if err != nil {
				return err
			}
			if labels, err = managedLabels(ctx, tx, targetProjectID, labels); err != nil {
				return err
			}

			parent := m.parentID
			if index == 0 {
				parent = ""
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.project_item_former_key (project_id, item_key, item_id) VALUES ($1, $2, $3)
				ON CONFLICT (project_id, item_key) DO UPDATE SET item_id = EXCLUDED.item_id, moved_at = CURRENT_TIMESTAMP`,
				projectID, m.key, m.id,
			); err != nil {
				return fmt.Errorf("keep former item key error: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.project_item SET project_id = $2, item_key = $3, rank = $4,
					parent_id = NULLIF($5, '')::uuid, type_id = $6, status_id = $7, priority_id = NULLIF($8, '')::uuid,
					release_id = NULL, sprint_id = NULL, labels = $9::text[], description = $10,
					updated_at = CURRENT_TIMESTAMP
				WHERE id = $1`,
				m.id, targetProjectID, newKeys[m.id], ranks[m.id], parent, becomes[thunderdome.ItemLookupType][m.typeID],
				becomes[thunderdome.ItemLookupStatus][m.statusID], becomes[thunderdome.ItemLookupPriority][m.priorityID],
				labels, description,
			); err != nil {
				return fmt.Errorf("move item error: %w", err)
			}
		}

		if err := moveComments(ctx, tx, ids, images); err != nil {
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
			if err := recordChanges(ctx, tx, m.id, userID, stored[m.id]); err != nil {
				return err
			}
			if err := addHistory(ctx, tx, m.id, userID, thunderdome.ItemHistoryProject,
				[]thunderdome.ItemHistoryValue{{ID: projectID, Name: sourceName, Key: m.key}},
				[]thunderdome.ItemHistoryValue{{ID: targetProjectID, Name: targetName, Key: newKeys[m.id]}},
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
func moveComments(ctx context.Context, tx *sql.Tx, itemIDs []string, images *imageCopier) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, content FROM thunderdome.project_item_comment
		WHERE item_id = ANY($1::text[]::uuid[]) AND strpos(content, $2) > 0`,
		itemIDs, "/api/projects/"+images.source+"/images/",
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
		content, err := images.rewrite(ctx, c.content)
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
