package jira_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// picking issues to import lists what can be seen, where creating lists where issues can be made
func TestBrowsingProjects(t *testing.T) {
	tests := []struct {
		name         string
		provider     integration.Provider
		kind         string
		version      string
		projects     string
		wantReading  string
		wantCreating string
	}{
		{name: "cloud", provider: providers["cloud"], kind: thunderdome.ProviderJiraCloud, version: "3",
			projects:     `{"values":[{"key":"ABC","name":"Apples"}]}`,
			wantReading:  "action=view&orderBy=name&maxResults=100&query=app",
			wantCreating: "action=create&orderBy=name&maxResults=100&query=app"},
		{name: "data center", provider: providers["data center"], kind: thunderdome.ProviderJiraDataCenter, version: "2",
			projects: `[{"key":"ABC","name":"Apples"},{"key":"ZZ","name":"Zebras"}]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var queries []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				queries = append(queries, r.URL.RawQuery)
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/rest/api/"+tt.version+"/project/ABC" {
					_, _ = w.Write([]byte(`{"issueTypes":[{"id":"1","name":"Task","subtask":false},{"id":"5","name":"Sub-task","subtask":true}]}`))
					return
				}
				_, _ = w.Write([]byte(tt.projects))
			}))
			defer server.Close()

			client, err := tt.provider.Open(
				thunderdome.Connection{Provider: tt.kind, BaseURL: server.URL, APIURL: server.URL, Account: "a@example.com"},
				integration.StaticToken("token"), httpx.New(httpx.Options{}))
			require.NoError(t, err)
			reader, ok := client.(integration.Reader)
			require.True(t, ok)
			creator, ok := client.(integration.IssueCreator)
			require.True(t, ok)
			ctx := context.Background()

			found, err := reader.Projects(ctx, "app")
			require.NoError(t, err)
			assert.Equal(t, []thunderdome.Container{{Key: "ABC", Name: "Apples"}}, found)
			_, err = creator.Containers(ctx, "app")
			require.NoError(t, err)
			if tt.wantReading != "" {
				assert.Equal(t, []string{tt.wantReading, tt.wantCreating}, queries)
			}

			// sub-tasks are issues to import, though not ones to make on their own
			all, err := reader.ProjectIssueTypes(ctx, "ABC")
			require.NoError(t, err)
			assert.Equal(t, []thunderdome.IssueType{{ID: "1", Name: "Task"}, {ID: "5", Name: "Sub-task"}}, all)
			own, err := creator.IssueTypes(ctx, "ABC")
			require.NoError(t, err)
			assert.Equal(t, []thunderdome.IssueType{{ID: "1", Name: "Task"}}, own)
		})
	}
}
