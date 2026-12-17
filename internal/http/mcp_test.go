package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const mcpTestKey = "test-api-key"

type mcpAPIKeyStub struct {
	APIKeyDataSvc
	user thunderdome.User
}

func (s mcpAPIKeyStub) GetAPIKeyUser(_ context.Context, apiKey string) (*thunderdome.User, error) {
	if apiKey != mcpTestKey {
		return nil, errors.New("INVALID_APIKEY")
	}

	return &s.user, nil
}

type mcpUserStub struct {
	UserDataSvc
	user thunderdome.User
}

func (s mcpUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &s.user, nil
}

type mcpItemStub struct {
	WorkItemDataSvc
	patched *thunderdome.ItemPatch
	created *thunderdome.ItemInput
	filter  thunderdome.ItemFilter
}

func (s *mcpItemStub) GetItem(_ context.Context, projectID string, itemID string) (*thunderdome.Item, error) {
	return &thunderdome.Item{ID: itemID, ProjectID: projectID, Title: "Fix login"}, nil
}

func (s *mcpItemStub) ListItems(
	_ context.Context, _ string, filter thunderdome.ItemFilter, _ int, _ int,
) ([]*thunderdome.Item, int, error) {
	s.filter = filter
	return []*thunderdome.Item{{ID: scopeItemID, Title: "Fix login"}}, 1, nil
}

func (s *mcpItemStub) ListItemAcceptanceCriteria(
	context.Context, string, string,
) ([]*thunderdome.ItemAcceptanceCriterion, error) {
	return []*thunderdome.ItemAcceptanceCriterion{}, nil
}

func (s *mcpItemStub) PatchItem(
	_ context.Context, _ string, itemID string, patch thunderdome.ItemPatch,
) (*thunderdome.Item, error) {
	s.patched = &patch
	return &thunderdome.Item{ID: itemID, Title: "Fix login"}, nil
}

func (s *mcpItemStub) CreateItem(
	_ context.Context, _ string, _ string, input thunderdome.ItemInput,
) (*thunderdome.Item, error) {
	s.created = &input
	return &thunderdome.Item{ID: scopeItemID, Title: input.Title}, nil
}

type mcpObjectiveStub struct{ ObjectiveDataSvc }

func (mcpObjectiveStub) ListItemObjectives(
	context.Context, string, string, thunderdome.ItemViewer,
) ([]*thunderdome.Objective, error) {
	return []*thunderdome.Objective{}, nil
}

type mcpInitiativeStub struct{ InitiativeDataSvc }

func (mcpInitiativeStub) ListItemInitiatives(
	context.Context, string, string, thunderdome.ItemViewer,
) ([]*thunderdome.Initiative, error) {
	return []*thunderdome.Initiative{}, nil
}

type mcpSubscriptionStub struct {
	SubscriptionDataSvc
	subscribed bool
}

func (s mcpSubscriptionStub) CheckActiveSubscriber(context.Context, string) error {
	if !s.subscribed {
		return errors.New("not subscribed")
	}

	return nil
}

func mcpTestHandler(config Config, member bool, user thunderdome.User, items *mcpItemStub) http.Handler {
	return mcpTestHandlerSubscribed(config, member, user, items, false)
}

