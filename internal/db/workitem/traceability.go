package workitem

import (
	"context"
	"fmt"
	"sort"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// requirementBase reads the requirements of a project that are still being worked, in the order they were made
const requirementBase = `SELECT ` + linkedColumns + `, COALESCE(i.release_id::text, ''), COALESCE(r.name, ''), i.approval_status
	FROM thunderdome.project_item i
	JOIN thunderdome.item_type t ON t.id = i.type_id AND t.is_requirement
	LEFT JOIN thunderdome.project_release r ON r.id = i.release_id AND r.project_id = i.project_id
	` + linkedTables + `
	WHERE i.project_id = $1 AND i.archived_at IS NULL AND NOT s.not_delivered
	ORDER BY substring(i.item_key from '[0-9]+$')::int, i.id`

// percent is a share of a whole as a whole number, rounded down
func percent(part int, whole int) int {
	if whole == 0 {
		return 0
	}

	return part * 100 / whole
}

// coverOf counts the coverage of requirements
func coverOf(requirements []*thunderdome.TraceRequirement) thunderdome.TraceCoverage {
	c := thunderdome.TraceCoverage{Requirements: len(requirements)}
	for _, r := range requirements {
		if r.WorkTotal > 0 {
			c.WithWork++
		}
		if r.WorkTotal > 0 && r.WorkDone == r.WorkTotal {
			c.WorkDone++
		}
		if r.Verified {
			c.Verified++
		}
	}
	c.Percent = percent(c.WorkDone, c.Requirements)

	return c
}

// GetTraceability traces the requirements of a project to the work that satisfies them. A release limits it to the
// requirements of that release, or of none when it is thunderdome.TraceabilityNoRelease. Work in a project the viewer
// can't open counts as work, but shows only its key.
func (s *Service) GetTraceability(ctx context.Context, projectID string, releaseID string,
	viewer thunderdome.ItemViewer,
) (*thunderdome.Traceability, error) {
	var exists bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE id = $1)`, projectID,
	).Scan(&exists); err != nil {
		return nil, fmt.Errorf("find project error: %w", err)
	}
	if !exists {
		return nil, thunderdome.ErrProjectNotFound
	}

	rows, err := s.DB.QueryContext(ctx, requirementBase, projectID)
	if err != nil {
		return nil, fmt.Errorf("list requirements error: %w", err)
	}
	defer rows.Close()

	all := make([]*thunderdome.TraceRequirement, 0)
	byID := make(map[string]*thunderdome.TraceRequirement)
	for rows.Next() {
		r := &thunderdome.TraceRequirement{Work: make([]*thunderdome.TraceWork, 0)}
		if err := scanLinked(rows, &r.LinkedItem, &r.ReleaseID, &r.ReleaseName, &r.ApprovalStatus); err != nil {
			return nil, fmt.Errorf("scan requirement error: %w", err)
		}
		all = append(all, r)
		byID[r.ID] = r
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list requirements error: %w", err)
	}

	own, err := s.requirementWork(ctx, projectID, viewer, byID)
	if err != nil {
		return nil, err
	}
	parents, err := s.requirementParents(ctx, projectID, byID)
	if err != nil {
		return nil, err
	}
	rollUp(all, own, parents)
	// the coverage of each release is by every result, a release filter narrows only what it lists
	if err := s.traceTests(ctx, projectID, "", all, parents); err != nil {
		return nil, err
	}
	releases := releaseCoverage(all)
	if releaseID != "" {
		if err := s.traceTests(ctx, projectID, releaseID, all, parents); err != nil {
			return nil, err
		}
	}

	requirements := make([]*thunderdome.TraceRequirement, 0, len(all))
	for _, r := range all {
		switch releaseID {
		case "":
		case thunderdome.TraceabilityNoRelease:
			if r.ReleaseID != "" {
				continue
			}
		default:
			if r.ReleaseID != releaseID {
				continue
			}
		}
		requirements = append(requirements, r)
	}

	without, truncated, err := s.workWithoutRequirement(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return &thunderdome.Traceability{
		Coverage:                    coverOf(requirements),
		Releases:                    releases,
		Requirements:                requirements,
		WithoutRequirement:          without,
		WithoutRequirementTruncated: truncated,
	}, nil
}

// requirementWork reads the work that satisfies or verifies each requirement
func (s *Service) requirementWork(ctx context.Context, projectID string, viewer thunderdome.ItemViewer,
	requirements map[string]*thunderdome.TraceRequirement,
) (map[string][]*thunderdome.TraceWork, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+linkedColumns+`, l.target_item_id, l.link_type, `+project.VisibleTo("$2")+`
		FROM thunderdome.project_item_link l
		JOIN thunderdome.project_item req ON req.id = l.target_item_id AND req.project_id = $1
		JOIN thunderdome.project_item i ON i.id = l.source_item_id
		`+linkedTables+`
		WHERE l.link_type IN ('satisfies', 'verifies')
		ORDER BY substring(i.item_key from '[0-9]+$')::int, i.id`,
		projectID, viewerParam(viewer),
	)
	if err != nil {
		return nil, fmt.Errorf("list requirement work error: %w", err)
	}
	defer rows.Close()

	work := make(map[string][]*thunderdome.TraceWork)
	for rows.Next() {
		w := &thunderdome.TraceWork{}
		var requirementID, linkType string
		var open bool
		if err := scanLinked(rows, &w.LinkedItem, &requirementID, &linkType, &open); err != nil {
			return nil, fmt.Errorf("scan requirement work error: %w", err)
		}
		if _, ok := requirements[requirementID]; !ok {
			continue
		}
		if !open {
			w.LinkedItem = thunderdome.LinkedItem{ItemKey: w.ItemKey, Restricted: true}
		}
		w.Kind = linkRelation(linkType, false)
		work[requirementID] = append(work[requirementID], w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list requirement work error: %w", err)
	}

	return work, nil
}

// requirementParents reads which requirements each one derives from
func (s *Service) requirementParents(ctx context.Context, projectID string,
	requirements map[string]*thunderdome.TraceRequirement,
) (map[string][]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT l.source_item_id, l.target_item_id
		FROM thunderdome.project_item_link l
		JOIN thunderdome.project_item child ON child.id = l.source_item_id AND child.project_id = $1
		JOIN thunderdome.project_item parent ON parent.id = l.target_item_id AND parent.project_id = $1
		WHERE l.link_type = 'derives'`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("list derived requirements error: %w", err)
	}
	defer rows.Close()

	parents := make(map[string][]string)
	for rows.Next() {
		var child, parent string
		if err := rows.Scan(&child, &parent); err != nil {
			return nil, fmt.Errorf("scan derived requirement error: %w", err)
		}
		if requirements[child] != nil && requirements[parent] != nil {
			parents[child] = append(parents[child], parent)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list derived requirements error: %w", err)
	}

	return parents, nil
}

