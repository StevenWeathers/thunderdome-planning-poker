package mcpapi

import (
	"net/http"
	"slices"
	"sort"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mcpRecorder answers every REST call with an empty list and keeps what was asked
type mcpRecorder struct {
	method string
	path   string
	query  string
	key    string
}

func (m *mcpRecorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.method, m.path, m.query, m.key = r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get(access.APIKeyHeader)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"success":true,"data":[],"meta":{}}`))
}

func mcpDirectSession(t *testing.T, config *Config, router http.Handler) *mcp.ClientSession {
	t.Helper()
	caller := &mcpCaller{router: router, prefix: "", apiKey: mcpTestKey, userID: ownerUserID, config: config}
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := caller.mcpServer().Connect(t.Context(), serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	return session
}

func TestMCPCollaborationTools(t *testing.T) {
	const (
		teamID = "11111111-1111-4111-8111-111111111111"
		orgID  = "22222222-2222-4222-8222-222222222222"
		deptID = "33333333-3333-4333-8333-333333333333"
		gameID = "44444444-4444-4444-8444-444444444444"
	)
	all := &Config{FeaturePoker: true, FeatureRetro: true, FeatureSprintReview: true, FeatureStoryboard: true,
		FeatureHealthCheck: true}
	tests := []struct {
		name  string
		tool  string
		args  map[string]any
		path  string
		query string
	}{
		{"user's poker games", "list_poker_games", map[string]any{}, "/api/users/" + ownerUserID + "/battles", "limit=20"},
		{"team's poker games", "list_poker_games", map[string]any{"teamId": teamID, "limit": 5, "offset": 10},
			"/api/teams/" + teamID + "/battles", "limit=5&offset=10"},
		{"a poker game", "get_poker_game", map[string]any{"gameId": gameID}, "/api/battles/" + gameID, ""},
		{"user's retros", "list_retros", map[string]any{}, "/api/users/" + ownerUserID + "/retros", "limit=20"},
		{"team's retros", "list_retros", map[string]any{"teamId": teamID}, "/api/teams/" + teamID + "/retros", "limit=20"},
		{"team's sprint reviews", "list_sprint_reviews", map[string]any{"teamId": teamID}, "/api/teams/" + teamID + "/sprint-reviews", "limit=20"},
		{"a sprint review", "get_sprint_review", map[string]any{"reviewId": gameID}, "/api/sprint-reviews/" + gameID, ""},
		{"a retro", "get_retro", map[string]any{"retroId": gameID}, "/api/retros/" + gameID, ""},
		{"user's storyboards", "list_storyboards", map[string]any{}, "/api/users/" + ownerUserID + "/storyboards",
			"limit=20"},
		{"team's storyboards", "list_storyboards", map[string]any{"teamId": teamID},
			"/api/teams/" + teamID + "/storyboards", "limit=20"},
		{"a storyboard", "get_storyboard", map[string]any{"storyboardId": gameID}, "/api/storyboards/" + gameID, ""},
		{"organizations", "list_organizations", map[string]any{}, "/api/users/" + ownerUserID + "/organizations",
			"limit=20"},
		{"departments", "list_departments", map[string]any{"organizationId": orgID},
			"/api/organizations/" + orgID + "/departments", ""},
		{"user's teams", "list_teams", map[string]any{}, "/api/users/" + ownerUserID + "/teams", "limit=20"},
		{"organization teams", "list_teams", map[string]any{"organizationId": orgID},
			"/api/organizations/" + orgID + "/teams", "limit=20"},
		{"department teams", "list_teams", map[string]any{"organizationId": orgID, "departmentId": deptID},
			"/api/organizations/" + orgID + "/departments/" + deptID + "/teams", "limit=20"},
		{"today's checkins", "get_team_checkins", map[string]any{"teamId": teamID},
			"/api/teams/" + teamID + "/checkins", ""},
		{"checkins by date", "get_team_checkins",
			map[string]any{"teamId": teamID, "date": "2026-03-04", "timezone": "America/New_York"},
			"/api/teams/" + teamID + "/checkins", "date=2026-03-04&tz=America%2FNew_York"},
		{"health checks", "list_team_health_checks", map[string]any{"teamId": teamID},
			"/api/teams/" + teamID + "/health-checks", "limit=20"},
		{"a health check", "get_team_health_check", map[string]any{"teamId": teamID, "healthCheckId": gameID},
			"/api/teams/" + teamID + "/health-checks/" + gameID, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &mcpRecorder{}
			session := mcpDirectSession(t, all, rec)

			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tt.tool, Arguments: tt.args})

			require.NoError(t, err)
			assert.False(t, result.IsError, mcpText0(t, result))
			assert.Equal(t, http.MethodGet, rec.method)
			assert.Equal(t, tt.path, rec.path)
			assert.Equal(t, tt.query, rec.query)
			assert.Equal(t, mcpTestKey, rec.key)
		})
	}

	t.Run("a department needs its organization", func(t *testing.T) {
		rec := &mcpRecorder{}
		session := mcpDirectSession(t, all, rec)

		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "list_teams", Arguments: map[string]any{"departmentId": deptID},
		})

		require.NoError(t, err)
		assert.True(t, result.IsError)
		assert.Empty(t, rec.path)
	})
}

func TestMCPToolsFollowFeatures(t *testing.T) {
	names := func(config *Config) []string {
		tools, err := mcpDirectSession(t, config, &mcpRecorder{}).ListTools(t.Context(), nil)
		require.NoError(t, err)
		list := make([]string, 0, len(tools.Tools))
		for _, tool := range tools.Tools {
			list = append(list, tool.Name)
		}
		sort.Strings(list)

		return list
	}
	always := []string{
		"get_team_checkins", "get_team_report", "list_departments", "list_organizations", "list_teams",
	}
	projects := []string{
		"create_work_item", "get_project_options", "get_work_item", "list_projects", "list_work_items",
		"update_work_item", "get_project", "find_work_items", "get_sprints", "get_releases", "get_project_report",
		"get_work_item_history", "list_project_updates", "add_acceptance_criterion", "update_acceptance_criterion",
		"get_objectives", "get_initiatives", "get_services", "get_incident",
		"list_test_folders", "list_test_cases", "get_test_case", "create_test_case", "update_test_case",
		"link_test_case", "list_test_plans", "get_test_plan", "create_test_plan", "create_test_run", "get_test_run",
		"get_test_run_case", "record_test_result",
	}

	assert.Equal(t, always, names(&Config{}))

	withProjects := names(&Config{FeatureProject: true})
	assert.ElementsMatch(t, append(slices.Clone(always), projects...), withProjects)

	assert.ElementsMatch(t, append(slices.Clone(always), "list_diagrams", "get_diagram", "create_diagram",
		"create_diagram_from_sql"), names(&Config{FeatureDiagram: true}))
	assert.ElementsMatch(t, append(slices.Clone(always), "list_sketchboards", "get_sketchboard"),
		names(&Config{FeatureSketchboard: true}))
	assert.ElementsMatch(t, append(slices.Clone(always), "list_poker_games", "get_poker_game"),
		names(&Config{FeaturePoker: true}))
	assert.ElementsMatch(t, append(slices.Clone(always), "list_retros", "get_retro"),
		names(&Config{FeatureRetro: true}))
	assert.ElementsMatch(t, append(slices.Clone(always), "list_sprint_reviews", "get_sprint_review"),
		names(&Config{FeatureSprintReview: true}))
	assert.ElementsMatch(t, append(slices.Clone(always), "list_storyboards", "get_storyboard"),
		names(&Config{FeatureStoryboard: true}))
	assert.ElementsMatch(t, append(slices.Clone(always), "list_team_health_checks", "get_team_health_check"),
		names(&Config{FeatureHealthCheck: true}))
	assert.ElementsMatch(t, append(slices.Clone(always), "search_wiki", "list_wiki_pages", "get_wiki_page",
		"create_wiki_page", "update_wiki_page"),
		names(&Config{FeatureWiki: true}))
}

func TestMCPInsightTools(t *testing.T) {
	const (
		projectID = "11111111-1111-4111-8111-111111111111"
		sprintID  = "22222222-2222-4222-8222-222222222222"
		teamID    = "33333333-3333-4333-8333-333333333333"
		typeID    = "44444444-4444-4444-8444-444444444444"
	)
	all := &Config{FeatureProject: true, FeatureRetro: true}
	project := "/api/projects/" + projectID
	tests := []struct {
		name  string
		tool  string
		args  map[string]any
		path  string
		query string
	}{
		{"project updates", "list_project_updates", map[string]any{"projectId": projectID}, project + "/updates", ""},
		{"a work item's history", "get_work_item_history",
			map[string]any{"projectId": projectID, "itemId": sprintID, "limit": 5},
			project + "/items/" + sprintID + "/history", "limit=5"},
		{"searches work items", "find_work_items", map[string]any{"query": " login "},
			"/api/users/" + ownerUserID + "/item-search", "limit=20&q=login"},
		{"lists the person's work items", "find_work_items", map[string]any{"view": "watching", "includeDone": true},
			"/api/users/" + ownerUserID + "/work-items", "done=true&limit=20&view=watching"},
		{"blocked work items", "list_work_items", map[string]any{"projectId": projectID, "blocked": true},
			project + "/blocked-items", ""},
		{"sprints", "get_sprints", map[string]any{"projectId": projectID}, project + "/sprints", ""},
		{"a sprint", "get_sprints", map[string]any{"projectId": projectID, "sprintId": sprintID},
			project + "/sprints/" + sprintID, ""},
		{"releases", "get_releases", map[string]any{"projectId": projectID}, project + "/releases", ""},
		{"velocity", "get_project_report", map[string]any{"projectId": projectID, "report": "velocity"},
			project + "/velocity", ""},
		{"cycle time", "get_project_report",
			map[string]any{"projectId": projectID, "report": "cycle_time", "days": 30, "typeId": typeID},
			project + "/cycle-time", "days=30&typeId=" + typeID},
		{"card ages", "get_project_report", map[string]any{"projectId": projectID, "report": "card_ages"},
			project + "/card-ages", ""},
		{"work summary", "get_project_report", map[string]any{"projectId": projectID, "report": "work_summary"},
			project + "/work-summary", ""},
		{"epic timeline", "get_project_report", map[string]any{"projectId": projectID, "report": "epic_timeline"},
			project + "/epic-timeline", ""},
		{"sprint report", "get_project_report",
			map[string]any{"projectId": projectID, "report": "sprint_report", "sprintId": sprintID},
			project + "/sprints/" + sprintID + "/report", ""},
		{"sprint burndown", "get_project_report",
			map[string]any{"projectId": projectID, "report": "sprint_burndown", "sprintId": sprintID, "utcOffsetMinutes": -300},
			project + "/sprints/" + sprintID + "/burndown", "offset=-300"},
		{"team metrics", "get_team_report", map[string]any{"teamId": teamID, "report": "metrics"},
			"/api/teams/" + teamID + "/metrics", ""},
		{"retro trends", "get_team_report", map[string]any{"teamId": teamID, "report": "retro_trends", "limit": 5},
			"/api/teams/" + teamID + "/retro-trends", "limit=5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &mcpRecorder{}
			session := mcpDirectSession(t, all, rec)

			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tt.tool, Arguments: tt.args})

			require.NoError(t, err)
			assert.False(t, result.IsError, mcpText0(t, result))
			assert.Equal(t, http.MethodGet, rec.method)
			assert.Equal(t, tt.path, rec.path)
			assert.Equal(t, tt.query, rec.query)
		})
	}

	refused := []struct {
		name   string
		config *Config
		tool   string
		args   map[string]any
	}{
		{"an unknown report", all, "get_project_report", map[string]any{"projectId": projectID, "report": "mood"}},
		{"a sprint report without its sprint", all, "get_project_report",
			map[string]any{"projectId": projectID, "report": "sprint_report"}},
		{"an unknown view", all, "find_work_items", map[string]any{"view": "everyone's"}},
		{"retro trends with retros off", &Config{FeatureProject: true}, "get_team_report",
			map[string]any{"teamId": teamID, "report": "retro_trends"}},
		{"a work item without an ID or key", all, "get_work_item", map[string]any{"projectId": projectID}},
		{"a work item with an ID and a key", all, "get_work_item",
			map[string]any{"projectId": projectID, "itemId": sprintID, "itemKey": "PROJ-1"}},
	}
	for _, tt := range refused {
		t.Run("refuses "+tt.name, func(t *testing.T) {
			rec := &mcpRecorder{}
			session := mcpDirectSession(t, tt.config, rec)

			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tt.tool, Arguments: tt.args})

			require.NoError(t, err)
			assert.True(t, result.IsError)
			assert.Empty(t, rec.path)
		})
	}
}

// mcpPathRecorder answers each path with its own body and keeps every path asked for
type mcpPathRecorder struct {
	bodies map[string]string
	paths  []string
}

func (m *mcpPathRecorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.paths = append(m.paths, r.URL.Path)
	w.Header().Set("Content-Type", "application/json")
	body, ok := m.bodies[r.URL.Path]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		body = `{"success":false,"error":"NOT_FOUND"}`
	}
	_, _ = w.Write([]byte(body))
}

func TestMCPGetWorkItemExtras(t *testing.T) {
	const (
		projectID = "11111111-1111-4111-8111-111111111111"
		movedTo   = "55555555-5555-4555-8555-555555555555"
		itemID    = "22222222-2222-4222-8222-222222222222"
	)
	config := &Config{FeatureProject: true}
	item := "/api/projects/" + movedTo + "/items/" + itemID
	bodies := map[string]string{
		"/api/projects/" + projectID + "/item-keys/PROJ-12": `{"data":{"projectId":"` + movedTo + `","itemId":"` + itemID + `"}}`,
		item:                          `{"data":{"title":"Fix login"}}`,
		item + "/comments":            `{"data":[{"comment":"hi"}]}`,
		item + "/links":               `{"data":[]}`,
		item + "/acceptance-criteria": `{"data":[{"text":"Works"}]}`,
		item + "/objectives":          `{"data":[]}`,
		item + "/initiatives":         `{"data":[]}`,
	}

	t.Run("follows a key to where the item is now, with its comments and links", func(t *testing.T) {
		rec := &mcpPathRecorder{bodies: bodies}
		session := mcpDirectSession(t, config, rec)

		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "get_work_item", Arguments: map[string]any{"projectId": projectID, "itemKey": "PROJ-12"},
		})

		require.NoError(t, err)
		require.False(t, result.IsError, mcpText0(t, result))
		assert.Equal(t, []string{
			"/api/projects/" + projectID + "/item-keys/PROJ-12", item, item + "/comments", item + "/links",
			item + "/acceptance-criteria", item + "/objectives", item + "/initiatives",
		}, rec.paths)
		text := mcpText0(t, result)
		assert.Contains(t, text, `"item":{"data":{"title":"Fix login"}}`)
		assert.Contains(t, text, `"comments":{"data":[{"comment":"hi"}]}`)
		assert.Contains(t, text, `"links"`)
		assert.Contains(t, text, `"acceptanceCriteria":{"data":[{"text":"Works"}]}`)
	})

	t.Run("reports which part failed", func(t *testing.T) {
		partial := map[string]string{item: bodies[item]}
		session := mcpDirectSession(t, config, &mcpPathRecorder{bodies: partial})

		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "get_work_item", Arguments: map[string]any{"projectId": movedTo, "itemId": itemID},
		})

		require.NoError(t, err)
		assert.True(t, result.IsError)
		assert.Contains(t, mcpText0(t, result), "comments")
	})
}

func TestMCPGetProjectExtras(t *testing.T) {
	const projectID = "11111111-1111-4111-8111-111111111111"
	base := "/api/projects/" + projectID
	rec := &mcpPathRecorder{bodies: map[string]string{
		base: `{"data":{"name":"Apollo"}}`, base + "/users": `{"data":[]}`, base + "/labels": `{"data":[]}`,
		base + "/assignable-users": `{"data":[]}`,
	}}
	session := mcpDirectSession(t, &Config{FeatureProject: true}, rec)

	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
		Name: "get_project", Arguments: map[string]any{"projectId": projectID},
	})

	require.NoError(t, err)
	require.False(t, result.IsError, mcpText0(t, result))
	assert.Equal(t, []string{base, base + "/users", base + "/assignable-users", base + "/labels"}, rec.paths)
	assert.Contains(t, mcpText0(t, result), `"project":{"data":{"name":"Apollo"}}`)
}
