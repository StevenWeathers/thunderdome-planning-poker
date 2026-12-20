package mcpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// the tools below only read. Where one question has several answers, such as a report, one tool takes an option
// instead of the agent being offered a tool for each

type mcpGetProjectInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
}

type mcpFindItemsInput struct {
	Query       string `json:"query,omitempty" jsonschema:"words to search for across the projects the person can open, when left out the person's own items are listed"`
	View        string `json:"view,omitempty" jsonschema:"without a query, which of the person's items: assigned (default), reported or watching"`
	IncludeDone bool   `json:"includeDone,omitempty" jsonschema:"without a query, also list finished items"`
	Limit       int    `json:"limit,omitempty" jsonschema:"most items to return, defaults to 20"`
	Offset      int    `json:"offset,omitempty" jsonschema:"items to skip"`
}

type mcpSprintsInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
	SprintID  string `json:"sprintId,omitempty" jsonschema:"one sprint, otherwise all of the project's sprints are listed"`
}

type mcpReleasesInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
	ReleaseID string `json:"releaseId,omitempty" jsonschema:"one release, otherwise all of the project's releases are listed"`
}

type mcpProjectReportInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
	Report    string `json:"report" jsonschema:"velocity, cycle_time, card_ages, work_summary, epic_timeline, sprint_report, sprint_burndown, forecast, tech_debt, incidents, traceability or dependencies"`
	SprintID  string `json:"sprintId,omitempty" jsonschema:"the sprint, needed by sprint_report and sprint_burndown"`
	Days      int    `json:"days,omitempty" jsonschema:"how far back to look: for cycle_time and forecast 30, 90 (default) or 180, for incidents up to 730"`
	TypeID    string `json:"typeId,omitempty" jsonschema:"for cycle_time, only items of this type ID"`
	UTCOffset int    `json:"utcOffsetMinutes,omitempty" jsonschema:"for sprint_burndown, minutes the person's days are ahead of UTC"`
	ReleaseID string `json:"releaseId,omitempty" jsonschema:"for forecast and traceability, only this release"`
	Date      string `json:"date,omitempty" jsonschema:"for forecast, how many items are finished by this day, YYYY-MM-DD"`
	Items     int    `json:"items,omitempty" jsonschema:"for forecast, when this many items are finished"`
	Months    int    `json:"months,omitempty" jsonschema:"for tech_debt, how far back to look: 3, 6 (default) or 12"`
}

type mcpTeamReportInput struct {
	TeamID string `json:"teamId" jsonschema:"the team ID"`
	Report string `json:"report" jsonschema:"metrics, or retro_trends when Retrospectives are on"`
	Limit  int    `json:"limit,omitempty" jsonschema:"for retro_trends, how many completed retros to cover, 12 by default, 50 at most"`
}

var (
	// what a project and a work item are returned with, which is what an agent needs to act on them
	mcpProjectExtras = []mcpExtra{
		{"members", "/users"}, {"assignableUsers", "/assignable-users"}, {"labels", "/labels"},
	}
	mcpItemExtras = []mcpExtra{
		{"comments", "/comments"}, {"links", "/links"}, {"acceptanceCriteria", "/acceptance-criteria"},
		// the goals the item serves
		{"objectives", "/objectives"}, {"initiatives", "/initiatives"},
	}
	// the reports that need no more than the project
	mcpProjectReports = map[string]string{
		"velocity": "/velocity", "cycle_time": "/cycle-time", "card_ages": "/card-ages",
		"work_summary": "/work-summary", "epic_timeline": "/epic-timeline",
		"forecast": "/forecast", "tech_debt": "/tech-debt", "incidents": "/incidents/report",
		"traceability": "/traceability", "dependencies": "/dependency-graph",
	}
)

// mcpExtra is another route of a resource, answered with it under its name
type mcpExtra struct {
	name string
	path string
}

// withExtras returns what one call gave with what the extras gave, each under its name
func (c *mcpCaller) withExtras(
	ctx context.Context, main string, mainKey string, base string, extras []mcpExtra,
) (string, error) {
	combined := map[string]json.RawMessage{mainKey: json.RawMessage(main)}
	for _, extra := range extras {
		response, err := c.call(ctx, http.MethodGet, base+extra.path, nil, nil)
		if err != nil {
			return "", fmt.Errorf("%s: %w", extra.name, err)
		}
		combined[extra.name] = json.RawMessage(response)
	}
	out, err := json.Marshal(combined)
	if err != nil {
		return "", fmt.Errorf("combine responses: %w", err)
	}

	return string(out), nil
}

