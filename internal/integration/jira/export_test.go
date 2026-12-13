package jira_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const fieldList = `[
	{"id":"summary","name":"Summary","schema":{"type":"string"}},
	{"id":"customfield_10016","name":"Story point estimate","schema":{"type":"number","custom":"com.pyxis.greenhopper.jira:jsw-story-points"}},
	{"id":"customfield_10030","name":"Story Points","schema":{"type":"number"}},
	{"id":"customfield_10014","name":"Epic Link","schema":{"type":"any","custom":"com.pyxis.greenhopper.jira:gh-epic-link"}},
	{"id":"customfield_10050","name":"Customer","schema":{"type":"string"}},
	{"id":"customfield_10051","name":"Areas","schema":{"type":"array","custom":"com.atlassian.jira.plugin.system.customfieldtypes:multicheckboxes"}},
	{"id":"customfield_10052","name":"Rank","schema":{"type":"any","custom":"com.pyxis.greenhopper.jira:gh-lexo-rank"}}
]`

const exportedIssues = `{"issues":[
	{"id":"1","key":"ABC-1","fields":{
		"summary":"Fix login","issuetype":{"name":"Bug","subtask":false},
		"status":{"name":"In Review","statusCategory":{"key":"indeterminate"}},
		"priority":{"name":"High"},"labels":["web","urgent"],
		"assignee":{"accountId":"acc-1","displayName":"Ada","emailAddress":"ada@example.com"},
		"reporter":{"accountId":"acc-2","displayName":"Bob"},
		"issuelinks":[
			{"type":{"name":"Blocks"},"outwardIssue":{"key":"ABC-2"}},
			{"type":{"name":"Duplicate"},"inwardIssue":{"key":"ABC-3"}}],
		"customfield_10016":5,"customfield_10014":"ABC-9",
		"customfield_10050":"Acme","customfield_10051":[{"value":"Web"},{"value":"API"}],
		"created":"2026-01-02T15:04:05.000+0100","updated":"2026-02-03T10:00:00.000+0000"},
	 "renderedFields":{"description":"<p>Steps <a href=\"/browse/ABC-9\">ABC-9</a></p>"}},
	{"id":"2","key":"ABC-2","fields":{
		"summary":"Sub","issuetype":{"name":"Sub-task","subtask":true},
		"status":{"name":"Done","statusCategory":{"key":"done"}},
		"priority":null,"labels":[],"assignee":null,"parent":{"key":"ABC-1"},"customfield_10016":null}}
]`

func TestExportingAProject(t *testing.T) {
	tests := []struct {
		name     string
		provider integration.Provider
		kind     string
		version  string
		search   string
		next     string
		param    string
	}{
		{name: "cloud", provider: providers["cloud"], kind: thunderdome.ProviderJiraCloud, version: "3",
			search: "search/jql", next: "token-2", param: "nextPageToken"},
		{name: "data center", provider: providers["data center"], kind: thunderdome.ProviderJiraDataCenter, version: "2",
			search: "search", next: "2", param: "startAt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var searches []map[string][]string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/rest/api/" + tt.version + "/field":
					_, _ = w.Write([]byte(fieldList))
				case "/rest/api/" + tt.version + "/" + tt.search:
					searches = append(searches, r.URL.Query())
					body := exportedIssues
					if tt.kind == thunderdome.ProviderJiraCloud {
						body += `,"nextPageToken":"token-2"}`
					} else {
						body += `,"total":3}`
					}
					_, _ = w.Write([]byte(body))
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			client, err := tt.provider.Open(
				thunderdome.Connection{Provider: tt.kind, BaseURL: server.URL, APIURL: server.URL, Account: "a@example.com"},
				integration.StaticToken("token"), httpx.New(httpx.Options{}))
			require.NoError(t, err)
			exporter, ok := client.(integration.Exporter)
			require.True(t, ok)

			page, err := exporter.Export(context.Background(), "ABC", "")
			require.NoError(t, err)

			assert.Equal(t, tt.next, page.NextCursor)
			require.Len(t, page.Items, 2)
			require.Len(t, searches, 1)
			assert.Equal(t, `project = "ABC" ORDER BY created ASC, key ASC`, searches[0]["jql"][0])
			assert.Contains(t, searches[0]["fields"][0], "customfield_10016")
			assert.Contains(t, searches[0]["fields"][0], "customfield_10014")
			assert.NotContains(t, searches[0]["fields"][0], "customfield_10030", "the board's own field is the one read")
			assert.Contains(t, searches[0]["fields"][0], "customfield_10050")
			assert.NotContains(t, searches[0]["fields"][0], "customfield_10052", "the site's own ranking holds nothing")

			bug := page.Items[0]
			assert.Equal(t, "ABC-1", bug.Key)
			assert.Equal(t, server.URL+"/browse/ABC-1", bug.URL)
			assert.Equal(t, "Fix login", bug.Title)
			assert.Equal(t, "Bug", bug.Type)
			assert.Equal(t, "In Review", bug.Status)
			assert.Equal(t, thunderdome.ItemCategoryInProgress, bug.StatusCategory)
			assert.Equal(t, "High", bug.Priority)
			assert.Equal(t, []string{"web", "urgent"}, bug.Labels)
			assert.Equal(t, "5", bug.StoryPoints)
			assert.Equal(t, []thunderdome.ImportField{{Name: "Customer", Value: "Acme"}, {Name: "Areas", Value: "Web, API"}}, bug.Fields)
			assert.Equal(t, "ABC-9", bug.ParentKey, "the epic link is the parent where there is no parent")
			assert.Contains(t, bug.DescriptionHTML, server.URL+"/browse/ABC-9")
			assert.Equal(t, &thunderdome.ImportPerson{ID: "acc-1", Name: "Ada", Email: "ada@example.com"}, bug.Assignee)
			assert.Equal(t, &thunderdome.ImportPerson{ID: "acc-2", Name: "Bob"}, bug.Reporter)
			assert.Equal(t, []thunderdome.ImportLink{
				{Kind: "Blocks", Key: "ABC-2", Outward: true},
				{Kind: "Duplicate", Key: "ABC-3"},
			}, bug.Links)
			assert.True(t, bug.CreatedAt.Equal(time.Date(2026, 1, 2, 14, 4, 5, 0, time.UTC)))
			assert.True(t, bug.UpdatedAt.Equal(time.Date(2026, 2, 3, 10, 0, 0, 0, time.UTC)))

			sub := page.Items[1]
			assert.True(t, sub.IsSubTask)
			assert.Equal(t, thunderdome.ItemCategoryDone, sub.StatusCategory)
			assert.Equal(t, "ABC-1", sub.ParentKey)
			assert.Empty(t, sub.Priority)
			assert.Empty(t, sub.StoryPoints)
			assert.Nil(t, sub.Assignee)
			assert.NotNil(t, sub.Labels)

			// the cursor of the page before is what asks for the next
			_, err = exporter.Export(context.Background(), "ABC", tt.next)
			require.NoError(t, err)
			assert.Equal(t, []string{tt.next}, searches[1][tt.param])
		})
	}

	t.Run("refuses a key that isn't one", func(t *testing.T) {
		client, err := providers["cloud"].Open(
			thunderdome.Connection{Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://x.example", APIURL: "https://x.example"},
			integration.StaticToken("token"), httpx.New(httpx.Options{}))
		require.NoError(t, err)

		_, err = client.(integration.Exporter).Export(context.Background(), `ABC" OR project = "X`, "")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	})
}
