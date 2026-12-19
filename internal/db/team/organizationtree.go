package team

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// orgChart is the reporting lines of an organization as one person sees them in one scope
type orgChart struct {
	// shown are the people of the chart, named by ID
	shown map[string]string
	// scoped are those of them who belong to the scope, the others are the line above
	scoped map[string]bool
	links  []*thunderdome.OrganizationReportingLink
}

// primaryLead gets who the person primarily reports to among those shown
func (c *orgChart) primaryLead(userID string) string {
	for _, l := range c.links {
		if l.UserID == userID && l.IsPrimary {
			if _, ok := c.shown[l.LeadID]; ok {
				return l.LeadID
			}
		}
	}

	return ""
}

// reports are the people listed under the lead, true for those whose primary lead is someone else
func (c *orgChart) reports(leadID string) map[string]bool {
	reports := map[string]bool{}
	for _, l := range c.links {
		if _, ok := c.shown[l.UserID]; !ok || l.LeadID != leadID || l.RoleKind != thunderdome.OrganizationRoleKindReporting {
			continue
		}
		// the same person may report under two roles, one of them primary
		if secondary, seen := reports[l.UserID]; !seen || secondary {
			reports[l.UserID] = !l.IsPrimary
		}
	}

	return reports
}

func (c *orgChart) hasReportingLink(userID string) bool {
	return slices.ContainsFunc(c.links, func(l *thunderdome.OrganizationReportingLink) bool {
		return l.RoleKind == thunderdome.OrganizationRoleKindReporting && (l.UserID == userID || l.LeadID == userID)
	})
}

// branch gets the IDs of the people in a branch, sorted by name: the top of the chart when parent is empty, those
// without a reporting link, or the reports of a person
func (c *orgChart) branch(parent string) ([]string, map[string]bool) {
	var ids []string
	secondary := map[string]bool{}
	switch parent {
	case "":
		for id := range c.shown {
			if c.primaryLead(id) == "" && c.hasReportingLink(id) {
				ids = append(ids, id)
			}
		}
	case thunderdome.OrganizationTreeUnassigned:
		for id := range c.shown {
			if c.scoped[id] && !c.hasReportingLink(id) {
				ids = append(ids, id)
			}
		}
	default:
		if _, ok := c.shown[parent]; ok {
			secondary = c.reports(parent)
			for id := range secondary {
				ids = append(ids, id)
			}
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		if byName := strings.Compare(strings.ToLower(c.shown[a]), strings.ToLower(c.shown[b])); byName != 0 {
			return byName
		}
		return strings.Compare(a, b)
	})

	return ids, secondary
}

// path gets the people from the top of the chart down to userID, empty when they aren't shown
func (c *orgChart) path(userID string) []string {
	path := []string{}
	if _, ok := c.shown[userID]; !ok {
		return path
	}
	for id := userID; id != "" && !slices.Contains(path, id); id = c.primaryLead(id) {
		path = append(path, id)
	}
	slices.Reverse(path)

	return path
}

// queryIDs gets the IDs a query selects
func queryIDs(ctx context.Context, db *sql.DB, query string, args ...any) (map[string]bool, error) {
	ids := map[string]bool{}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids[id] = true
	}

	return ids, rows.Err()
}

// structureViewable gets the people whose place in the reporting lines the viewer may see, nil when they may see
// everyone's: admins always may, others too unless the organization limits it
func structureViewable(ctx context.Context, db *sql.DB, organizationID string, viewerID string, globalAdmin bool, links []*thunderdome.OrganizationReportingLink) (map[string]bool, error) {
	var limited, admin bool
	if err := db.QueryRowContext(ctx,
		`SELECT o.structure_tree_admins_only, EXISTS (SELECT 1 FROM thunderdome.active_organization_user
			WHERE organization_id = o.id AND user_id = $2 AND role = 'ADMIN')
		FROM thunderdome.organization o WHERE o.id = $1;`,
		organizationID, viewerID,
	).Scan(&limited, &admin); err != nil {
		return nil, fmt.Errorf("organization tree visibility query error: %v", err)
	}
	if !limited || admin || globalAdmin {
		return nil, nil
	}

	department, err := queryIDs(ctx, db,
		`WITH departments AS (
			SELECT d.id FROM thunderdome.organization_department d
			JOIN thunderdome.active_department_user du ON du.department_id = d.id
			WHERE d.organization_id = $1 AND du.user_id = $2 AND du.role = 'ADMIN'
		)
		SELECT user_id FROM thunderdome.active_department_user WHERE department_id IN (SELECT id FROM departments)
		UNION
		SELECT tu.user_id FROM thunderdome.active_team_user tu
		JOIN thunderdome.team t ON t.id = tu.team_id
		WHERE t.department_id IN (SELECT id FROM departments);`,
		organizationID, viewerID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization tree department query error: %v", err)
	}

	// a department admin sees their people and the line above them
	viewable := withLineAbove(department, links)
	viewable[viewerID] = true
	for _, l := range links {
		if l.UserID == viewerID {
			viewable[l.LeadID] = true
		}
		if l.LeadID == viewerID {
			viewable[l.UserID] = true
		}
	}

	return viewable, nil
}

// withLineAbove adds everyone the people primarily report to, directly or through others
func withLineAbove(people map[string]bool, links []*thunderdome.OrganizationReportingLink) map[string]bool {
	leads := map[string]string{}
	for _, l := range links {
		if l.IsPrimary {
			leads[l.UserID] = l.LeadID
		}
	}
	all := map[string]bool{}
	for id := range people {
		for ; id != "" && !all[id]; id = leads[id] {
			all[id] = true
		}
	}

	return all
}

