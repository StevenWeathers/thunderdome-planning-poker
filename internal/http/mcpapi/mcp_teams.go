package mcpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// the tools below only read, agents don't take part in voting, retros or storyboards

type mcpTeamPageInput struct {
	TeamID string `json:"teamId,omitempty" jsonschema:"only those of this team, otherwise those the person is in"`
	Limit  int    `json:"limit,omitempty" jsonschema:"most to return, defaults to 20"`
	Offset int    `json:"offset,omitempty" jsonschema:"how many to skip"`
}

type mcpGameInput struct {
	GameID string `json:"gameId" jsonschema:"the Planning Poker game ID"`
}

type mcpSprintReviewInput struct {
	ReviewID string `json:"reviewId" jsonschema:"the Sprint Review ID"`
}

type mcpRetroInput struct {
	RetroID string `json:"retroId" jsonschema:"the retro ID"`
}

type mcpStoryboardInput struct {
	StoryboardID string `json:"storyboardId" jsonschema:"the storyboard ID"`
}

type mcpOrganizationInput struct {
	OrganizationID string `json:"organizationId" jsonschema:"the organization ID"`
}

type mcpListTeamsInput struct {
	OrganizationID string `json:"organizationId,omitempty" jsonschema:"only the teams of this organization that aren't in a department"`
	DepartmentID   string `json:"departmentId,omitempty" jsonschema:"only the teams of this department, which needs organizationId"`
	Limit          int    `json:"limit,omitempty" jsonschema:"most teams to return, defaults to 20"`
	Offset         int    `json:"offset,omitempty" jsonschema:"teams to skip"`
}

type mcpCheckinsInput struct {
	TeamID   string `json:"teamId" jsonschema:"the team ID"`
	Date     string `json:"date,omitempty" jsonschema:"the day as YYYY-MM-DD, today when left out"`
	Timezone string `json:"timezone,omitempty" jsonschema:"timezone name such as America/New_York, the team's check-in timezone when left out"`
}

type mcpHealthCheckInput struct {
	TeamID        string `json:"teamId" jsonschema:"the team ID"`
	HealthCheckID string `json:"healthCheckId" jsonschema:"the health check ID"`
}

type mcpHealthChecksInput struct {
	TeamID string `json:"teamId" jsonschema:"the team ID"`
	Limit  int    `json:"limit,omitempty" jsonschema:"most health checks to return, newest first, defaults to 20"`
	Offset int    `json:"offset,omitempty" jsonschema:"health checks to skip"`
}

// scoped lists what the person is in, or only what one team has when it is given
func (c *mcpCaller) scoped(
	ctx context.Context, userPath string, teamPath string, in mcpTeamPageInput,
) (*mcp.CallToolResult, any, error) {
	path := "/users/" + url.PathEscape(c.userID) + userPath
	if in.TeamID != "" {
		path = "/teams/" + url.PathEscape(in.TeamID) + teamPath
	}

	return mcpText(c.call(ctx, http.MethodGet, path, pageQuery(in.Limit, in.Offset), nil))
}

