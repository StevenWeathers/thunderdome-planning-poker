package roadmap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// itemsQuery lists what is on a roadmap, with whether the viewer in the second parameter can open each one's project
const itemsQuery = `SELECT ri.id, ri.position, COALESCE(ri.item_id::text, ''), COALESCE(ri.release_id::text, ''),
		%s AS visible, project.id, project.name,
		COALESCE(i.item_key, ''), COALESCE(i.title, rel.name),
		COALESCE(to_char(COALESCE(i.start_date, rel.start_date), 'YYYY-MM-DD'), ''),
		COALESCE(to_char(COALESCE(i.end_date, rel.target_date), 'YYYY-MM-DD'), ''),
		COALESCE(i.archived_at IS NOT NULL, FALSE),
		t.name, t.type_key, t.organization_id IS NULL AND t.team_id IS NULL, COALESCE(t.color::text, ''),
		s.name, s.status_key, s.organization_id IS NULL AND s.team_id IS NULL, COALESCE(s.color::text, ''),
		s.category::text, COALESCE(s.not_delivered, FALSE), rel.released_at,
		pr.name, pr.priority_key, pr.organization_id IS NULL AND pr.team_id IS NULL, COALESCE(pr.color::text, ''), pr.priority_level
	FROM thunderdome.roadmap_item ri
	LEFT JOIN thunderdome.project_item i ON i.id = ri.item_id
	LEFT JOIN thunderdome.project_release rel ON rel.id = ri.release_id
	JOIN thunderdome.project ON project.id = COALESCE(i.project_id, rel.project_id)
	LEFT JOIN thunderdome.item_type t ON t.id = i.type_id
	LEFT JOIN thunderdome.item_status s ON s.id = i.status_id
	LEFT JOIN thunderdome.item_priority pr ON pr.id = i.priority_id
	WHERE ri.roadmap_id = $1`

func scanItem(row interface{ Scan(dest ...any) error }) (*thunderdome.RoadmapItem, error) {
	var (
		item                                               thunderdome.RoadmapItem
		visible                                            bool
		projectID, projectName                             string
		typeName, typeKey, typeColor                       sql.NullString
		typeGlobal                                         sql.NullBool
		statusName, statusKey, statusColor, statusCategory sql.NullString
		statusGlobal                                       sql.NullBool
		releasedAt                                         sql.NullTime
		priorityName, priorityKey, priorityColor           sql.NullString
		priorityGlobal                                     sql.NullBool
		priorityLevel                                      sql.NullInt64
	)
	if err := row.Scan(&item.ID, &item.Position, &item.ItemID, &item.ReleaseID, &visible, &projectID, &projectName,
		&item.ItemKey, &item.Title, &item.StartDate, &item.EndDate, &item.Archived,
		&typeName, &typeKey, &typeGlobal, &typeColor,
		&statusName, &statusKey, &statusGlobal, &statusColor, &statusCategory, &item.NotDelivered, &releasedAt,
		&priorityName, &priorityKey, &priorityGlobal, &priorityColor, &priorityLevel); err != nil {
		return nil, err
	}

	item.Kind = thunderdome.RoadmapItemKindItem
	if item.ReleaseID != "" {
		item.Kind = thunderdome.RoadmapItemKindRelease
	}
	item.StatusCategory = statusCategory.String
	if releasedAt.Valid {
		released := releasedAt.Time
		item.ReleasedAt = &released
	}

	if !visible {
		// what the viewer sees of a project they can't open: the key, title, dates and status category
		item.ItemID, item.ReleaseID = "", ""
		item.Restricted = true

		return &item, nil
	}

	item.ProjectID, item.ProjectName = projectID, projectName
	if typeName.Valid {
		item.Type = &thunderdome.LookupSummary{
			Name: typeName.String, Key: typeKey.String, IsGlobal: typeGlobal.Bool, Color: typeColor.String,
		}
	}
	if statusName.Valid {
		item.Status = &thunderdome.LookupSummary{
			Name: statusName.String, Key: statusKey.String, IsGlobal: statusGlobal.Bool, Color: statusColor.String,
		}
	}

	if priorityName.Valid {
		item.Priority = &thunderdome.LookupSummary{
			Name: priorityName.String, Key: priorityKey.String, IsGlobal: priorityGlobal.Bool, Color: priorityColor.String,
		}
		item.PriorityLevel = int(priorityLevel.Int64)
	}

	return &item, nil
}

