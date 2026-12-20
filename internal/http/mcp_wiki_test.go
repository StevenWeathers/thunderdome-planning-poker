package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	wikidb "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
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

// mcpWikiStub keeps one page, and renders and converts it as the database service does
type mcpWikiStub struct {
	*wikiStub
	page     thunderdome.WikiPage
	render   *wikidb.Service
	parentID *string
}

func (s *mcpWikiStub) GetPage(context.Context, string, string) (*thunderdome.WikiPage, error) {
	page := s.page
	return &page, nil
}

func (s *mcpWikiStub) CreatePage(ctx context.Context, wikiID string, userID string, parentID *string,
	input thunderdome.WikiPageInput,
) (string, error) {
	s.parentID = parentID
	return s.wikiStub.CreatePage(ctx, wikiID, userID, parentID, input)
}

func (s *mcpWikiStub) RenderPage(input thunderdome.WikiPageInput) (string, []string, error) {
	return s.render.RenderPage(input)
}

func (s *mcpWikiStub) ToMarkdown(bodyHTML string) (string, []string, error) {
	return s.render.ToMarkdown(bodyHTML)
}

// mcpWikiSession connects the tools to the routes of a project's wiki, for someone with the role
func mcpWikiSession(t *testing.T, stub *mcpWikiStub, role string) *mcp.ClientSession {
	t.Helper()
	validate = validator.New()
	stub.render = &wikidb.Service{HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	svc := &wikiapi.Service{Guard: &access.Guard{Logger: otelzap.New(zap.NewNop())}, Config: &wikiapi.Config{},
		Logger: otelzap.New(zap.NewNop())}
	svc.WikiDataSvc = stub
	member := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), contextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, contextKeyUserType, thunderdome.RegisteredUserType)
			h(w, r.WithContext(context.WithValue(ctx, contextKeyUserProjectRole, role)))
		}
	}
	router := http.NewServeMux()
	svc.RegisterWikiRoutes(router, "/api/projects/{projectId}/wiki", "projectId", member, member)

	return mcpDirectSession(t, &Config{FeatureWiki: true, FeatureProject: true}, router)
}