func mcpTestHandlerSubscribed(
	config Config, member bool, user thunderdome.User, items *mcpItemStub, subscribed bool,
) http.Handler {
	return New(Service{
		Config:              &config,
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         routeAuthStub{},
		AlertDataSvc:        routeAlertStub{},
		PokerDataSvc:        routePokerStub{},
		RetroDataSvc:        routeRetroStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
		ApiKeyDataSvc:       mcpAPIKeyStub{user: user},
		SubscriptionDataSvc: mcpSubscriptionStub{subscribed: subscribed},
		UserDataSvc:         mcpUserStub{user: user},
		ProjectDataSvc:      routeProjectStub{member: member},
		WorkItemDataSvc:     items,
		ObjectiveDataSvc:    mcpObjectiveStub{},
		InitiativeDataSvc:   mcpInitiativeStub{},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

type mcpKeyTransport struct{ key string }

func (t mcpKeyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set(apiKeyHeaderName, t.key)

	return http.DefaultTransport.RoundTrip(r)
}

func mcpConnect(t *testing.T, handler http.Handler, key string) *mcp.ClientSession {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), &mcp.StreamableClientTransport{
		Endpoint:             server.URL + "/api/mcp",
		HTTPClient:           &http.Client{Transport: mcpKeyTransport{key: key}},
		DisableStandaloneSSE: true,
		MaxRetries:           -1,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	return session
}

func mcpText0(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	require.NotEmpty(t, result.Content)
	text, ok := result.Content[0].(*mcp.TextContent)
	require.True(t, ok)

	return text.Text
}

var mcpRegistered = thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType, Verified: true}

func TestMCPTools(t *testing.T) {
	items := &mcpItemStub{}
	handler := mcpTestHandler(Config{
		FeatureProject: true, FeatureMCP: true, ExternalAPIEnabled: true, ExternalAPIVerifyRequired: true,
	}, true, mcpRegistered, items)
	session := mcpConnect(t, handler, mcpTestKey)

	t.Run("lists the tools the enabled features have", func(t *testing.T) {
		tools, err := session.ListTools(t.Context(), nil)
		require.NoError(t, err)
		names := make([]string, 0, len(tools.Tools))
		for _, tool := range tools.Tools {
			names = append(names, tool.Name)
		}
		assert.ElementsMatch(t, []string{
			"list_projects", "get_project_options", "list_work_items", "get_work_item", "create_work_item",
			"update_work_item", "list_organizations", "list_departments", "list_teams", "get_team_checkins",
			"get_project", "find_work_items", "get_sprints", "get_releases", "get_project_report", "get_team_report",
			"get_work_item_history", "list_project_updates", "add_acceptance_criterion", "update_acceptance_criterion",
			"get_objectives", "get_initiatives", "get_services", "get_incident",
		}, names)
	})

	t.Run("gets a work item", func(t *testing.T) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "get_work_item", Arguments: map[string]any{"projectId": scopeProjectID, "itemId": scopeItemID},
		})
		require.NoError(t, err)
		assert.False(t, result.IsError)
		assert.Contains(t, mcpText0(t, result), "Fix login")
	})

	t.Run("lists work items with filters", func(t *testing.T) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "list_work_items",
			Arguments: map[string]any{
				"projectId": scopeProjectID, "search": " login ", "statusId": scopeLookupID, "open": true,
				"unmetAcceptanceCriteria": true,
			},
		})
		require.NoError(t, err)
		assert.False(t, result.IsError)
		assert.Equal(t, "login", items.filter.Search)
		assert.Equal(t, scopeLookupID, items.filter.StatusID)
		assert.True(t, items.filter.Open)
		assert.True(t, items.filter.UnmetAcceptance)
	})

	t.Run("creates a work item", func(t *testing.T) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "create_work_item",
			Arguments: map[string]any{
				"projectId": scopeProjectID, "title": " New thing ", "typeId": scopeLookupID,
			},
		})
		require.NoError(t, err)
		assert.False(t, result.IsError, mcpText0(t, result))
		require.NotNil(t, items.created)
		assert.Equal(t, "New thing", items.created.Title)
		assert.Equal(t, ownerUserID, items.created.ActorID)
	})

	t.Run("updates only what is sent, as the key's user", func(t *testing.T) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "update_work_item",
			Arguments: map[string]any{
				"projectId": scopeProjectID, "itemId": scopeItemID, "statusId": scopeLookupID,
			},
		})
		require.NoError(t, err)
		assert.False(t, result.IsError, mcpText0(t, result))
		require.NotNil(t, items.patched)
		require.NotNil(t, items.patched.StatusID)
		assert.Equal(t, scopeLookupID, *items.patched.StatusID)
		assert.Nil(t, items.patched.Title)
		assert.Nil(t, items.patched.Description)
		assert.Equal(t, ownerUserID, items.patched.ActorID)
	})

	t.Run("reports a bad ID as a tool error", func(t *testing.T) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "get_work_item", Arguments: map[string]any{"projectId": "nope", "itemId": scopeItemID},
		})
		require.NoError(t, err)
		assert.True(t, result.IsError)
	})
}

func TestMCPProjectAccess(t *testing.T) {
	handler := mcpTestHandler(Config{
		FeatureProject: true, FeatureMCP: true, ExternalAPIEnabled: true,
	}, false, mcpRegistered, &mcpItemStub{})
	session := mcpConnect(t, handler, mcpTestKey)

	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
		Name: "get_work_item", Arguments: map[string]any{"projectId": scopeProjectID, "itemId": scopeItemID},
	})
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assert.Contains(t, mcpText0(t, result), "PROJECT_MEMBERSHIP_REQUIRED")
}