// listItems gets what is on a roadmap in order, or only the one place on it when roadmapItemID is given
func (s *Service) listItems(ctx context.Context, roadmapID string, viewer thunderdome.ItemViewer,
	roadmapItemID string,
) ([]*thunderdome.RoadmapItem, error) {
	// what an archived project holds leaves the roadmaps across projects, and stays on the roadmap of the project itself
	query := fmt.Sprintf(itemsQuery, project.VisibleTo("$2")+` AND (`+project.Active+` OR EXISTS (
		SELECT 1 FROM thunderdome.roadmap r WHERE r.id = ri.roadmap_id AND r.project_id = project.id))`)
	args := []any{roadmapID, viewerParam(viewer)}
	if roadmapItemID != "" {
		query += ` AND ri.id = $3`
		args = append(args, roadmapItemID)
	}

	rows, err := s.DB.QueryContext(ctx, query+` ORDER BY ri.position, ri.created_at, ri.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list roadmap items error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.RoadmapItem, 0)
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan roadmap item error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list roadmap items error: %w", err)
	}

	if err := s.markEditable(ctx, viewer, items); err != nil {
		return nil, err
	}

	if err := s.markRelations(ctx, roadmapID, items); err != nil {
		return nil, err
	}

	return items, nil
}

// ListRoadmapItems gets the work items and releases on one of an owner's roadmaps
func (s *Service) ListRoadmapItems(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.RoadmapItem, error) {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return nil, err
	}

	return s.listItems(ctx, roadmapID, viewer, "")
}

// AddRoadmapItem puts a work item or release on a roadmap. It must be of a project the roadmap's owner has and the
// viewer can open.
func (s *Service) AddRoadmapItem(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string,
	viewer thunderdome.ItemViewer, input thunderdome.RoadmapItemInput,
) (*thunderdome.RoadmapItem, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("add roadmap item error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the roadmap row is locked so that the limit holds for requests at the same time
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.roadmap WHERE `+column+` = $1 AND id = $2 FOR UPDATE`, ownerID, roadmapID,
	).Scan(&locked); errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrRoadmapNotFound
	} else if err != nil {
		return nil, fmt.Errorf("add roadmap item error: %w", err)
	}

	target := `SELECT EXISTS (SELECT 1 FROM thunderdome.project_item i
		JOIN thunderdome.project ON project.id = i.project_id WHERE i.id = $1 AND `
	targetID := input.ItemID
	if input.ReleaseID != "" {
		target = `SELECT EXISTS (SELECT 1 FROM thunderdome.project_release i
			JOIN thunderdome.project ON project.id = i.project_id WHERE i.id = $1 AND `
		targetID = input.ReleaseID
	}
	var allowed bool
	if err := tx.QueryRowContext(ctx,
		target+scopeProjects(column, "$2::uuid")+` AND `+project.OpenTo("$3")+` AND `+project.Active+`)`,
		targetID, ownerID, viewerParam(viewer),
	).Scan(&allowed); err != nil {
		return nil, fmt.Errorf("check roadmap item error: %w", err)
	}
	if !allowed {
		return nil, thunderdome.ErrRoadmapItemInvalid
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.roadmap_item WHERE roadmap_id = $1`, roadmapID).Scan(&count); err != nil {
		return nil, fmt.Errorf("count roadmap items error: %w", err)
	}
	if count >= thunderdome.RoadmapMaxItems {
		return nil, thunderdome.ErrRoadmapFull
	}

	var id string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.roadmap_item (roadmap_id, item_id, release_id, position, created_by)
		VALUES ($1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid,
			(SELECT COALESCE(MAX(position), 0) + 1 FROM thunderdome.roadmap_item WHERE roadmap_id = $1), $4)
		RETURNING id`,
		roadmapID, input.ItemID, input.ReleaseID, userID,
	).Scan(&id); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, thunderdome.ErrRoadmapItemExists
		}

		return nil, fmt.Errorf("add roadmap item error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.roadmap SET updated_at = $2 WHERE id = $1`, roadmapID, time.Now()); err != nil {
		return nil, fmt.Errorf("add roadmap item error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("add roadmap item error: %w", err)
	}

	items, err := s.listItems(ctx, roadmapID, viewer, id)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, thunderdome.ErrRoadmapItemNotFound
	}

	return items[0], nil
}

