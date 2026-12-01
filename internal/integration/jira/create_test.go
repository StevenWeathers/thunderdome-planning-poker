package jira_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectsAndCreate(t *testing.T) {
	tests := []struct {
		name         string
		provider     integration.Provider
		kind         string
		projects     string
		version      string
		wantProjects string
		wantDesc     string
	}{
		{name: "cloud", provider: providers["cloud"], kind: thunderdome.ProviderJiraCloud, version: "3",
			projects:     `{"values":[{"key":"ABC","name":"Apples"}]}`,
			wantProjects: "GET /rest/api/3/project/search action=create&orderBy=name&maxResults=100&query=app",
			wantDesc: `{"type":"doc","version":1,"content":[
				{"type":"paragraph","content":[{"type":"text","text":"One"},{"type":"hardBreak"},{"type":"text","text":"[two]"}]},
				{"type":"paragraph","content":[{"type":"text","text":"Three"}]}]}`},
		{name: "data center", provider: providers["data center"], kind: thunderdome.ProviderJiraDataCenter, version: "2",
			projects:     `[{"key":"ABC","name":"Apples"},{"key":"ZZ","name":"Zebras"}]`,
			wantProjects: "GET /rest/api/2/project ",
			wantDesc:     `"One\n\\[two]\n\nThree"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests, bodies []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				requests = append(requests, r.Method+" "+r.URL.Path+" "+r.URL.RawQuery)
				bodies = append(bodies, string(body))
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPost:
					w.WriteHeader(http.StatusCreated)
					_, _ = w.Write([]byte(`{"id":"10009","key":"ABC-9"}`))
				case r.URL.Path == "/rest/api/"+tt.version+"/project/ABC":
					_, _ = w.Write([]byte(`{"issueTypes":[{"id":"1","name":"Task","subtask":false},{"id":"5","name":"Sub-task","subtask":true}]}`))
				default:
					_, _ = w.Write([]byte(tt.projects))
				}
			}))
			defer server.Close()

			client, err := tt.provider.Open(
				thunderdome.Connection{Provider: tt.kind, BaseURL: server.URL, APIURL: server.URL, Account: "a@example.com"},
				integration.StaticToken("token"), httpx.New(httpx.Options{}))
			require.NoError(t, err)
			creator, ok := client.(integration.IssueCreator)
			require.True(t, ok)
			ctx := context.Background()

			containers, err := creator.Containers(ctx, "app")
			require.NoError(t, err)
			assert.Equal(t, []thunderdome.Container{{Key: "ABC", Name: "Apples"}}, containers)
			assert.Equal(t, tt.wantProjects, requests[0])

			types, err := creator.IssueTypes(ctx, "ABC")
			require.NoError(t, err)
			assert.Equal(t, []thunderdome.IssueType{{ID: "1", Name: "Task"}}, types)

			made, err := creator.Create(ctx, thunderdome.NewIssue{
				ContainerKey: "ABC", TypeID: "1", Title: "Do it", Description: "One\n[two]\n\nThree",
			})
			require.NoError(t, err)
			assert.Equal(t, "ABC-9", made.Key)
			assert.Equal(t, server.URL+"/browse/ABC-9", made.URL)
			assert.Equal(t, "POST /rest/api/"+tt.version+"/issue ", requests[2])
			assert.JSONEq(t, `{"fields":{"project":{"key":"ABC"},"issuetype":{"id":"1"},"summary":"Do it","description":`+
				tt.wantDesc+`}}`, bodies[2])
		})
	}
}
