package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// How links are stored: from a source item to a target
const (
	linkBlocks     = "blocks"
	linkDuplicates = "duplicates"
	linkRelates    = "relates"
	linkSatisfies  = "satisfies"
	linkVerifies   = "verifies"
	linkDerives    = "derives"
)

// relationLink is how a relation is stored, inverse when the item it is read from is the target
func relationLink(relation string) (linkType string, inverse bool, err error) {
	switch relation {
	case thunderdome.ItemRelationBlocks:
		return linkBlocks, false, nil
	case thunderdome.ItemRelationBlockedBy:
		return linkBlocks, true, nil
	case thunderdome.ItemRelationDuplicates:
		return linkDuplicates, false, nil
	case thunderdome.ItemRelationDuplicatedBy:
		return linkDuplicates, true, nil
	case thunderdome.ItemRelationRelatesTo:
		return linkRelates, false, nil
	case thunderdome.ItemRelationSatisfies:
		return linkSatisfies, false, nil
	case thunderdome.ItemRelationSatisfiedBy:
		return linkSatisfies, true, nil
	case thunderdome.ItemRelationVerifies:
		return linkVerifies, false, nil
	case thunderdome.ItemRelationVerifiedBy:
		return linkVerifies, true, nil
	case thunderdome.ItemRelationDerivedFrom:
		return linkDerives, false, nil
	case thunderdome.ItemRelationParentOf:
		return linkDerives, true, nil
	}

	return "", false, thunderdome.ErrItemRelationInvalid
}

// linkRelation is how a stored link reads from its source, or from its target when inverse
func linkRelation(linkType string, inverse bool) string {
	switch {
	case linkType == linkBlocks && inverse:
		return thunderdome.ItemRelationBlockedBy
	case linkType == linkBlocks:
		return thunderdome.ItemRelationBlocks
	case linkType == linkDuplicates && inverse:
		return thunderdome.ItemRelationDuplicatedBy
	case linkType == linkDuplicates:
		return thunderdome.ItemRelationDuplicates
	case linkType == linkSatisfies && inverse:
		return thunderdome.ItemRelationSatisfiedBy
	case linkType == linkSatisfies:
		return thunderdome.ItemRelationSatisfies
	case linkType == linkVerifies && inverse:
		return thunderdome.ItemRelationVerifiedBy
	case linkType == linkVerifies:
		return thunderdome.ItemRelationVerifies
	case linkType == linkDerives && inverse:
		return thunderdome.ItemRelationParentOf
	case linkType == linkDerives:
		return thunderdome.ItemRelationDerivedFrom
	}

	return thunderdome.ItemRelationRelatesTo
}

// viewerParam is what the project access rules take for the viewer, a global admin sees everything
func viewerParam(viewer thunderdome.ItemViewer) string {
	if viewer.IsAdmin {
		return ""
	}

	return viewer.UserID
}

// linkedColumns and linkedTables describe an item i at the other end of a link, in whichever project
const linkedColumns = `i.id, i.project_id, project.name, i.item_key, i.title, s.name, s.status_key,
	s.organization_id IS NULL AND s.team_id IS NULL, COALESCE(s.color::text, ''), s.category, s.not_delivered, i.archived_at IS NOT NULL`

const linkedTables = `JOIN thunderdome.project ON project.id = i.project_id
	JOIN thunderdome.item_status s ON s.id = i.status_id`

func scanLinked(row interface{ Scan(dest ...any) error }, item *thunderdome.LinkedItem, extra ...any) error {
	return row.Scan(append([]any{
		&item.ID, &item.ProjectID, &item.ProjectName, &item.ItemKey, &item.Title, &item.Status.Name,
		&item.Status.Key, &item.Status.IsGlobal, &item.Status.Color, &item.Status.Category,
		&item.Status.NotDelivered, &item.Archived,
	}, extra...)...)
}

// ListItemRelations gets an item's links. Of an item in a project the viewer can't open only the key is given.
func (s *Service) ListItemRelations(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.ItemRelation, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+linkedColumns+`, l.id, l.link_type, l.target_item_id = $1, `+project.VisibleTo("$2")+`
		FROM thunderdome.project_item_link l
		JOIN thunderdome.project_item i
			ON i.id = CASE WHEN l.source_item_id = $1 THEN l.target_item_id ELSE l.source_item_id END
		`+linkedTables+`
		WHERE l.source_item_id = $1 OR l.target_item_id = $1
		ORDER BY l.created_at, l.id`,
		itemID, viewerParam(viewer),
	)
	if err != nil {
		return nil, fmt.Errorf("list item links error: %w", err)
	}
	defer rows.Close()

	relations := make([]*thunderdome.ItemRelation, 0)
	for rows.Next() {
		relation := &thunderdome.ItemRelation{}
		var linkType string
		var inverse, open bool
		if err := scanLinked(rows, &relation.Item, &relation.ID, &linkType, &inverse, &open); err != nil {
			return nil, fmt.Errorf("scan item link error: %w", err)
		}
		if !open {
			relation.Item = thunderdome.LinkedItem{ItemKey: relation.Item.ItemKey, Restricted: true}
		}
		relation.Relation = linkRelation(linkType, inverse)
		relations = append(relations, relation)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item links error: %w", err)
	}

	return relations, nil
}