// RemoveRoadmapItem takes a work item or release off a roadmap, it stays in its project
func (s *Service) RemoveRoadmapItem(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	roadmapItemID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.roadmap_item ri USING thunderdome.roadmap r
		WHERE ri.roadmap_id = r.id AND r.`+column+` = $1 AND r.id = $2 AND ri.id = $3`,
		ownerID, roadmapID, roadmapItemID,
	)
	if err != nil {
		return fmt.Errorf("remove roadmap item error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrRoadmapItemNotFound, err)
	}

	return nil
}

// candidateItems and candidateReleases select the work items and releases that could go on a roadmap, with the
// ID, project, key, title, dates, status category and release date. The access conditions are added to them.
const (
	candidateItems = `SELECT i.id, project.id, project.name, i.item_key, i.title,
			COALESCE(to_char(i.start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(i.end_date, 'YYYY-MM-DD'), ''),
			s.category::text, NULL::timestamptz
		FROM thunderdome.project_item i
		JOIN thunderdome.project ON project.id = i.project_id
		JOIN thunderdome.item_status s ON s.id = i.status_id
		WHERE i.archived_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM thunderdome.roadmap_item ri WHERE ri.roadmap_id = $1 AND ri.item_id = i.id)
			AND ($4 = '' OR strpos(lower(i.item_key), $4) > 0 OR strpos(lower(i.title), $4) > 0)`
	candidateReleases = `SELECT i.id, project.id, project.name, '', i.name,
			COALESCE(to_char(i.start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(i.target_date, 'YYYY-MM-DD'), ''),
			'', i.released_at
		FROM thunderdome.project_release i
		JOIN thunderdome.project ON project.id = i.project_id
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.roadmap_item ri WHERE ri.roadmap_id = $1 AND ri.release_id = i.id)
			AND ($4 = '' OR strpos(lower(i.name), $4) > 0)`
)

// ListRoadmapCandidates gets the work items and releases that could go on a roadmap: of the owner's projects that the
// viewer can open, not on it already, and whose key, title or name has the text in it. Releases come first, and each
// kind is limited.
func (s *Service) ListRoadmapCandidates(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	viewer thunderdome.ItemViewer, text string, limit int,
) ([]*thunderdome.RoadmapItem, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return nil, err
	}

	candidates := make([]*thunderdome.RoadmapItem, 0)
	for _, kind := range []string{thunderdome.RoadmapItemKindRelease, thunderdome.RoadmapItemKindItem} {
		query := candidateItems
		if kind == thunderdome.RoadmapItemKindRelease {
			query = candidateReleases
		}

		rows, err := s.DB.QueryContext(ctx,
			query+` AND `+scopeProjects(column, "$2::uuid")+` AND `+project.OpenTo("$3")+` AND `+project.Active+
				` ORDER BY i.updated_at DESC, i.id LIMIT $5`,
			roadmapID, ownerID, viewerParam(viewer), strings.ToLower(strings.TrimSpace(text)), limit,
		)
		if err != nil {
			return nil, fmt.Errorf("list roadmap candidates error: %w", err)
		}

		for rows.Next() {
			candidate := &thunderdome.RoadmapItem{Kind: kind}
			var releasedAt sql.NullTime
			var id string
			if err := rows.Scan(&id, &candidate.ProjectID, &candidate.ProjectName, &candidate.ItemKey,
				&candidate.Title, &candidate.StartDate, &candidate.EndDate, &candidate.StatusCategory,
				&releasedAt); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("scan roadmap candidate error: %w", err)
			}
			if kind == thunderdome.RoadmapItemKindRelease {
				candidate.ReleaseID = id
			} else {
				candidate.ItemID = id
			}
			if releasedAt.Valid {
				released := releasedAt.Time
				candidate.ReleasedAt = &released
			}
			candidates = append(candidates, candidate)
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, fmt.Errorf("list roadmap candidates error: %w", err)
		}
	}

	return candidates, nil
}

// markEditable sets whether the viewer may change the dates of each item, as the project's routes decide it: a
// work item by anyone in the project but a viewer, a release by a project admin. Global admins may change all.
func (s *Service) markEditable(ctx context.Context, viewer thunderdome.ItemViewer, items []*thunderdome.RoadmapItem) error {
	projects := &project.Service{DB: s.DB, Logger: s.Logger}
	roles := make(map[string]string)

	for _, item := range items {
		if item.Restricted || item.Archived {
			continue
		}
		if viewer.IsAdmin {
			item.CanEdit = true
			continue
		}

		role, known := roles[item.ProjectID]
		if !known {
			member, found, err := projects.IsUserProjectMember(ctx, viewer.UserID, item.ProjectID)
			if err != nil {
				return fmt.Errorf("check roadmap item access error: %w", err)
			}
			if member {
				role = found
			}
			roles[item.ProjectID] = role
		}

		if item.Kind == thunderdome.RoadmapItemKindRelease {
			item.CanEdit = role == thunderdome.AdminUserType
		} else {
			item.CanEdit = role != "" && role != thunderdome.EntityViewerUserType
		}
	}

	return nil
}

// markRelations sets the progress of each epic and release, and what blocks each work item, from the roadmap's own
// places. Restricted items are left as they are, so nothing of their project is given away.
func (s *Service) markRelations(ctx context.Context, roadmapID string, items []*thunderdome.RoadmapItem) error {
	byID := make(map[string]*thunderdome.RoadmapItem, len(items))
	for _, item := range items {
		if !item.Restricted {
			byID[item.ID] = item
		}
	}
	if len(byID) == 0 {
		return nil
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT ri.id, s.category::text, COUNT(*)
		FROM thunderdome.roadmap_item ri
		JOIN thunderdome.project_item c ON c.archived_at IS NULL AND (c.parent_id = ri.item_id OR c.release_id = ri.release_id)
		JOIN thunderdome.item_status s ON s.id = c.status_id AND NOT s.not_delivered
		WHERE ri.roadmap_id = $1
		GROUP BY ri.id, s.category`, roadmapID)
	if err != nil {
		return fmt.Errorf("list roadmap progress error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, category string
		var count int
		if err := rows.Scan(&id, &category, &count); err != nil {
			return fmt.Errorf("scan roadmap progress error: %w", err)
		}
		item, ok := byID[id]
		if !ok {
			continue
		}
		if item.Progress == nil {
			item.Progress = &thunderdome.ItemProgress{}
		}
		switch category {
		case "done":
			item.Progress.Done += count
		case "in_progress":
			item.Progress.InProgress += count
		default:
			item.Progress.ToDo += count
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list roadmap progress error: %w", err)
	}

	assigned, err := s.DB.QueryContext(ctx,
		`SELECT ri.id, u.name
		FROM thunderdome.roadmap_item ri
		JOIN thunderdome.project_item_assignee a ON a.item_id = ri.item_id
		JOIN thunderdome.users u ON u.id = a.user_id
		WHERE ri.roadmap_id = $1
		ORDER BY LOWER(u.name), u.id`, roadmapID)
	if err != nil {
		return fmt.Errorf("list roadmap assignees error: %w", err)
	}
	defer assigned.Close()

	for assigned.Next() {
		var id, name string
		if err := assigned.Scan(&id, &name); err != nil {
			return fmt.Errorf("scan roadmap assignee error: %w", err)
		}
		if item, ok := byID[id]; ok {
			item.Assignees = append(item.Assignees, name)
		}
	}
	if err := assigned.Err(); err != nil {
		return fmt.Errorf("list roadmap assignees error: %w", err)
	}

	labelled, err := s.DB.QueryContext(ctx,
		`SELECT ri.id, label
		FROM thunderdome.roadmap_item ri
		JOIN thunderdome.project_item i ON i.id = ri.item_id
		CROSS JOIN LATERAL unnest(i.labels) AS label
		WHERE ri.roadmap_id = $1
		ORDER BY LOWER(label), label`, roadmapID)
	if err != nil {
		return fmt.Errorf("list roadmap labels error: %w", err)
	}
	defer labelled.Close()

	for labelled.Next() {
		var id, label string
		if err := labelled.Scan(&id, &label); err != nil {
			return fmt.Errorf("scan roadmap label error: %w", err)
		}
		if item, ok := byID[id]; ok {
			item.Labels = append(item.Labels, label)
		}
	}
	if err := labelled.Err(); err != nil {
		return fmt.Errorf("list roadmap labels error: %w", err)
	}

	links, err := s.DB.QueryContext(ctx,
		`SELECT blocked.id, blocker.id
		FROM thunderdome.project_item_link l
		JOIN thunderdome.roadmap_item blocker ON blocker.roadmap_id = $1 AND blocker.item_id = l.source_item_id
		JOIN thunderdome.roadmap_item blocked ON blocked.roadmap_id = $1 AND blocked.item_id = l.target_item_id
		WHERE l.link_type = 'blocks'
		ORDER BY blocker.position, blocker.id`, roadmapID)
	if err != nil {
		return fmt.Errorf("list roadmap dependencies error: %w", err)
	}
	defer links.Close()

	for links.Next() {
		var blockedID, blockerID string
		if err := links.Scan(&blockedID, &blockerID); err != nil {
			return fmt.Errorf("scan roadmap dependency error: %w", err)
		}
		blocked, blocker := byID[blockedID], byID[blockerID]
		if blocked != nil && blocker != nil {
			blocked.BlockedBy = append(blocked.BlockedBy, blockerID)
		}
	}
	if err := links.Err(); err != nil {
		return fmt.Errorf("list roadmap dependencies error: %w", err)
	}

	return nil
}

// ReorderRoadmapItems puts what is on a roadmap in the order of the roadmap item IDs given, which must be all of them
// once each
func (s *Service) ReorderRoadmapItems(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	ids []string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("reorder roadmap items error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the roadmap row is locked so that what is on it can't change under the order
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.roadmap WHERE `+column+` = $1 AND id = $2 FOR UPDATE`, ownerID, roadmapID,
	).Scan(&locked); errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrRoadmapNotFound
	} else if err != nil {
		return fmt.Errorf("reorder roadmap items error: %w", err)
	}

	var matching int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.roadmap_item WHERE roadmap_id = $1 AND id::text = ANY($2)`,
		roadmapID, ids,
	).Scan(&matching); err != nil {
		return fmt.Errorf("check roadmap item order error: %w", err)
	}
	var total int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.roadmap_item WHERE roadmap_id = $1`, roadmapID).Scan(&total); err != nil {
		return fmt.Errorf("count roadmap items error: %w", err)
	}
	unique := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		unique[id] = struct{}{}
	}
	if len(unique) != len(ids) || matching != len(ids) || total != len(ids) {
		return thunderdome.ErrRoadmapItemInvalid
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.roadmap_item ri SET position = ordered.position
		FROM (SELECT id::uuid AS id, ordinality AS position FROM unnest($2::text[]) WITH ORDINALITY AS t(id, ordinality)) ordered
		WHERE ri.roadmap_id = $1 AND ri.id = ordered.id`, roadmapID, ids); err != nil {
		return fmt.Errorf("reorder roadmap items error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.roadmap SET updated_at = NOW() WHERE id = $1`, roadmapID); err != nil {
		return fmt.Errorf("reorder roadmap items error: %w", err)
	}

	return tx.Commit()
}

// ListRoadmapProjectIDs gets the projects whose work is on a roadmap, and its own when a project has it. They are
// the ones whose live changes a roadmap follows.
func (s *Service) ListRoadmapProjectIDs(ctx context.Context, roadmapID string) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT COALESCE(i.project_id, rel.project_id)::text
		FROM thunderdome.roadmap_item ri
		LEFT JOIN thunderdome.project_item i ON i.id = ri.item_id
		LEFT JOIN thunderdome.project_release rel ON rel.id = ri.release_id
		WHERE ri.roadmap_id = $1
		UNION
		SELECT project_id::text FROM thunderdome.roadmap WHERE id = $1 AND project_id IS NOT NULL`, roadmapID)
	if err != nil {
		return nil, fmt.Errorf("list roadmap projects error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan roadmap project error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list roadmap projects error: %w", err)
	}

	return ids, nil
}