func TestMCPWikiWrites(t *testing.T) {
	markdownPage := thunderdome.WikiPage{
		WikiPageSummary: thunderdome.WikiPageSummary{ID: testPageID, Title: "Runbook"},
		Format:          thunderdome.WikiFormatMarkdown, Markdown: "# Old", Version: 3,
	}
	richPage := thunderdome.WikiPage{
		WikiPageSummary: thunderdome.WikiPageSummary{ID: testPageID, Title: "Runbook"},
		Format:          thunderdome.WikiFormatRich, BodyHTML: "<p><strong>Old</strong></p>", Version: 3,
	}
	alignedPage := richPage
	alignedPage.BodyHTML = `<p class="ql-align-center">Old</p>`
	sanitizedAlignedPage := alignedPage
	sanitizedAlignedPage.BodyHTML = `<p style="text-align: center">Old</p>`

	call := func(t *testing.T, session *mcp.ClientSession, tool string, args map[string]any) (bool, string) {
		t.Helper()
		args["projectId"] = testProjectID
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
		require.NoError(t, err)

		return result.IsError, mcpText0(t, result)
	}

	t.Run("creates a Markdown page under another", func(t *testing.T) {
		stub := &mcpWikiStub{wikiStub: &wikiStub{wikiID: "w1"}, page: markdownPage}
		failed, text := call(t, mcpWikiSession(t, stub, "MEMBER"), "create_wiki_page",
			map[string]any{"title": " Decision ", "markdown": "a < b", "parentId": testPageID})

		require.False(t, failed, text)
		assert.Equal(t, "Decision", stub.input.Title)
		assert.Equal(t, thunderdome.WikiFormatMarkdown, stub.input.Format)
		assert.Equal(t, "a < b", stub.input.Markdown)
		require.NotNil(t, stub.parentID)
		assert.Equal(t, testPageID, *stub.parentID)
		// what was written isn't sent back
		assert.JSONEq(t, `{"id":"`+testPageID+`","parentId":null,"title":"Runbook","format":"markdown","version":3}`, text)
	})

	updates := []struct {
		name     string
		page     thunderdome.WikiPage
		args     map[string]any
		title    string
		markdown string
		bodyHTML string
	}{
		{"replaces the text of a Markdown page", markdownPage, map[string]any{"markdown": "# New"},
			"Runbook", "# New", ""},
		{"renames a Markdown page keeping its text", markdownPage, map[string]any{"title": "Playbook"},
			"Playbook", "# Old", ""},
		{"turns Markdown into the rich text of a rich text page", richPage, map[string]any{"markdown": "**New**"},
			"Runbook", "", "<p><strong>New</strong></p>"},
		{"renames a rich text page Markdown couldn't hold", sanitizedAlignedPage, map[string]any{"title": "Playbook"},
			"Playbook", "", sanitizedAlignedPage.BodyHTML},
	}
	for _, tt := range updates {
		t.Run(tt.name, func(t *testing.T) {
			stub := &mcpWikiStub{wikiStub: &wikiStub{wikiID: "w1"}, page: tt.page}
			tt.args["pageId"], tt.args["version"] = testPageID, 3
			failed, text := call(t, mcpWikiSession(t, stub, "MEMBER"), "update_wiki_page", tt.args)

			require.False(t, failed, text)
			assert.Equal(t, 3, stub.version)
			assert.Equal(t, tt.title, stub.input.Title)
			assert.Equal(t, tt.page.Format, stub.input.Format)
			assert.Equal(t, tt.markdown, stub.input.Markdown)
			assert.Equal(t, tt.bodyHTML, stub.input.BodyHTML)
		})
	}

	refused := []struct {
		name  string
		page  thunderdome.WikiPage
		role  string
		err   error
		args  map[string]any
		want  string
		calls int
	}{
		{"a rich text page Markdown would lose some of", alignedPage, "MEMBER", nil,
			map[string]any{"markdown": "New"}, "alignment", 0},
		{"Markdown a rich text page would lose some of", richPage, "MEMBER", nil,
			map[string]any{"markdown": "New[^1]\n\n[^1]: note"}, "footnotes", 0},
		{"a page saved since it was read", markdownPage, "MEMBER", thunderdome.ErrWikiPageChanged,
			map[string]any{"markdown": "New"}, "WIKI_PAGE_CHANGED", 1},
		{"a viewer", markdownPage, thunderdome.EntityViewerUserType, nil,
			map[string]any{"markdown": "New"}, "HTTP 403", 0},
		{"a change of nothing", markdownPage, "MEMBER", nil, map[string]any{}, "give title or markdown", 0},
	}
	for _, tt := range refused {
		t.Run("refuses "+tt.name, func(t *testing.T) {
			stub := &mcpWikiStub{wikiStub: &wikiStub{wikiID: "w1", err: tt.err}, page: tt.page}
			tt.args["pageId"], tt.args["version"] = testPageID, 3
			failed, text := call(t, mcpWikiSession(t, stub, tt.role), "update_wiki_page", tt.args)

			assert.True(t, failed, text)
			assert.Contains(t, text, tt.want)
			assert.Equal(t, tt.calls, stub.calls)
		})
	}

	t.Run("reads a rich text page as Markdown too", func(t *testing.T) {
		stub := &mcpWikiStub{wikiStub: &wikiStub{wikiID: "w1"}, page: richPage}
		failed, text := call(t, mcpWikiSession(t, stub, thunderdome.EntityViewerUserType), "get_wiki_page",
			map[string]any{"pageId": testPageID})

		require.False(t, failed, text)
		var response struct {
			Data thunderdome.WikiPage `json:"data"`
		}
		require.NoError(t, json.Unmarshal([]byte(text), &response))
		assert.Equal(t, "**Old**", response.Data.Markdown)
		assert.Equal(t, richPage.BodyHTML, response.Data.BodyHTML)
		assert.Equal(t, 3, response.Data.Version)
	})

	t.Run("saves a page too large to be read back", func(t *testing.T) {
		large := markdownPage
		large.BodyHTML = strings.Repeat("x", mcpMaxResponseBytes)
		stub := &mcpWikiStub{wikiStub: &wikiStub{wikiID: "w1"}, page: large}
		failed, text := call(t, mcpWikiSession(t, stub, "MEMBER"), "update_wiki_page",
			map[string]any{"pageId": testPageID, "version": 3, "markdown": "New"})

		assert.False(t, failed, text)
		assert.Equal(t, 1, stub.calls)
	})
}

func TestMCPRequestSize(t *testing.T) {
	enabled := Config{FeatureMCP: true, ExternalAPIEnabled: true}
	withWiki := enabled
	withWiki.FeatureWiki = true

	tests := []struct {
		name   string
		config Config
		size   int
		status int
	}{
		{"fits a long page where there are wikis", withWiki, int(maxJSONRequestBodyBytes) * 2, http.StatusOK},
		{"is at most a page where there are wikis", withWiki, thunderdome.WikiPageMaxBytes,
			http.StatusRequestEntityTooLarge},
		{"is as other requests without wikis", enabled, int(maxJSONRequestBodyBytes) * 2,
			http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := mcpTestHandler(tt.config, true, mcpRegistered, &mcpItemStub{})
			req := httptest.NewRequest(http.MethodPost, "/api/mcp", strings.NewReader(
				`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18",`+
					`"capabilities":{},"clientInfo":{"name":"`+strings.Repeat("t", tt.size)+`","version":"1"}}}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header.Set(apiKeyHeaderName, mcpTestKey)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}
}