// SearchItemRelationCandidates finds active items, in any project the viewer can open, that the item is not linked to
// yet. Those of its own project come first.
func (s *Service) SearchItemRelationCandidates(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer, search string,
) ([]*thunderdome.LinkedItem, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+linkedColumns+`
		FROM thunderdome.project_item i
		`+linkedTables+`
		WHERE i.archived_at IS NULL AND i.id <> $1
			AND (strpos(lower(i.title), lower($3)) > 0 OR strpos(lower(i.item_key), lower($3)) > 0
				OR strpos(lower(COALESCE(i.external_reference_id, '')), lower($3)) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_link l
				WHERE (l.source_item_id = $1 AND l.target_item_id = i.id)
					OR (l.source_item_id = i.id AND l.target_item_id = $1))
			AND `+project.OpenTo("$2")+` AND `+project.Active+`
		ORDER BY lower(i.item_key) = lower($3) DESC,
			COALESCE(lower(i.external_reference_id) = lower($3), FALSE) DESC, i.project_id = $4 DESC, i.updated_at DESC, i.id
		LIMIT $5`,
		itemID, viewerParam(viewer), search, projectID, thunderdome.ItemRelationSearchLimit,
	)
	if err != nil {
		return nil, fmt.Errorf("search items to link error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.LinkedItem, 0)
	for rows.Next() {
		item := &thunderdome.LinkedItem{}
		if err := scanLinked(rows, item); err != nil {
			return nil, fmt.Errorf("scan item to link error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("search items to link error: %w", err)
	}

	return items, nil
}

// linkEnd is one of the two items of a link
type linkEnd struct {
	id, projectID, key string
}

// visibleEnd finds an item in a project the viewer can open
func (s *Service) visibleEnd(ctx context.Context, itemID string, viewer thunderdome.ItemViewer) (linkEnd, error) {
	end := linkEnd{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT i.id, i.project_id, i.item_key FROM thunderdome.project_item i
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE i.id = $1 AND `+project.VisibleTo("$2"),
		itemID, viewerParam(viewer),
	).Scan(&end.id, &end.projectID, &end.key)
	if errors.Is(err, sql.ErrNoRows) {
		return end, thunderdome.ErrItemRelationInvalid
	}
	if err != nil {
		return end, fmt.Errorf("find linked item error: %w", err)
	}

	return end, nil
}

// recordRelation records on one item that its link to another was added or removed
func recordRelation(ctx context.Context, tx *sql.Tx, itemID string, userID string, other linkEnd, relation string,
	added bool,
) error {
	value := []thunderdome.ItemHistoryValue{
		{ID: other.id, Name: other.key, Key: relation},
	}
	var from, to []thunderdome.ItemHistoryValue
	if added {
		to = value
	} else {
		from = value
	}

	return addHistory(ctx, tx, itemID, userID, thunderdome.ItemHistoryLinks, from, to)
}

// recordBothEnds records a link added or removed on both its items, and marks them changed
func recordBothEnds(ctx context.Context, tx *sql.Tx, source linkEnd, target linkEnd, linkType string, userID string,
	added bool,
) error {
	if err := recordRelation(ctx, tx, source.id, userID, target, linkRelation(linkType, false), added); err != nil {
		return err
	}
	if err := recordRelation(ctx, tx, target.id, userID, source, linkRelation(linkType, true), added); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW() WHERE id IN ($1, $2)`, source.id, target.id,
	); err != nil {
		return fmt.Errorf("update linked items error: %w", err)
	}

	return nil
}

// AddItemRelation links an item to another, in the same project or one the viewer can open. Both must be active.
func (s *Service) AddItemRelation(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer, relation string, otherID string,
) error {
	linkType, inverse, err := relationLink(relation)
	if err != nil {
		return err
	}
	other, err := s.visibleEnd(ctx, otherID, viewer)
	if err != nil {
		return err
	}

	return s.changeProjects(ctx, []string{projectID, other.projectID}, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		err := ensureActive(ctx, tx, other.projectID, other.id)
		if errors.Is(err, thunderdome.ErrItemNotFound) || errors.Is(err, thunderdome.ErrItemArchived) {
			return thunderdome.ErrItemRelationInvalid
		}
		if err != nil {
			return err
		}

		item := linkEnd{projectID: projectID}
		if err := tx.QueryRowContext(ctx,
			`SELECT id, item_key FROM thunderdome.project_item WHERE id = $1`, itemID,
		).Scan(&item.id, &item.key); err != nil {
			return fmt.Errorf("find item to link from error: %w", err)
		}
		if item.id == other.id {
			return thunderdome.ErrItemRelationInvalid
		}
		source, target := item, other
		if inverse {
			source, target = other, item
		}
		if err := checkRequirementLink(ctx, tx, linkType, source.id, target.id); err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_link (source_item_id, target_item_id, link_type, created_by)
			VALUES ($1, $2, $3, $4)`,
			source.id, target.id, linkType, viewer.UserID,
		)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return thunderdome.ErrItemRelationExists
		}
		if err != nil {
			return fmt.Errorf("link items error: %w", err)
		}

		return recordBothEnds(ctx, tx, source, target, linkType, viewer.UserID, true)
	})
}

// RemoveItemRelation removes one of an active item's links, whose other item the viewer must be able to open
func (s *Service) RemoveItemRelation(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer, relationID string,
) error {
	var otherID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT CASE WHEN l.source_item_id = i.id THEN l.target_item_id ELSE l.source_item_id END
		FROM thunderdome.project_item_link l
		JOIN thunderdome.project_item i ON i.id IN (l.source_item_id, l.target_item_id)
		WHERE l.id = $1 AND i.id = $2 AND i.project_id = $3`,
		relationID, itemID, projectID,
	).Scan(&otherID)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemRelationNotFound
	}
	if err != nil {
		return fmt.Errorf("find item link error: %w", err)
	}
	other, err := s.visibleEnd(ctx, otherID, viewer)
	if errors.Is(err, thunderdome.ErrItemRelationInvalid) {
		return thunderdome.ErrItemRelationNotFound
	}
	if err != nil {
		return err
	}

	return s.changeProjects(ctx, []string{projectID, other.projectID}, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		item := linkEnd{projectID: projectID}
		var sourceID, linkType string
		err := tx.QueryRowContext(ctx,
			`DELETE FROM thunderdome.project_item_link l USING thunderdome.project_item i
			WHERE l.id = $1 AND i.id = $2 AND i.id IN (l.source_item_id, l.target_item_id)
			RETURNING l.source_item_id, l.link_type, i.id, i.item_key`,
			relationID, itemID,
		).Scan(&sourceID, &linkType, &item.id, &item.key)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrItemRelationNotFound
		}
		if err != nil {
			return fmt.Errorf("remove item link error: %w", err)
		}
		source, target := item, other
		if sourceID == other.id {
			source, target = other, item
		}

		return recordBothEnds(ctx, tx, source, target, linkType, viewer.UserID, false)
	})
}

