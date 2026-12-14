package http

import (
	"net/http"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPWikiTools(t *testing.T) {
	const (
		projectID = "11111111-1111-4111-8111-111111111111"
		orgID     = "22222222-2222-4222-8222-222222222222"
		deptID    = "33333333-3333-4333-8333-333333333333"
		teamID    = "44444444-4444-4444-8444-444444444444"
		pageID    = "55555555-5555-4555-8555-555555555555"
	)
	config := &Config{FeatureWiki: true, FeatureProject: true}
	tests := []struct {
		name  string
		tool  string
		args  map[string]any
		path  string
		query string
	}{
		{"search", "search_wiki", map[string]any{"query": " release notes "},
			"/api/users/" + ownerUserID + "/wiki-search", "limit=20&q=release+notes"},
		{"a project's pages", "list_wiki_pages", map[string]any{"projectId": projectID},
			"/api/projects/" + projectID + "/wiki/pages", ""},
		{"a department's pages", "list_wiki_pages", map[string]any{"organizationId": orgID, "departmentId": deptID},
			"/api/organizations/" + orgID + "/departments/" + deptID + "/wiki/pages", ""},
		// a search result names everything above the owner too
		{"a team's page", "get_wiki_page",
			map[string]any{"teamId": teamID, "departmentId": deptID, "organizationId": orgID, "pageId": pageID},
			"/api/teams/" + teamID + "/wiki/pages/" + pageID, ""},
		{"an organization's page", "get_wiki_page", map[string]any{"organizationId": orgID, "pageId": pageID},
			"/api/organizations/" + orgID + "/wiki/pages/" + pageID, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &mcpRecorder{}
			result, err := mcpDirectSession(t, config, rec).CallTool(t.Context(),
				&mcp.CallToolParams{Name: tt.tool, Arguments: tt.args})

			require.NoError(t, err)
			assert.False(t, result.IsError, mcpText0(t, result))
			assert.Equal(t, http.MethodGet, rec.method)
			assert.Equal(t, tt.path, rec.path)
			assert.Equal(t, tt.query, rec.query)
			assert.Equal(t, mcpTestKey, rec.key)
		})
	}

	for name, args := range map[string]map[string]any{
		"no owner":                              {},
		"a department without its organization": {"departmentId": deptID},
	} {
		t.Run(name+" is refused", func(t *testing.T) {
			rec := &mcpRecorder{}
			result, err := mcpDirectSession(t, config, rec).CallTool(t.Context(),
				&mcp.CallToolParams{Name: "list_wiki_pages", Arguments: args})

			require.NoError(t, err)
			assert.True(t, result.IsError)
			assert.Empty(t, rec.path)
		})
	}

	t.Run("a project's wiki isn't read where projects are off", func(t *testing.T) {
		rec := &mcpRecorder{}
		result, err := mcpDirectSession(t, &Config{FeatureWiki: true}, rec).CallTool(t.Context(),
			&mcp.CallToolParams{Name: "list_wiki_pages", Arguments: map[string]any{"projectId": projectID}})

		require.NoError(t, err)
		assert.True(t, result.IsError)
		assert.Empty(t, rec.path)
	})
}