// a reverse proxy on the same machine reaches the app over loopback with the public host name
func TestMCPBehindReverseProxy(t *testing.T) {
	handler := mcpTestHandler(Config{
		FeatureProject: true, FeatureMCP: true, ExternalAPIEnabled: true,
	}, true, mcpRegistered, &mcpItemStub{})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+"/api/mcp", strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18",`+
			`"capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`))
	require.NoError(t, err)
	req.Host = "thunderdome.example.com"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set(apiKeyHeaderName, mcpTestKey)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestMCPEndpointAccess(t *testing.T) {
	enabled := Config{FeatureProject: true, FeatureMCP: true, ExternalAPIEnabled: true}
	initialize := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18",` +
		`"capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`

	tests := []struct {
		name   string
		config Config
		user   thunderdome.User
		key    string
		status int
	}{
		{"works with an API key", enabled, mcpRegistered, mcpTestKey, http.StatusOK},
		{"refuses a session without an API key", enabled, mcpRegistered, "", http.StatusForbidden},
		{"refuses an unknown API key", enabled, mcpRegistered, "other", http.StatusUnauthorized},
		{"refuses an unverified user when verification is required", Config{
			FeatureProject: true, FeatureMCP: true, ExternalAPIEnabled: true, ExternalAPIVerifyRequired: true,
		}, thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}, mcpTestKey, http.StatusForbidden},
		{"refuses a global admin", enabled, thunderdome.User{ID: ownerUserID, Type: thunderdome.AdminUserType, Verified: true},
			mcpTestKey, http.StatusForbidden},
		{"is not served when the feature is off", Config{FeatureProject: true, ExternalAPIEnabled: true},
			mcpRegistered, mcpTestKey, http.StatusNotFound},
		{"is served without projects", Config{FeatureMCP: true, ExternalAPIEnabled: true},
			mcpRegistered, mcpTestKey, http.StatusOK},
		{"is not served without the external API", Config{FeatureProject: true, FeatureMCP: true},
			mcpRegistered, mcpTestKey, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := mcpTestHandler(tt.config, true, tt.user, &mcpItemStub{})
			req := httptest.NewRequest(http.MethodPost, "/api/mcp", strings.NewReader(initialize))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			if tt.key != "" {
				req.Header.Set(apiKeyHeaderName, tt.key)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}
}

func TestMCPRefusesBatches(t *testing.T) {
	handler := mcpTestHandler(Config{
		FeatureProject: true, FeatureMCP: true, ExternalAPIEnabled: true,
	}, true, mcpRegistered, &mcpItemStub{})
	req := httptest.NewRequest(http.MethodPost, "/api/mcp", strings.NewReader(
		` [{"jsonrpc":"2.0","id":1,"method":"tools/list"},{"jsonrpc":"2.0","id":2,"method":"tools/list"}]`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set(apiKeyHeaderName, mcpTestKey)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "BATCH_NOT_SUPPORTED")
}

func TestMCPToolAnnotations(t *testing.T) {
	handler := mcpTestHandler(Config{
		FeatureProject: true, FeatureWiki: true, FeatureMCP: true, ExternalAPIEnabled: true,
	}, true, mcpRegistered, &mcpItemStub{})
	session := mcpConnect(t, handler, mcpTestKey)
	tools, err := session.ListTools(t.Context(), nil)
	require.NoError(t, err)

	for _, tool := range tools.Tools {
		switch tool.Name {
		case "update_work_item", "update_wiki_page", "update_acceptance_criterion":
			// clients ask before calls that overwrite what is there
			require.NotNil(t, tool.Annotations)
			require.NotNil(t, tool.Annotations.DestructiveHint)
			assert.True(t, *tool.Annotations.DestructiveHint)
			assert.True(t, tool.Annotations.IdempotentHint)
		case "create_work_item", "create_wiki_page", "add_acceptance_criterion":
			// clients ask before writes, so what an agent read can't be copied into another project unseen
			require.NotNil(t, tool.Annotations)
			require.NotNil(t, tool.Annotations.DestructiveHint)
			assert.True(t, *tool.Annotations.DestructiveHint)
			assert.False(t, tool.Annotations.IdempotentHint)
		default:
			require.NotNil(t, tool.Annotations, tool.Name)
			assert.True(t, tool.Annotations.ReadOnlyHint, tool.Name)
		}
	}
}

func TestMCPResponseCap(t *testing.T) {
	res := &mcpResponse{header: http.Header{}}

	_, _ = res.Write(make([]byte, mcpMaxResponseBytes))
	assert.False(t, res.tooLong)
	_, _ = res.Write([]byte("x"))

	assert.True(t, res.tooLong)
	assert.Equal(t, mcpMaxResponseBytes, res.body.Len())
	assert.Equal(t, http.StatusOK, res.code)
}

func TestMCPNeedsSubscriptionWhenSubscriptionsAreOn(t *testing.T) {
	initialize := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18",` +
		`"capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`

	tests := []struct {
		name          string
		subscriptions bool
		subscribed    bool
		status        int
	}{
		{"refuses an unsubscribed user when subscriptions are on", true, false, http.StatusForbidden},
		{"serves a subscribed user when subscriptions are on", true, true, http.StatusOK},
		{"serves an unsubscribed user when subscriptions are off", false, false, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := mcpTestHandlerSubscribed(Config{
				FeatureProject: true, FeatureMCP: true, ExternalAPIEnabled: true, SubscriptionsEnabled: tt.subscriptions,
			}, true, mcpRegistered, &mcpItemStub{}, tt.subscribed)
			req := httptest.NewRequest(http.MethodPost, "/api/mcp", strings.NewReader(initialize))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header.Set(apiKeyHeaderName, mcpTestKey)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusForbidden {
				assert.Contains(t, rec.Body.String(), "REQUIRES_SUBSCRIBED_USER")
			}
		})
	}
}

func (s *mcpItemStub) ListItemComments(context.Context, string, string) ([]*thunderdome.ItemComment, error) {
	return []*thunderdome.ItemComment{}, nil
}

func (s *mcpItemStub) ListItemRelations(
	context.Context, string, string, thunderdome.ItemViewer,
) ([]*thunderdome.ItemRelation, error) {
	return []*thunderdome.ItemRelation{}, nil
}

func TestMCPInstructionsFollowFeatures(t *testing.T) {
	// what each feature adds to the instructions, the area it names and the tools it points to
	features := []struct {
		name  string
		on    func(*Config)
		words []string
	}{
		{"projects", func(c *Config) { c.FeatureProject = true },
			[]string{"projects (", "tickets", "get_project_options", "find_work_items", "get_project_report", "itemKey",
				"objectives", "incidents", "get_services"}},
		{"wikis", func(c *Config) { c.FeatureWiki = true }, []string{"wikis", "search_wiki"}},
		{"health checks", func(c *Config) { c.FeatureHealthCheck = true }, []string{"health checks"}},
		{"poker", func(c *Config) { c.FeaturePoker = true }, []string{"planning poker"}},
		{"retros", func(c *Config) { c.FeatureRetro = true }, []string{"retrospectives"}},
		{"storyboards", func(c *Config) { c.FeatureStoryboard = true }, []string{"storyboards"}},
	}
	all := &Config{}
	for _, feature := range features {
		feature.on(all)
	}

	for _, feature := range features {
		t.Run(feature.name, func(t *testing.T) {
			only := &Config{}
			feature.on(only)
			for _, word := range feature.words {
				assert.Contains(t, mcpInstructionsFor(only), word)
				assert.Contains(t, mcpInstructionsFor(all), word)
				assert.NotContains(t, mcpInstructionsFor(&Config{}), word)
			}
		})
	}

	t.Run("what every instance has", func(t *testing.T) {
		for _, word := range []string{"teams", "check-ins", "list_teams"} {
			assert.Contains(t, mcpInstructionsFor(&Config{}), word)
		}
	})
	t.Run("fits what clients show", func(t *testing.T) {
		assert.LessOrEqual(t, len(mcpInstructionsFor(all)), 2048)
	})
}

// an agent mustn't be sent to a tool its instance doesn't have
func TestMCPTextNamesOnlyToolsThatExist(t *testing.T) {
	all := Config{FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true, FeatureHealthCheck: true,
		FeatureProject: true, FeatureWiki: true}
	configs := map[string]Config{"everything": all, "nothing": {}}
	for name, off := range map[string]func(*Config){
		"no projects": func(c *Config) { c.FeatureProject = false },
		"no wikis":    func(c *Config) { c.FeatureWiki = false },
		"no retros":   func(c *Config) { c.FeatureRetro = false },
	} {
		config := all
		off(&config)
		configs[name] = config
	}
	toolName := regexp.MustCompile(`\b(list|get|find|search|create|update|add)(_[a-z]+)+\b`)

	for name, config := range configs {
		t.Run(name, func(t *testing.T) {
			tools, err := mcpDirectSession(t, &config, &mcpRecorder{}).ListTools(t.Context(), nil)
			require.NoError(t, err)
			names := make([]string, 0, len(tools.Tools))
			text := mcpInstructionsFor(&config)
			for _, tool := range tools.Tools {
				names = append(names, tool.Name)
				text += " " + tool.Description
			}
			for _, mentioned := range toolName.FindAllString(text, -1) {
				assert.Contains(t, names, mentioned)
			}
		})
	}
}