// dropRelations removes the links of an item about to be deleted, recording that on the items at the other ends
func dropRelations(ctx context.Context, tx *sql.Tx, projectID string, itemID string, userID string) error {
	rows, err := tx.QueryContext(ctx,
		`WITH removed AS (
			DELETE FROM thunderdome.project_item_link WHERE source_item_id = $1 OR target_item_id = $1
			RETURNING source_item_id, target_item_id, link_type
		)
		SELECT removed.link_type, removed.source_item_id = other.id, other.id, deleted.id, deleted.item_key
		FROM removed
		JOIN thunderdome.project_item deleted ON deleted.id = $1
		JOIN thunderdome.project_item other ON other.id <> deleted.id
			AND other.id IN (removed.source_item_id, removed.target_item_id)`,
		itemID,
	)
	if err != nil {
		return fmt.Errorf("remove deleted item links error: %w", err)
	}
	defer rows.Close()

	type removed struct {
		otherID, relation string
		deleted           linkEnd
	}
	var links []removed
	for rows.Next() {
		link := removed{deleted: linkEnd{projectID: projectID}}
		var linkType string
		var otherIsSource bool
		if err := rows.Scan(&linkType, &otherIsSource, &link.otherID, &link.deleted.id, &link.deleted.key); err != nil {
			return fmt.Errorf("scan deleted item link error: %w", err)
		}
		link.relation = linkRelation(linkType, !otherIsSource)
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("remove deleted item links error: %w", err)
	}

	for _, link := range links {
		if err := recordRelation(ctx, tx, link.otherID, userID, link.deleted, link.relation, false); err != nil {
			return err
		}
	}

	return nil
}

// ListBlockedItems gets the IDs of a project's unfinished items that are blocked by an unfinished item, whichever
// project it is in
func (s *Service) ListBlockedItems(ctx context.Context, projectID string) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT DISTINCT blocked.id
		FROM thunderdome.project_item blocked
		JOIN thunderdome.item_status blocked_status ON blocked_status.id = blocked.status_id
		JOIN thunderdome.project_item_link l ON l.target_item_id = blocked.id AND l.link_type = $2
		JOIN thunderdome.project_item blocker ON blocker.id = l.source_item_id
		JOIN thunderdome.item_status blocker_status ON blocker_status.id = blocker.status_id
		WHERE blocked.project_id = $1 AND blocked.archived_at IS NULL AND blocked_status.category <> $3
			AND blocker.archived_at IS NULL AND blocker_status.category <> $3`,
		projectID, linkBlocks, thunderdome.ItemCategoryDone,
	)
	if err != nil {
		return nil, fmt.Errorf("list blocked items error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan blocked item error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list blocked items error: %w", err)
	}

	return ids, nil
}
