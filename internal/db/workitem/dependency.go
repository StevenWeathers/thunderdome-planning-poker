package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// dependencySeeds selects the items a graph starts from, as $2 is the release, sprint or item. Only items that block
// or are blocked are drawn, except for the one item asked about.
func dependencySeeds(kind string) (string, error) {
	const linked = `AND EXISTS (SELECT 1 FROM thunderdome.project_item_link l
		WHERE l.link_type = 'blocks' AND (l.source_item_id = i.id OR l.target_item_id = i.id))`

	switch kind {
	case thunderdome.DependencyScopeProject:
		return `SELECT i.id FROM thunderdome.project_item i
			WHERE i.project_id = $1 AND $2::text = '' AND i.archived_at IS NULL ` + linked, nil
	case thunderdome.DependencyScopeRelease:
		return `SELECT i.id FROM thunderdome.project_item i
			WHERE i.project_id = $1 AND i.release_id = NULLIF($2, '')::uuid AND i.archived_at IS NULL ` + linked, nil
	case thunderdome.DependencyScopeSprint:
		return `SELECT i.id FROM thunderdome.project_item i
			WHERE i.project_id = $1 AND i.sprint_id = NULLIF($2, '')::uuid AND i.archived_at IS NULL ` + linked, nil
	case thunderdome.DependencyScopeItem:
		return `SELECT i.id FROM thunderdome.project_item i
			WHERE i.project_id = $1 AND i.id = NULLIF($2, '')::uuid AND i.archived_at IS NULL`, nil
	}

	return "", thunderdome.ErrDependencyScopeInvalid
}