// addProjectInsightTools adds the read only tools for what a project holds and how it is going
func (c *mcpCaller) addProjectInsightTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_project",
		Description: "Get one project with its members, the users who can be assigned to its work items, and its " +
			"labels",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpGetProjectInput) (*mcp.CallToolResult, any, error) {
		base := "/projects/" + url.PathEscape(in.ProjectID)
		project, err := c.call(ctx, http.MethodGet, base, nil, nil)
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.withExtras(ctx, project, "project", base, mcpProjectExtras))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_project_updates",
		Description: "List the status updates people posted to a project, such as whether it is on track. For figures " +
			"use get_project_report",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpProjectInput) (*mcp.CallToolResult, any, error) {
		return mcpText(c.call(ctx, http.MethodGet, "/projects/"+url.PathEscape(in.ProjectID)+"/updates", nil, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "find_work_items",
		Description: "Search work items (tickets) by words across every project the person can open, or without words " +
			"list the person's own: assigned to them, reported by them or watched by them. To filter one " +
			"project by status, type or priority use list_work_items",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpFindItemsInput) (*mcp.CallToolResult, any, error) {
		base := "/users/" + url.PathEscape(c.userID)
		query := pageQuery(in.Limit, in.Offset)
		if words := strings.TrimSpace(in.Query); words != "" {
			query.Set("q", words)

			return mcpText(c.call(ctx, http.MethodGet, base+"/item-search", query, nil))
		}
		if !slices.Contains([]string{"", "assigned", "reported", "watching"}, in.View) {
			return nil, nil, errors.New("view is assigned, reported or watching")
		}
		if in.View != "" {
			query.Set("view", in.View)
		}
		if in.IncludeDone {
			query.Set("done", "true")
		}

		return mcpText(c.call(ctx, http.MethodGet, base+"/work-items", query, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_sprints",
		Description: "Get a project's sprints (iterations) with their progress, or one sprint. For a completed " +
			"sprint's outcome or a burndown use get_project_report",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpSprintsInput) (*mcp.CallToolResult, any, error) {
		path := "/projects/" + url.PathEscape(in.ProjectID) + "/sprints"
		if in.SprintID != "" {
			path += "/" + url.PathEscape(in.SprintID)
		}

		return mcpText(c.call(ctx, http.MethodGet, path, nil, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_releases",
		Description: "Get a project's releases (versions or milestones) with their progress, or one release",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpReleasesInput) (*mcp.CallToolResult, any, error) {
		path := "/projects/" + url.PathEscape(in.ProjectID) + "/releases"
		if in.ReleaseID != "" {
			path += "/" + url.PathEscape(in.ReleaseID)
		}

		return mcpText(c.call(ctx, http.MethodGet, path, nil, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_project_report",
		Description: "Get figures on how a project is going: velocity (the last completed sprints), cycle_time, " +
			"card_ages (how long items in progress have been going), work_summary (active items by status " +
			"category), epic_timeline (each epic's progress and what blocks it), forecast (when work will be done), " +
			"tech_debt, incidents (those of the project and how fast they were resolved), traceability " +
			"(requirements and the work covering them), dependencies (which items block which), sprint_report (a " +
			"completed sprint, needs sprintId) or sprint_burndown (a started sprint, needs sprintId)",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpProjectReportInput) (*mcp.CallToolResult, any, error) {
		base := "/projects/" + url.PathEscape(in.ProjectID)
		query := url.Values{}
		path, ok := mcpProjectReports[in.Report]
		switch {
		case in.Report == "sprint_report" || in.Report == "sprint_burndown":
			if in.SprintID == "" {
				return nil, nil, errors.New("sprintId is needed with " + in.Report)
			}
			path = "/sprints/" + url.PathEscape(in.SprintID) + "/" + strings.TrimPrefix(in.Report, "sprint_")
			if in.Report == "sprint_burndown" && in.UTCOffset != 0 {
				query.Set("offset", strconv.Itoa(in.UTCOffset))
			}
		case !ok:
			return nil, nil, errors.New("report is velocity, cycle_time, card_ages, work_summary, epic_timeline, " +
				"sprint_report, sprint_burndown, forecast, tech_debt, incidents, traceability or dependencies")
		case in.Report == "forecast":
			setQuery(query, "releaseId", in.ReleaseID)
			setQuery(query, "date", in.Date)
			setQuery(query, "days", positive(in.Days))
			setQuery(query, "items", positive(in.Items))
			setQuery(query, "typeId", in.TypeID)
		case in.Report == "tech_debt":
			setQuery(query, "months", positive(in.Months))
		case in.Report == "incidents":
			setQuery(query, "days", positive(in.Days))
		case in.Report == "traceability":
			setQuery(query, "releaseId", in.ReleaseID)
		case in.Report == "cycle_time":
			if in.Days > 0 {
				query.Set("days", strconv.Itoa(in.Days))
			}
			if in.TypeID != "" {
				query.Set("typeId", in.TypeID)
			}
		}

		return mcpText(c.call(ctx, http.MethodGet, base+path, query, nil))
	})
}

// teamReportDescription names the reports there are, and the tool for a project's where there are projects
func (c *mcpCaller) teamReportDescription() string {
	description := "Get figures on a team: metrics (how many members, Planning Poker games, retrospectives, storyboards and check-ins " +
		"it has)"
	if c.config.FeatureRetro {
		description += " or retro_trends (how its completed retros compare over time)"
	}
	if c.config.FeatureProject {
		description += ". For a project's velocity or progress use get_project_report"
	}

	return description
}

// addTeamReportTool adds the read only tool for how a team is doing over time
func (c *mcpCaller) addTeamReportTool(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_team_report",
		Description: c.teamReportDescription(),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTeamReportInput) (*mcp.CallToolResult, any, error) {
		base := "/teams/" + url.PathEscape(in.TeamID)
		switch {
		case in.Report == "metrics":
			return mcpText(c.call(ctx, http.MethodGet, base+"/metrics", nil, nil))
		case in.Report == "retro_trends" && c.config.FeatureRetro:
			query := url.Values{}
			if in.Limit > 0 {
				query.Set("limit", strconv.Itoa(in.Limit))
			}

			return mcpText(c.call(ctx, http.MethodGet, base+"/retro-trends", query, nil))
		}

		return nil, nil, errors.New("report is metrics, or retro_trends when Retrospectives are on")
	})
}

// setQuery sets a parameter that was given
func setQuery(query url.Values, name string, value string) {
	if value != "" {
		query.Set(name, value)
	}
}

// positive is a number that was given as a query parameter value
func positive(n int) string {
	if n <= 0 {
		return ""
	}

	return strconv.Itoa(n)
}
