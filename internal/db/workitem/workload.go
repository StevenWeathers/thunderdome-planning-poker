package workitem

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// workloadScope is the condition over thunderdome.project that the owner holds it, the same projects its project
// list shows, with the owner as $1
func workloadScope(owner thunderdome.ProjectOwnerFilter) (string, string, error) {
	switch {
	case owner.OrganizationID != "":
		return `project.organization_id = $1`, owner.OrganizationID, nil
	case owner.DepartmentID != "":
		return `project.department_id = $1`, owner.DepartmentID, nil
	case owner.TeamID != "":
		return project.TeamProjects("$1"), owner.TeamID, nil
	}

	return "", "", thunderdome.ErrProjectNotFound
}

// GetWorkload gets the work planned across the projects an owner lists that the viewer can open, leaving out archived
// projects, done and archived items, and the projects whose features the unit needs and have turned off: time
// tracking for hours, and sprints for the capacity to set the work against
func (s *Service) GetWorkload(ctx context.Context, owner thunderdome.ProjectOwnerFilter, viewerID string,
	r *thunderdome.WorkloadRange,
) (*thunderdome.Workload, error) {
	scope, ownerID, err := workloadScope(owner)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT project.id, project.project_key, project.name,
			EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = project.id AND f.feature = $3),
			EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = project.id AND f.feature = $4)
		FROM thunderdome.project
		WHERE `+scope+` AND `+project.VisibleTo("$2")+` AND `+project.Active+`
		ORDER BY lower(project.name), project.id`,
		ownerID, viewerID, thunderdome.ProjectFeatureTimeTracking, thunderdome.ProjectFeatureSprints,
	)
	if err != nil {
		return nil, fmt.Errorf("list workload projects error: %w", err)
	}
	defer rows.Close()

	projects := make([]thunderdome.WorkloadProject, 0)
	ids := make([]string, 0)
	index := make(map[string]int)
	for rows.Next() {
		var p thunderdome.WorkloadProject
		var noTime, noSprints bool
		if err := rows.Scan(&p.ID, &p.Key, &p.Name, &noTime, &noSprints); err != nil {
			return nil, fmt.Errorf("scan workload project error: %w", err)
		}
		if noTime && r.Unit == thunderdome.WorkloadUnitHours {
			continue
		}
		p.NoCapacity = noSprints
		index[p.ID] = len(projects)
		projects = append(projects, p)
		ids = append(ids, p.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list workload projects error: %w", err)
	}
	if len(ids) == 0 {
		return thunderdome.BuildWorkload(r, projects), nil
	}

	if err := s.loadWorkloadItems(ctx, ids, r, projects, index); err != nil {
		return nil, err
	}
	if r.Unit != thunderdome.WorkloadUnitCount {
		if err := s.loadWorkloadSprints(ctx, ids, r, projects, index); err != nil {
			return nil, err
		}
	}

	return thunderdome.BuildWorkload(r, projects), nil
}

// loadWorkloadItems adds the open items that are planned in the range, or have no dates, to their projects
func (s *Service) loadWorkloadItems(ctx context.Context, ids []string, r *thunderdome.WorkloadRange,
	projects []thunderdome.WorkloadProject, index map[string]int,
) error {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.project_id, COALESCE(to_char(i.start_date, 'YYYY-MM-DD'), ''),
			COALESCE(to_char(i.end_date, 'YYYY-MM-DD'), ''), i.original_estimate_hours::float8,
			COALESCE(i.story_points, '')
		FROM thunderdome.project_item i
		WHERE i.project_id = ANY($1::text[]::uuid[]) AND i.archived_at IS NULL AND `+unfinished+`
			AND ((i.start_date IS NULL AND i.end_date IS NULL)
				OR (COALESCE(i.start_date, i.end_date) <= $3::date AND COALESCE(i.end_date, i.start_date) >= $2::date))`,
		ids, r.First(), r.Last(),
	)
	if err != nil {
		return fmt.Errorf("list workload items error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var projectID string
		var item thunderdome.WorkloadItem
		if err := rows.Scan(&projectID, &item.StartDate, &item.EndDate, &item.Hours, &item.StoryPoints); err != nil {
			return fmt.Errorf("scan workload item error: %w", err)
		}
		p := &projects[index[projectID]]
		p.Items = append(p.Items, item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list workload items error: %w", err)
	}

	return nil
}

// loadWorkloadSprints adds the sprints with dates that meet the range to their projects, with what their members can
// give once their availability is taken from it. A member who hasn't had capacity set gives nothing.
func (s *Service) loadWorkloadSprints(ctx context.Context, ids []string, r *thunderdome.WorkloadRange,
	projects []thunderdome.WorkloadProject, index map[string]int,
) error {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT sp.project_id, sp.id, to_char(sp.start_date, 'YYYY-MM-DD'), to_char(sp.end_date, 'YYYY-MM-DD'),
			c.user_id IS NOT NULL, COALESCE(c.user_id::text, ''), COALESCE(c.points, 0)::float8,
			COALESCE(c.hours, 0)::float8, COALESCE(c.days_off, 0)::float8, COALESCE(c.allocation_percent, 100)
		FROM thunderdome.project_sprint sp
		LEFT JOIN thunderdome.project_sprint_capacity c ON c.sprint_id = sp.id
		WHERE sp.project_id = ANY($1::text[]::uuid[]) AND sp.start_date IS NOT NULL AND sp.end_date IS NOT NULL
			AND sp.start_date <= $3::date AND sp.end_date >= $2::date
		ORDER BY sp.id`,
		ids, r.First(), r.Last(),
	)
	if err != nil {
		return fmt.Errorf("list workload sprints error: %w", err)
	}
	defer rows.Close()

	type position struct{ project, sprint int }
	type given struct {
		sprintID, userID       string
		points, hours, daysOff float64
		allocation             int
	}
	byID := make(map[string]position)
	var windows []availability.SprintWindow
	var userIDs []string
	var members []given
	for rows.Next() {
		var projectID string
		var sprintID string
		var sprint thunderdome.WorkloadSprint
		var set bool
		var g given
		if err := rows.Scan(&projectID, &sprintID, &sprint.StartDate, &sprint.EndDate, &set, &g.userID, &g.points,
			&g.hours, &g.daysOff, &g.allocation); err != nil {
			return fmt.Errorf("scan workload sprint error: %w", err)
		}
		p := &projects[index[projectID]]
		if _, ok := byID[sprintID]; !ok {
			p.Sprints = append(p.Sprints, sprint)
			byID[sprintID] = position{index[projectID], len(p.Sprints) - 1}
			windows = append(windows, availability.SprintWindow{ID: sprintID, Start: sprint.StartDate, End: sprint.EndDate})
		}
		if set {
			g.sprintID = sprintID
			members = append(members, g)
			userIDs = append(userIDs, g.userID)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list workload sprints error: %w", err)
	}
	_ = rows.Close()

	avail, err := availability.LoadSprintAvailability(ctx, s.DB, windows, userIDs)
	if err != nil {
		return err
	}
	for _, g := range members {
		at := byID[g.sprintID]
		current := &projects[at.project].Sprints[at.sprint]
		days := thunderdome.WorkingDays(current.StartDate, current.EndDate)
		focus := avail.Profile(g.userID).FocusPercent
		available := avail.Days(g.sprintID, g.userID)
		current.Points += thunderdome.EffectiveWith(g.points, g.allocation, focus, available, g.daysOff, days)
		current.Hours += thunderdome.EffectiveWith(g.hours, g.allocation, focus, available, g.daysOff, days)
	}

	return nil
}
