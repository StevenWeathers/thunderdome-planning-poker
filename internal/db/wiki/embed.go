package wiki

import (
	"context"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// assigneeSeparator divides the names in one column of assignees, which no name holds
const assigneeSeparator = "\x1f"

// embedColumns and embedTables are what a card or table of work items in a page shows, over thunderdome.project_item
// as `i`
const embedColumns = `i.id, i.item_key, i.title, i.project_id, st.name, st.category,
	st.status_key, (st.organization_id IS NULL AND st.department_id IS NULL AND st.team_id IS NULL),
	ty.name, ty.type_key, (ty.organization_id IS NULL AND ty.department_id IS NULL AND ty.team_id IS NULL),
	COALESCE(pr.name, ''), COALESCE(pr.priority_key, ''),
	COALESCE(pr.organization_id IS NULL AND pr.department_id IS NULL AND pr.team_id IS NULL, false),
	COALESCE(sp.name, ''), COALESCE(rel.name, ''),
	COALESCE((SELECT string_agg(u.name, '` + assigneeSeparator + `' ORDER BY lower(u.name), u.id)
		FROM thunderdome.project_item_assignee a JOIN thunderdome.users u ON u.id = a.user_id
		WHERE a.item_id = i.id), ''),
	NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature cf
		WHERE cf.project_id = i.project_id AND cf.feature IN ('backlog', 'sprints', 'cycles'))`

const embedTables = `FROM thunderdome.project_item i
	JOIN thunderdome.item_status st ON st.id = i.status_id
	JOIN thunderdome.item_type ty ON ty.id = i.type_id
	LEFT JOIN thunderdome.item_priority pr ON pr.id = i.priority_id
	LEFT JOIN thunderdome.project_sprint sp ON sp.id = i.sprint_id
	LEFT JOIN thunderdome.project_release rel ON rel.id = i.release_id`

type embedScanner interface {
	Scan(dest ...any) error
}

func scanEmbedded(row embedScanner) (*thunderdome.WikiEmbeddedItem, error) {
	item := &thunderdome.WikiEmbeddedItem{}
	var assignees string
	if err := row.Scan(&item.ID, &item.Key, &item.Title, &item.ProjectID, &item.Status, &item.StatusCategory,
		&item.StatusKey, &item.StatusGlobal, &item.Type, &item.TypeKey, &item.TypeGlobal, &item.Priority,
		&item.PriorityKey, &item.PriorityGlobal, &item.Sprint, &item.Release, &assignees,
		&item.Cycles); err != nil {
		return nil, err
	}
	item.Assignees = make([]string, 0)
	if assignees != "" {
		item.Assignees = strings.Split(assignees, assigneeSeparator)
	}

	return item, nil
}

// EmbeddedItems lists the work items a table in a page of the wiki asks for, of the project it names among those of
// the wiki's owner, and only those the viewer can open. An empty viewer is a global admin. A project that doesn't
// exist, isn't the owner's or can't be opened gives ErrWikiEmbedProject, the same for each.
func (s *Service) EmbeddedItems(ctx context.Context, wikiID string, viewerID string,
	query thunderdome.WikiEmbedQuery,
) ([]*thunderdome.WikiEmbeddedItem, error) {
	projectKey := strings.TrimSpace(query.Project)
	if wikiID == "" || projectKey == "" {
		return nil, thunderdome.ErrWikiEmbedProject
	}

	projectID, err := s.embedProject(ctx, wikiID, viewerID, projectKey)
	if err != nil {
		return nil, err
	}

	conditions := []string{"i.project_id = $1", "i.archived_at IS NULL"}
	args := []any{projectID}
	add := func(condition string, value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		args = append(args, value)
		conditions = append(conditions, strings.ReplaceAll(condition, "?", fmt.Sprintf("$%d", len(args))))
	}
	switch strings.ToLower(strings.TrimSpace(query.Status)) {
	case "":
	case "open":
		conditions = append(conditions, "st.category <> 'done'")
	case "done":
		conditions = append(conditions, "st.category = 'done'")
	default:
		add("lower(st.name) = lower(?)", query.Status)
	}
	add("lower(ty.name) = lower(?)", query.Type)
	if strings.EqualFold(strings.TrimSpace(query.Sprint), "current") {
		conditions = append(conditions, "sp.started_at IS NOT NULL AND sp.completed_at IS NULL")
	} else {
		add("lower(sp.name) = lower(?)", query.Sprint)
	}
	add("lower(rel.name) = lower(?)", query.Release)
	add("EXISTS (SELECT 1 FROM unnest(i.labels) AS label WHERE lower(label) = lower(?))", query.Label)
	if strings.EqualFold(strings.TrimSpace(query.Assignee), "me") {
		args = append(args, query.UserID)
		conditions = append(conditions, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM thunderdome.project_item_assignee a WHERE a.item_id = i.id AND a.user_id::text = $%d)",
			len(args)))
	} else {
		add(`EXISTS (SELECT 1 FROM thunderdome.project_item_assignee a JOIN thunderdome.users u ON u.id = a.user_id
			WHERE a.item_id = i.id AND lower(u.name) = lower(?))`, query.Assignee)
	}

	limit := query.Limit
	if limit <= 0 || limit > thunderdome.WikiMaxEmbedItems {
		limit = thunderdome.WikiMaxEmbedItems
	}
	args = append(args, limit)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+embedColumns+` `+embedTables+` WHERE `+strings.Join(conditions, " AND ")+
			fmt.Sprintf(" ORDER BY i.rank, i.id LIMIT $%d", len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("get wiki embedded items error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.WikiEmbeddedItem, 0)
	for rows.Next() {
		item, err := scanEmbedded(rows)
		if err != nil {
			return nil, fmt.Errorf("scan wiki embedded item error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki embedded items rows error: %w", err)
	}

	return items, nil
}
