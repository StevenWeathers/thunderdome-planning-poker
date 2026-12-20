package workitem

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TeamSprintSummaries gets the active sprints of a team in the projects the viewer can open: those of the team, and
// those of no team in a project the team works in
func (s *Service) TeamSprintSummaries(ctx context.Context, viewer thunderdome.ItemViewer, teamID string,
) ([]*thunderdome.TeamSprintSummary, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT sp.id, sp.project_id, project.name
		FROM thunderdome.project_sprint sp
		JOIN thunderdome.project ON project.id = sp.project_id
		WHERE sp.started_at IS NOT NULL AND sp.completed_at IS NULL AND `+project.Active+`
			AND `+project.VisibleTo("$2")+`
			AND (sp.team_id = $1::uuid OR (sp.team_id IS NULL AND (project.team_id = $1::uuid
				OR EXISTS (SELECT 1 FROM thunderdome.project_team pt
					JOIN thunderdome.team at ON at.id = pt.team_id
					WHERE pt.project_id = project.id AND pt.team_id = $1::uuid
						AND `+project.TeamEligible("project", "at")+`))))
		ORDER BY lower(project.name), sp.id`,
		teamID, viewerParam(viewer),
	)
	if err != nil {
		return nil, fmt.Errorf("list team sprints error: %w", err)
	}
	defer rows.Close()

	type active struct{ sprintID, projectID, projectName string }
	found := make([]active, 0)
	for rows.Next() {
		var a active
		if err := rows.Scan(&a.sprintID, &a.projectID, &a.projectName); err != nil {
			return nil, fmt.Errorf("scan team sprint error: %w", err)
		}
		found = append(found, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list team sprints error: %w", err)
	}
	rows.Close()

	summaries := make([]*thunderdome.TeamSprintSummary, 0, len(found))
	for _, a := range found {
		sprint, err := s.GetSprint(ctx, a.projectID, a.sprintID)
		if err != nil {
			return nil, err
		}
		items, err := s.sprintAttention(ctx, viewer, a.sprintID)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, &thunderdome.TeamSprintSummary{
			ProjectName: a.projectName, Sprint: sprint, Items: items,
		})
	}

	return summaries, nil
}

// sprintAttention gets the unfinished items of a sprint that are flagged, blocked or haven't moved for a while
func (s *Service) sprintAttention(ctx context.Context, viewer thunderdome.ItemViewer, sprintID string,
) ([]*thunderdome.SprintAttentionItem, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH open AS (
			SELECT i.id, i.flagged_at, COALESCE(i.flag_reason, '') AS flag_reason,
				EXISTS (SELECT 1 FROM thunderdome.project_item_link l
					JOIN thunderdome.project_item b ON b.id = l.source_item_id AND b.archived_at IS NULL
					JOIN thunderdome.item_status bs ON bs.id = b.status_id AND bs.category <> $3
					WHERE l.target_item_id = i.id AND l.link_type = $4) AS blocked,
				CASE WHEN st.category = $5 THEN FLOOR(EXTRACT(EPOCH FROM NOW() - COALESCE(
					(SELECT MAX(h.created_at) FROM thunderdome.project_item_history h
						WHERE h.item_id = i.id AND h.field = ANY($2::text[])), i.created_at)) / 86400)::int
					ELSE 0 END AS idle
			FROM thunderdome.project_item i
			JOIN thunderdome.item_status st ON st.id = i.status_id
			WHERE i.sprint_id = $1 AND i.archived_at IS NULL AND st.category <> $3
		)
		SELECT id, flagged_at IS NOT NULL, flag_reason, blocked, CASE WHEN idle >= $6 THEN idle ELSE 0 END
		FROM open
		WHERE flagged_at IS NOT NULL OR blocked OR idle >= $6
		ORDER BY blocked DESC, flagged_at IS NULL, idle DESC, id`,
		sprintID, []string{thunderdome.ItemHistoryCreated, thunderdome.ItemHistoryStatus}, thunderdome.ItemCategoryDone,
		thunderdome.ItemRelationBlocks, thunderdome.ItemCategoryInProgress, thunderdome.SprintSummaryStaleDays,
	)
	if err != nil {
		return nil, fmt.Errorf("list sprint attention error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.SprintAttentionItem, 0)
	ids := make([]string, 0)
	for rows.Next() {
		entry := &thunderdome.SprintAttentionItem{}
		if err := rows.Scan(&entry.Item.ID, &entry.Flagged, &entry.FlagReason, &entry.Blocked, &entry.StaleDays); err != nil {
			return nil, fmt.Errorf("scan sprint attention error: %w", err)
		}
		items = append(items, entry)
		ids = append(ids, entry.Item.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint attention error: %w", err)
	}
	rows.Close()

	linked, err := s.GetLinkedItems(ctx, viewer, ids)
	if err != nil {
		return nil, err
	}
	for _, entry := range items {
		if item := linked[entry.Item.ID]; item != nil {
			entry.Item = *item
		}
	}

	return items, nil
}