// ensureDependencyScope checks that the release, sprint or item of a scope is in the project
func ensureDependencyScope(ctx context.Context, q querier, projectID string, scope thunderdome.DependencyScope) error {
	var table string
	switch scope.Kind {
	case thunderdome.DependencyScopeProject:
		if scope.ID != "" {
			return thunderdome.ErrDependencyScopeInvalid
		}
		return nil
	case thunderdome.DependencyScopeRelease:
		table = "project_release"
	case thunderdome.DependencyScopeSprint:
		table = "project_sprint"
	case thunderdome.DependencyScopeItem:
		table = "project_item"
	default:
		return thunderdome.ErrDependencyScopeInvalid
	}

	var id string
	err := q.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.`+table+` WHERE project_id = $1 AND id = NULLIF($2, '')::uuid`, projectID, scope.ID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrDependencyScopeInvalid
	}
	if err != nil {
		return fmt.Errorf("find dependency scope error: %w", err)
	}

	return nil
}

// GetDependencyGraph draws the blocks links of a project, a release, a sprint or one item: the items asked about and
// every item they are chained to, in whichever project. Of items in a project the viewer can't open only the key is
// given. Archived items are left out.
func (s *Service) GetDependencyGraph(ctx context.Context, projectID string, scope thunderdome.DependencyScope,
	viewer thunderdome.ItemViewer,
) (*thunderdome.DependencyGraph, error) {
	seeds, err := dependencySeeds(scope.Kind)
	if err != nil {
		return nil, err
	}
	if err := ensureDependencyScope(ctx, s.DB, projectID, scope); err != nil {
		return nil, err
	}

	graph := &thunderdome.DependencyGraph{
		Nodes:        make([]*thunderdome.DependencyNode, 0),
		Edges:        make([]*thunderdome.DependencyEdge, 0),
		Cycles:       make([][]string, 0),
		CriticalPath: make([]string, 0),
	}

	// the chains an item is part of reach in both directions, however far
	idRows, err := s.DB.QueryContext(ctx,
		`WITH RECURSIVE reach(id) AS (
			`+seeds+`
			UNION
			SELECT CASE WHEN l.source_item_id = r.id THEN l.target_item_id ELSE l.source_item_id END
			FROM reach r
			JOIN thunderdome.project_item_link l
				ON l.link_type = 'blocks' AND (l.source_item_id = r.id OR l.target_item_id = r.id)
		)
		SELECT id FROM reach LIMIT $3`,
		projectID, scope.ID, thunderdome.DependencyGraphMaxItems+1,
	)
	if err != nil {
		return nil, fmt.Errorf("get dependency chains error: %w", err)
	}
	defer idRows.Close()

	ids := make([]string, 0)
	for idRows.Next() {
		var id string
		if err := idRows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan dependency chain error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := idRows.Err(); err != nil {
		return nil, fmt.Errorf("get dependency chains error: %w", err)
	}
	if len(ids) == 0 {
		return graph, nil
	}
	if len(ids) > thunderdome.DependencyGraphMaxItems {
		ids = ids[:thunderdome.DependencyGraphMaxItems]
		graph.Truncated = true
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+linkedColumns+`, `+project.VisibleTo("$2")+`, t.name, array_to_json(i.labels),
			COALESCE(i.story_points, ''), i.original_estimate_hours,
			(SELECT COALESCE(json_agg(json_build_object('id', u.id, 'name', u.name) ORDER BY u.name, u.id), '[]'::json)
				FROM thunderdome.project_item_assignee a JOIN thunderdome.users u ON u.id = a.user_id
				WHERE a.item_id = i.id)
		FROM thunderdome.project_item i
		`+linkedTables+`
		JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE i.id = ANY($1::text[]::uuid[]) AND i.archived_at IS NULL
		ORDER BY i.item_key, i.id`,
		ids, viewerParam(viewer),
	)
	if err != nil {
		return nil, fmt.Errorf("get dependency items error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		node := &thunderdome.DependencyNode{}
		var open bool
		var labels, assignees string
		if err := scanLinked(rows, &node.LinkedItem, &open, &node.Type, &labels, &node.StoryPoints, &node.EstimateHours,
			&assignees); err != nil {
			return nil, fmt.Errorf("scan dependency item error: %w", err)
		}
		node.Done = node.Status.Category == thunderdome.ItemCategoryDone
		if open {
			node.Labels = make([]string, 0)
			node.Assignees = make([]*thunderdome.ItemAssignee, 0)
			if err := json.Unmarshal([]byte(labels), &node.Labels); err != nil {
				return nil, fmt.Errorf("read dependency item labels error: %w", err)
			}
			if err := json.Unmarshal([]byte(assignees), &node.Assignees); err != nil {
				return nil, fmt.Errorf("read dependency item assignees error: %w", err)
			}
		} else {
			// what is held back still counts as done or not, which the chains need, but nothing else is shown
			node.LinkedItem = thunderdome.LinkedItem{
				ID: node.ID, ItemKey: node.ItemKey, Restricted: true,
				Status: thunderdome.LinkedItemStatus{Category: node.Status.Category},
			}
			node.Type, node.StoryPoints, node.EstimateHours = "", "", 0
			node.Labels = make([]string, 0)
			node.Assignees = make([]*thunderdome.ItemAssignee, 0)
		}
		graph.Nodes = append(graph.Nodes, node)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get dependency items error: %w", err)
	}

	edges, err := s.DB.QueryContext(ctx,
		`SELECT source_item_id, target_item_id FROM thunderdome.project_item_link
		WHERE link_type = 'blocks' AND source_item_id = ANY($1::text[]::uuid[])
			AND target_item_id = ANY($1::text[]::uuid[])
		ORDER BY created_at, id`, ids,
	)
	if err != nil {
		return nil, fmt.Errorf("get dependency links error: %w", err)
	}
	defer edges.Close()

	for edges.Next() {
		edge := &thunderdome.DependencyEdge{}
		if err := edges.Scan(&edge.From, &edge.To); err != nil {
			return nil, fmt.Errorf("scan dependency link error: %w", err)
		}
		graph.Edges = append(graph.Edges, edge)
	}
	if err := edges.Err(); err != nil {
		return nil, fmt.Errorf("get dependency links error: %w", err)
	}

	graph.Analyze()

	return graph, nil
}

// ListItemBlockers gets, for each of a project's unfinished items that is blocked, the unfinished items that block it,
// whichever project they are in. Of one in a project the viewer can't open only the key is given.
func (s *Service) ListItemBlockers(ctx context.Context, projectID string, viewer thunderdome.ItemViewer,
) (map[string][]*thunderdome.LinkedItem, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+linkedColumns+`, `+project.VisibleTo("$2")+`, blocked.id
		FROM thunderdome.project_item blocked
		JOIN thunderdome.item_status blocked_status ON blocked_status.id = blocked.status_id
		JOIN thunderdome.project_item_link l ON l.target_item_id = blocked.id AND l.link_type = $3
		JOIN thunderdome.project_item i ON i.id = l.source_item_id
		`+linkedTables+`
		WHERE blocked.project_id = $1 AND blocked.archived_at IS NULL AND blocked_status.category <> $4
			AND i.archived_at IS NULL AND s.category <> $4
		ORDER BY blocked.id, i.item_key, i.id`,
		projectID, viewerParam(viewer), linkBlocks, thunderdome.ItemCategoryDone,
	)
	if err != nil {
		return nil, fmt.Errorf("list item blockers error: %w", err)
	}
	defer rows.Close()

	blockers := make(map[string][]*thunderdome.LinkedItem)
	for rows.Next() {
		var blockedID string
		var open bool
		blocker := &thunderdome.LinkedItem{}
		if err := scanLinked(rows, blocker, &open, &blockedID); err != nil {
			return nil, fmt.Errorf("scan item blocker error: %w", err)
		}
		if !open {
			blocker = &thunderdome.LinkedItem{ItemKey: blocker.ItemKey, Restricted: true}
		}
		blockers[blockedID] = append(blockers[blockedID], blocker)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item blockers error: %w", err)
	}

	return blockers, nil
}