// addCollaborationTools adds the read only tools for Planning Poker games, retrospectives, storyboards, organizations, teams, check-ins
// and health checks, for the features the instance has on
func (c *mcpCaller) addCollaborationTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	if c.config.FeaturePoker {
		mcp.AddTool(server, &mcp.Tool{
			Name: "list_poker_games",
			Description: "List Planning Poker (estimation) games the person is in, or those of one team, with the IDs " +
				"get_poker_game takes",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTeamPageInput) (*mcp.CallToolResult, any, error) {
			return c.scoped(ctx, "/battles", "/battles", in)
		})
		mcp.AddTool(server, &mcp.Tool{
			Name:        "get_poker_game",
			Description: "Get one Planning Poker game: its stories, their votes and estimates, and who played",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpGameInput) (*mcp.CallToolResult, any, error) {
			return mcpText(c.call(ctx, http.MethodGet, "/battles/"+url.PathEscape(in.GameID), nil, nil))
		})
	}

	if c.config.FeatureRetro {
		mcp.AddTool(server, &mcp.Tool{
			Name: "list_retros",
			Description: "List retrospectives (retros) the person is in, or those of one team, with the IDs get_retro " +
				"takes",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTeamPageInput) (*mcp.CallToolResult, any, error) {
			return c.scoped(ctx, "/retros", "/retros", in)
		})
		mcp.AddTool(server, &mcp.Tool{
			Name: "get_retro",
			Description: "Get one retrospective: what people raised, such as what went well or needs improving, with " +
				"groups, votes and action items",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpRetroInput) (*mcp.CallToolResult, any, error) {
			return mcpText(c.call(ctx, http.MethodGet, "/retros/"+url.PathEscape(in.RetroID), nil, nil))
		})
	}

	if c.config.FeatureSprintReview {
		mcp.AddTool(server, &mcp.Tool{
			Name: "list_sprint_reviews",
			Description: "List Sprint Reviews (sprint demos) the person can open, or those of one team, with the IDs " +
				"get_sprint_review takes",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTeamPageInput) (*mcp.CallToolResult, any, error) {
			return c.scoped(ctx, "/sprint-reviews", "/sprint-reviews", in)
		})
		mcp.AddTool(server, &mcp.Tool{
			Name: "get_sprint_review",
			Description: "Get one Sprint Review: what was shown and by whom, the stakeholder feedback, notes, action items " +
				"and attendees",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpSprintReviewInput) (*mcp.CallToolResult, any, error) {
			return mcpText(c.call(ctx, http.MethodGet, "/sprint-reviews/"+url.PathEscape(in.ReviewID), nil, nil))
		})
	}

	if c.config.FeatureStoryboard {
		mcp.AddTool(server, &mcp.Tool{
			Name: "list_storyboards",
			Description: "List Story Mapping storyboards the person is in, or those of one team, with the IDs " +
				"get_storyboard takes",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTeamPageInput) (*mcp.CallToolResult, any, error) {
			return c.scoped(ctx, "/storyboards", "/storyboards", in)
		})
		mcp.AddTool(server, &mcp.Tool{
			Name:        "get_storyboard",
			Description: "Get one Story Mapping storyboard with its goals, columns and stories",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpStoryboardInput) (*mcp.CallToolResult, any, error) {
			return mcpText(c.call(ctx, http.MethodGet, "/storyboards/"+url.PathEscape(in.StoryboardID), nil, nil))
		})
	}

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_organizations", Description: "List the organizations (companies) the person belongs to, with their IDs", Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTeamPageInput) (*mcp.CallToolResult, any, error) {
		return mcpText(c.call(ctx, http.MethodGet, "/users/"+url.PathEscape(c.userID)+"/organizations",
			pageQuery(in.Limit, in.Offset), nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_departments", Description: "List the departments of an organization, with their IDs", Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpOrganizationInput) (*mcp.CallToolResult, any, error) {
		return mcpText(c.call(ctx, http.MethodGet,
			"/organizations/"+url.PathEscape(in.OrganizationID)+"/departments", nil, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_teams",
		Description: "List the teams the person is in, with their IDs, or all the teams of an organization or of one " +
			"of its departments",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpListTeamsInput) (*mcp.CallToolResult, any, error) {
		path := "/users/" + url.PathEscape(c.userID) + "/teams"
		switch {
		case in.DepartmentID != "" && in.OrganizationID == "":
			return nil, nil, errors.New("organizationId is needed with departmentId")
		case in.DepartmentID != "":
			path = "/organizations/" + url.PathEscape(in.OrganizationID) + "/departments/" +
				url.PathEscape(in.DepartmentID) + "/teams"
		case in.OrganizationID != "":
			path = "/organizations/" + url.PathEscape(in.OrganizationID) + "/teams"
		}

		return mcpText(c.call(ctx, http.MethodGet, path, pageQuery(in.Limit, in.Offset), nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_team_checkins",
		Description: "Get a team's check-ins (daily standup) for a day, today when no date is given: what members did, " +
			"plan to do and are blocked by",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpCheckinsInput) (*mcp.CallToolResult, any, error) {
		query := url.Values{}
		if date := strings.TrimSpace(in.Date); date != "" {
			query.Set("date", date)
		}
		if zone := strings.TrimSpace(in.Timezone); zone != "" {
			query.Set("tz", zone)
		}

		return mcpText(c.call(ctx, http.MethodGet, "/teams/"+url.PathEscape(in.TeamID)+"/checkins", query, nil))
	})

	c.addTeamReportTool(server)

	if c.config.FeatureHealthCheck {
		mcp.AddTool(server, &mcp.Tool{
			Name:        "list_team_health_checks",
			Description: "List a team's health checks (morale surveys), newest first",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpHealthChecksInput) (*mcp.CallToolResult, any, error) {
			return mcpText(c.call(ctx, http.MethodGet, "/teams/"+url.PathEscape(in.TeamID)+"/health-checks",
				pageQuery(in.Limit, in.Offset), nil))
		})
		mcp.AddTool(server, &mcp.Tool{
			Name: "get_team_health_check",
			Description: "Get one of a team's health checks, with the person's own answers and, once it is closed with " +
				"enough responses, the anonymous results",
			Annotations: readOnly,
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpHealthCheckInput) (*mcp.CallToolResult, any, error) {
			return mcpText(c.call(ctx, http.MethodGet,
				"/teams/"+url.PathEscape(in.TeamID)+"/health-checks/"+url.PathEscape(in.HealthCheckID), nil, nil))
		})
	}
}
