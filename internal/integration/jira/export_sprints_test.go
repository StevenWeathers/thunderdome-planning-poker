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

const sprintFields = `[{"id":"customfield_10020","name":"Sprint","schema":{"type":"array","custom":"com.pyxis.greenhopper.jira:gh-sprint"}}]`

const versions = `"fixVersions":[
	{"id":"1","name":"1.0","description":"First","released":true,"startDate":"2026-01-01","releaseDate":"2026-02-01"},
	{"id":"2","name":"2.0","released":false},{"id":"3","name":"  "}]`

func TestExportingSprintsAndReleases(t *testing.T) {
	tests := []struct {
		name     string
		provider integration.Provider
		kind     string
		version  string
		search   string
		tail     string
		// the sprints as this kind of Jira writes them
		sprints string
	}{
		{name: "cloud", provider: providers["cloud"], kind: thunderdome.ProviderJiraCloud, version: "3",
			search: "search/jql", tail: `,"nextPageToken":""}`,
			sprints: `[{"id":7,"name":"Sprint 7","state":"closed","goal":"Ship it, quickly","startDate":"2026-01-05T09:00:00.000Z",
				"endDate":"2026-01-19T09:00:00.000Z","completeDate":"2026-01-19T10:00:00.000Z","boardId":1},
				{"id":8,"name":"Sprint 8","state":"active","startDate":"2026-01-19T09:00:00.000Z","endDate":"2026-02-02T09:00:00.000Z"},
				{"id":9,"name":"Later","state":"future"}]`},
		{name: "data center", provider: providers["data center"], kind: thunderdome.ProviderJiraDataCenter, version: "2",
			search: "search", tail: `,"total":1}`,
			sprints: `["com.atlassian.greenhopper.service.sprint.Sprint@6b1a[id=7,rapidViewId=1,state=CLOSED,name=Sprint 7,goal=Ship it, quickly,startDate=2026-01-05T09:00:00.000Z,endDate=2026-01-19T09:00:00.000Z,completeDate=2026-01-19T10:00:00.000Z,sequence=7]",
				"com.atlassian.greenhopper.service.sprint.Sprint@7c2b[id=8,rapidViewId=1,state=ACTIVE,name=Sprint 8,goal=<null>,startDate=2026-01-19T09:00:00.000Z,endDate=2026-02-02T09:00:00.000Z,completeDate=<null>,sequence=8]",
				"com.atlassian.greenhopper.service.sprint.Sprint@8d3c[id=9,rapidViewId=1,state=FUTURE,name=Later,goal=<null>,sequence=9]",
				"not a sprint"]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/rest/api/" + tt.version + "/field":
					_, _ = w.Write([]byte(sprintFields))
				case "/rest/api/" + tt.version + "/" + tt.search:
					assert.Contains(t, r.URL.Query().Get("fields"), "customfield_10020")
					assert.Contains(t, r.URL.Query().Get("fields"), "fixVersions")
					assert.Contains(t, r.URL.Query().Get("fields"), "resolutiondate")
					_, _ = w.Write([]byte(`{"issues":[{"id":"1","key":"ABC-1","fields":{"summary":"Sprinted","issuetype":{"name":"Task"},
						"status":{"name":"Done","statusCategory":{"key":"done"}},"resolutiondate":"2026-01-18T12:00:00.000+0000",
						"customfield_10020":` + tt.sprints + `,` + versions + `}}]` + tt.tail))
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			client, err := tt.provider.Open(
				thunderdome.Connection{Provider: tt.kind, BaseURL: server.URL, APIURL: server.URL, Account: "a@example.com"},
				integration.StaticToken("token"), httpx.New(httpx.Options{}))
			require.NoError(t, err)

			page, err := client.(integration.Exporter).Export(context.Background(), "ABC", "")

			require.NoError(t, err)
			require.Len(t, page.Items, 1)
			item := page.Items[0]

			require.Len(t, item.Sprints, 3, "the text that isn't a sprint is left out")
			closed, active, future := item.Sprints[0], item.Sprints[1], item.Sprints[2]
			assert.Equal(t, "7", closed.ID)
			assert.Equal(t, "Sprint 7", closed.Name)
			assert.Equal(t, thunderdome.ImportSprintClosed, closed.State)
			assert.Equal(t, "Ship it, quickly", closed.Goal, "a goal may hold commas")
			assert.True(t, closed.StartDate.Equal(time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)))
			assert.True(t, closed.CompleteDate.Equal(time.Date(2026, 1, 19, 10, 0, 0, 0, time.UTC)))
			assert.Equal(t, thunderdome.ImportSprintActive, active.State)
			assert.Empty(t, active.Goal)
			assert.True(t, active.CompleteDate.IsZero())
			assert.Equal(t, thunderdome.ImportSprintFuture, future.State)
			assert.True(t, future.StartDate.IsZero())

			require.Len(t, item.Releases, 2, "a version without a name is left out")
			assert.Equal(t, thunderdome.ImportRelease{
				ID: "1", Name: "1.0", Description: "First", Released: true,
				StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), ReleaseDate: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
			}, item.Releases[0])
			assert.False(t, item.Releases[1].Released)
			assert.True(t, item.Releases[1].ReleaseDate.IsZero())

			assert.True(t, item.ResolvedAt.Equal(time.Date(2026, 1, 18, 12, 0, 0, 0, time.UTC)))
		})
	}
}

func TestExportingAnIssueWithoutSprintsOrVersions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/api/2/field":
			_, _ = w.Write([]byte(`[]`))
		case "/rest/api/2/search":
			_, _ = w.Write([]byte(`{"total":1,"issues":[{"id":"1","key":"ABC-1","fields":{"summary":"Plain",
				"issuetype":{"name":"Task"},"status":{"name":"Open","statusCategory":{"key":"new"}},"fixVersions":[]}}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := providers["data center"].Open(
		thunderdome.Connection{Provider: thunderdome.ProviderJiraDataCenter, BaseURL: server.URL, APIURL: server.URL},
		integration.StaticToken("token"), httpx.New(httpx.Options{}))
	require.NoError(t, err)

	page, err := client.(integration.Exporter).Export(context.Background(), "ABC", "")

	require.NoError(t, err)
	assert.Empty(t, page.Items[0].Sprints)
	assert.NotNil(t, page.Items[0].Sprints)
	assert.Empty(t, page.Items[0].Releases)
	assert.True(t, page.Items[0].ResolvedAt.IsZero())
}