// orgChart builds the chart of a scope as the viewer sees it
func (d *Service) orgChart(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool) (*orgChart, error) {
	links, err := reportingLinks(ctx, d.DB, scope.OrganizationID)
	if err != nil {
		return nil, err
	}
	links = activeLinks(links)
	viewable, err := structureViewable(ctx, d.DB, scope.OrganizationID, viewerID, globalAdmin, links)
	if err != nil {
		return nil, err
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name,
			CASE
				WHEN NULLIF($3::text, '') IS NOT NULL THEN EXISTS (SELECT 1 FROM thunderdome.active_team_user tu
					WHERE tu.team_id = NULLIF($3, '')::uuid AND tu.user_id = u.id)
				WHEN NULLIF($2::text, '') IS NOT NULL THEN EXISTS (SELECT 1 FROM thunderdome.active_department_user du
						WHERE du.department_id = NULLIF($2, '')::uuid AND du.user_id = u.id)
					OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu
						JOIN thunderdome.team t ON t.id = tu.team_id
						WHERE t.department_id = NULLIF($2, '')::uuid AND tu.user_id = u.id)
				ELSE TRUE
			END
		FROM thunderdome.active_organization_user ou
		JOIN thunderdome.users u ON u.id = ou.user_id
		WHERE ou.organization_id = $1;`,
		scope.OrganizationID, scope.DepartmentID, scope.TeamID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization tree members query error: %v", err)
	}
	defer rows.Close()

	names := map[string]string{}
	inScope := map[string]bool{}
	for rows.Next() {
		var id, name string
		var scoped bool
		if err := rows.Scan(&id, &name, &scoped); err != nil {
			return nil, fmt.Errorf("organization tree members scan error: %v", err)
		}
		names[id] = name
		if scoped {
			inScope[id] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization tree members rows error: %v", err)
	}

	chart := &orgChart{shown: map[string]string{}, scoped: inScope, links: links}
	for id := range withLineAbove(inScope, links) {
		if name, member := names[id]; member && (viewable == nil || viewable[id]) {
			chart.shown[id] = name
		}
	}

	return chart, nil
}

// OrganizationTreeBranch gets a page of one branch of a scope's org chart: its top when parent is empty, the people
// without a reporting link, or the reports of a person
func (d *Service) OrganizationTreeBranch(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool, parent string, offset int) (*thunderdome.OrganizationTreeBranch, error) {
	chart, err := d.orgChart(ctx, scope, viewerID, globalAdmin)
	if err != nil {
		return nil, err
	}

	ids, secondary := chart.branch(parent)
	branch := &thunderdome.OrganizationTreeBranch{Nodes: make([]*thunderdome.OrganizationTreeNode, 0), Total: len(ids)}
	if parent == "" {
		unassigned, _ := chart.branch(thunderdome.OrganizationTreeUnassigned)
		branch.UnassignedTotal = len(unassigned)
	}
	ids = ids[min(offset, len(ids)):]
	ids = ids[:min(thunderdome.OrganizationTreePageSize, len(ids))]
	if len(ids) == 0 {
		return branch, nil
	}

	// what each person shares is read as the organization's directory shows it
	entries, err := d.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: scope.OrganizationID},
		thunderdome.DirectoryFilter{IDs: ids})
	if err != nil {
		return nil, err
	}
	byID := map[string]*thunderdome.DirectoryEntry{}
	for _, e := range entries {
		byID[e.ID] = e
	}

	roles := map[string][]string{}
	rows, err := d.DB.QueryContext(ctx,
		`SELECT ur.user_id, r.name FROM thunderdome.organization_user_role ur
		JOIN thunderdome.organization_role r ON r.id = ur.role_id
		WHERE ur.organization_id = $1 AND ur.user_id = ANY($2::text[]::uuid[])
		ORDER BY ur.is_primary DESC, r.position, lower(r.name);`,
		scope.OrganizationID, ids,
	)
	if err != nil {
		return nil, fmt.Errorf("organization tree roles query error: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var userID, name string
		if err := rows.Scan(&userID, &name); err != nil {
			return nil, fmt.Errorf("organization tree roles scan error: %v", err)
		}
		roles[userID] = append(roles[userID], name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization tree roles rows error: %v", err)
	}

	for _, id := range ids {
		entry, ok := byID[id]
		if !ok {
			continue
		}
		node := &thunderdome.OrganizationTreeNode{
			DirectoryEntry: *entry,
			Roles:          append([]string{}, roles[id]...),
			Leads:          make([]thunderdome.OrganizationTreeLead, 0),
			ReportCount:    len(chart.reports(id)),
			Secondary:      secondary[id],
		}
		for _, l := range chart.links {
			if _, shown := chart.shown[l.LeadID]; shown && l.UserID == id {
				node.Leads = append(node.Leads, thunderdome.OrganizationTreeLead{
					ID: l.LeadID, Name: l.LeadName, RoleName: l.RoleName, RoleKind: l.RoleKind, IsPrimary: l.IsPrimary,
				})
			}
		}
		branch.Nodes = append(branch.Nodes, node)
	}

	return branch, nil
}

// OrganizationTreePath gets the people from the top of a scope's org chart down to userID, empty when they aren't in it
func (d *Service) OrganizationTreePath(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool, userID string) ([]string, error) {
	chart, err := d.orgChart(ctx, scope, viewerID, globalAdmin)
	if err != nil {
		return nil, err
	}

	return chart.path(userID), nil
}