// rollUp gives each requirement its own work and that of every requirement derived from it, counting work once, and
// works out its progress and gap
func rollUp(all []*thunderdome.TraceRequirement, own map[string][]*thunderdome.TraceWork, parents map[string][]string) {
	byID := make(map[string]*thunderdome.TraceRequirement, len(all))
	seen := make(map[string]map[string]bool, len(all))
	for _, r := range all {
		byID[r.ID] = r
		seen[r.ID] = make(map[string]bool)
	}

	// work flows up from a requirement to each ancestor, a requirement visited once per start so cycles end
	for _, r := range all {
		visited := map[string]bool{}
		queue := []string{r.ID}
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			if visited[id] {
				continue
			}
			visited[id] = true
			for _, w := range own[r.ID] {
				key := w.Kind + w.ItemKey
				if !seen[id][key] {
					seen[id][key] = true
					byID[id].Work = append(byID[id].Work, w)
				}
			}
			queue = append(queue, parents[id]...)
		}
	}
	for _, ps := range parents {
		for _, p := range ps {
			byID[p].Children++
		}
	}

	for _, r := range all {
		sort.SliceStable(r.Work, func(i, j int) bool { return r.Work[i].ItemKey < r.Work[j].ItemKey })
		for _, w := range r.Work {
			switch {
			case w.Kind == thunderdome.ItemRelationVerifies:
				r.Verified = r.Verified || (!w.Restricted && w.Status.Category == thunderdome.ItemCategoryDone &&
					!w.Status.NotDelivered)
			case w.Archived || w.Status.NotDelivered:
			default:
				r.WorkTotal++
				if !w.Restricted && w.Status.Category == thunderdome.ItemCategoryDone {
					r.WorkDone++
				}
			}
		}
		r.Progress = percent(r.WorkDone, r.WorkTotal)
		r.VerifiedByWork = r.Verified
		switch {
		case r.WorkTotal == 0:
			r.Gap = thunderdome.TraceGapNoWork
		case r.WorkDone < r.WorkTotal:
			r.Gap = thunderdome.TraceGapWorkNotDone
		}
	}
}

// releaseCoverage groups the requirements by release, those of no release last
func releaseCoverage(requirements []*thunderdome.TraceRequirement) []*thunderdome.TraceReleaseCoverage {
	groups := make(map[string][]*thunderdome.TraceRequirement)
	names := make(map[string]string)
	order := make([]string, 0)
	for _, r := range requirements {
		if _, ok := groups[r.ReleaseID]; !ok {
			order = append(order, r.ReleaseID)
			names[r.ReleaseID] = r.ReleaseName
		}
		groups[r.ReleaseID] = append(groups[r.ReleaseID], r)
	}
	sort.SliceStable(order, func(i, j int) bool {
		if (order[i] == "") != (order[j] == "") {
			return order[j] == ""
		}

		return names[order[i]] < names[order[j]]
	})

	releases := make([]*thunderdome.TraceReleaseCoverage, 0, len(order))
	for _, id := range order {
		releases = append(releases, &thunderdome.TraceReleaseCoverage{
			ReleaseID: id, ReleaseName: names[id], TraceCoverage: coverOf(groups[id]),
		})
	}

	return releases
}

// workWithoutRequirement lists the active standard work of a project that satisfies or verifies no requirement
func (s *Service) workWithoutRequirement(ctx context.Context, projectID string) ([]*thunderdome.LinkedItem, bool, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+linkedColumns+`
		FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id AND NOT t.is_requirement AND t.hierarchy_level = 1
		`+linkedTables+`
		WHERE i.project_id = $1 AND i.archived_at IS NULL AND NOT s.not_delivered
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_link l
				WHERE l.source_item_id = i.id AND l.link_type IN ('satisfies', 'verifies'))
		ORDER BY substring(i.item_key from '[0-9]+$')::int, i.id
		LIMIT $2`,
		projectID, thunderdome.TraceabilityWithoutRequirementLimit+1,
	)
	if err != nil {
		return nil, false, fmt.Errorf("list work without requirement error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.LinkedItem, 0)
	for rows.Next() {
		item := &thunderdome.LinkedItem{}
		if err := scanLinked(rows, item); err != nil {
			return nil, false, fmt.Errorf("scan work without requirement error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("list work without requirement error: %w", err)
	}

	truncated := len(items) > thunderdome.TraceabilityWithoutRequirementLimit
	if truncated {
		items = items[:thunderdome.TraceabilityWithoutRequirementLimit]
	}

	return items, truncated, nil
}
