package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// embedProject finds the project a table names by its key among those of the wiki's owner that the viewer can open. A
// key two of them share names neither.
func (s *Service) embedProject(ctx context.Context, wikiID string, viewerID string, projectKey string) (string, error) {
	var projectID sql.NullString
	err := s.DB.QueryRowContext(ctx,
		`WITH named AS (
			SELECT project.id FROM thunderdome.wiki w
			JOIN thunderdome.project ON `+ownerProjects+`
			WHERE w.id = $1 AND lower(project.project_key) = lower($2)
		)
		SELECT MIN(project.id::text) FROM thunderdome.project
		WHERE project.id IN (SELECT id FROM named) AND (SELECT COUNT(*) FROM named) = 1
			AND `+project.VisibleTo("$3"), wikiID, strings.TrimSpace(projectKey), viewerID).Scan(&projectID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !projectID.Valid) {
		return "", thunderdome.ErrWikiEmbedProject
	}
	if err != nil {
		return "", fmt.Errorf("get wiki embed project error: %w", err)
	}

	return projectID.String, nil
}

// EmbedOptions lists the projects of the wiki's owner the viewer can open, and when a project's key is given the
// names of its sprints, releases, labels and assignees. A key that can't be used leaves those empty.
func (s *Service) EmbedOptions(ctx context.Context, wikiID string, viewerID string, projectKey string,
) (*thunderdome.WikiEmbedOptions, error) {
	options := &thunderdome.WikiEmbedOptions{
		Projects: make([]*thunderdome.WikiEmbedProject, 0), Statuses: []*thunderdome.WikiEmbedLookup{}, Types: []*thunderdome.WikiEmbedLookup{},
		Sprints: []string{}, Releases: []string{}, Labels: []string{}, Assignees: []string{},
	}
	if wikiID == "" {
		return options, nil
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT project.project_key, project.name FROM thunderdome.wiki w
		JOIN thunderdome.project ON `+ownerProjects+`
		WHERE w.id = $1 AND project.archived_at IS NULL AND `+project.VisibleTo("$2")+`
		ORDER BY lower(project.name), project.id LIMIT 200`, wikiID, viewerID)
	if err != nil {
		return nil, fmt.Errorf("get wiki embed projects error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		found := &thunderdome.WikiEmbedProject{}
		if err := rows.Scan(&found.Key, &found.Name); err != nil {
			return nil, fmt.Errorf("scan wiki embed project error: %w", err)
		}
		options.Projects = append(options.Projects, found)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki embed projects rows error: %w", err)
	}

	if strings.TrimSpace(projectKey) == "" {
		return options, nil
	}
	projectID, err := s.embedProject(ctx, wikiID, viewerID, projectKey)
	if errors.Is(err, thunderdome.ErrWikiEmbedProject) {
		return options, nil
	}
	if err != nil {
		return nil, err
	}
	options.ProjectID = projectID

	names := func(query string) ([]string, error) {
		found, err := s.DB.QueryContext(ctx, query, projectID)
		if err != nil {
			return nil, fmt.Errorf("get wiki embed names error: %w", err)
		}
		defer found.Close()
		list := make([]string, 0)
		for found.Next() {
			var name string
			if err := found.Scan(&name); err != nil {
				return nil, fmt.Errorf("scan wiki embed name error: %w", err)
			}
			list = append(list, name)
		}

		return list, found.Err()
	}
	if options.Sprints, err = names(
		`SELECT name FROM thunderdome.project_sprint WHERE project_id = $1 ORDER BY created_at DESC, id LIMIT 100`,
	); err != nil {
		return nil, err
	}
	if options.Releases, err = names(
		`SELECT name FROM thunderdome.project_release WHERE project_id = $1 ORDER BY created_at DESC, id LIMIT 100`,
	); err != nil {
		return nil, err
	}
	if options.Labels, err = names(
		`SELECT DISTINCT label FROM thunderdome.project_item i, unnest(i.labels) AS label
		WHERE i.project_id = $1 AND i.archived_at IS NULL ORDER BY label LIMIT 200`,
	); err != nil {
		return nil, err
	}
	if options.Assignees, err = names(
		`SELECT DISTINCT u.name FROM thunderdome.project_item_assignee a
		JOIN thunderdome.project_item i ON i.id = a.item_id JOIN thunderdome.users u ON u.id = a.user_id
		WHERE i.project_id = $1 AND i.archived_at IS NULL ORDER BY u.name LIMIT 200`,
	); err != nil {
		return nil, err
	}

	return options, nil
}
