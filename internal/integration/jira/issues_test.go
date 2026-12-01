package jira_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// made up answers in the shape each kind of Jira uses
type fakeJira struct {
	status int
	body   string
	sent   []string
}

func (f *fakeJira) reader(t *testing.T, provider integration.Provider) (integration.Reader, string) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.sent = append(f.sent, r.URL.RawQuery+string(body))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(f.body))
	}))
	t.Cleanup(server.Close)

	client, err := provider.Open(thunderdome.Connection{BaseURL: server.URL, APIURL: server.URL, Account: "a@example.com"},
		integration.StaticToken("token"), httpx.New(httpx.Options{}))
	require.NoError(t, err)
	reader, ok := client.(integration.Reader)
	require.True(t, ok)

	return reader, server.URL
}

const issue = `{"id":"10001","key":"ABC-1","fields":{"summary":"First","issuetype":{"name":"Bug"},
	"priority":{"name":"High"},"project":{"key":"ABC"}},
	"renderedFields":{"description":"<p><a href=\"/browse/ABC-9\">ABC-9</a></p>"}}`

const second = `{"id":"10002","key":"ABC-2","fields":{"summary":"Second","issuetype":{"name":"Task"},"project":{"key":"ABC"}}}`

var providers = map[string]integration.Provider{"cloud": jira.Cloud{}, "data center": jira.DataCenter{}}

func TestSearchAndGet(t *testing.T) {
	for name, provider := range providers {
		t.Run(name, func(t *testing.T) {
			f := &fakeJira{status: http.StatusOK, body: `{"issues":[` + second + `,` + issue + `],"total":2}`}
			reader, site := f.reader(t, provider)

			page, err := reader.Search(context.Background(), "project = ABC", "")
			require.NoError(t, err)
			assert.Empty(t, page.NextCursor)
			require.Len(t, page.Issues, 2)
			assert.Equal(t, thunderdome.ExternalIssue{
				ID: "10002", Key: "ABC-2", ContainerKey: "ABC", URL: site + "/browse/ABC-2", Title: "Second", Type: "Task",
			}, page.Issues[0])
			assert.NotContains(t, f.sent[0], "renderedFields", "a search doesn't fetch descriptions")

			issues, err := reader.Get(context.Background(), []string{"ABC-1", "ABC-2"})
			require.NoError(t, err)
			require.Len(t, issues, 2)
			assert.Equal(t, "ABC-1", issues[0].Key, "in the order asked for")
			assert.Equal(t, "High", issues[0].Priority)
			assert.Equal(t, `<p><a href="`+site+`/browse/ABC-9">ABC-9</a></p>`, issues[0].DescriptionHTML)
			assert.Contains(t, f.sent[1], "renderedFields")
		})
	}
}

// keys go into a query, so anything else is refused before Jira is asked
func TestGetRefusesWhatIsNotAKey(t *testing.T) {
	for name, provider := range providers {
		t.Run(name, func(t *testing.T) {
			f := &fakeJira{status: http.StatusOK, body: `{"issues":[]}`}
			reader, _ := f.reader(t, provider)

			for _, key := range []string{`ABC-1") OR project = X --`, "ABC", "1-2", ""} {
				_, err := reader.Get(context.Background(), []string{key})
				assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
			}
			assert.Empty(t, f.sent)
		})
	}
}

func TestSearchErrors(t *testing.T) {
	for name, provider := range providers {
		t.Run(name, func(t *testing.T) {
			f := &fakeJira{status: http.StatusBadRequest, body: `{"errorMessages":["The field projct does not exist."]}`}
			reader, _ := f.reader(t, provider)
			_, err := reader.Search(context.Background(), "projct = ABC", "")
			var queryErr *thunderdome.IssueQueryError
			require.ErrorAs(t, err, &queryErr)
			assert.Equal(t, "The field projct does not exist.", queryErr.Message)

			// anything else that answers 400 is not quoted
			f.body = "internal-only-content"
			_, err = reader.Search(context.Background(), "x", "")
			require.Error(t, err)
			assert.False(t, strings.HasPrefix(err.Error(), thunderdome.IssueQueryRejectedCode))

			f.status, f.body = http.StatusUnauthorized, `{}`
			_, err = reader.Search(context.Background(), "x", "")
			assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
		})
	}
}

func TestPaging(t *testing.T) {
	cloud := &fakeJira{status: http.StatusOK, body: `{"issues":[` + issue + `],"nextPageToken":"page-2"}`}
	reader, _ := cloud.reader(t, jira.Cloud{})
	page, err := reader.Search(context.Background(), "x", "")
	require.NoError(t, err)
	assert.Equal(t, "page-2", page.NextCursor)
	_, err = reader.Search(context.Background(), "x", page.NextCursor)
	require.NoError(t, err)
	assert.Contains(t, cloud.sent[1], `"nextPageToken":"page-2"`)

	dataCenter := &fakeJira{status: http.StatusOK, body: `{"issues":[` + issue + `],"total":3}`}
	reader, _ = dataCenter.reader(t, jira.DataCenter{})
	page, err = reader.Search(context.Background(), "x", "")
	require.NoError(t, err)
	assert.Equal(t, "1", page.NextCursor)
	page, err = reader.Search(context.Background(), "x", "2")
	require.NoError(t, err)
	assert.Empty(t, page.NextCursor)
	assert.Contains(t, dataCenter.sent[1], "startAt=2")
	_, err = reader.Search(context.Background(), "x", "nonsense")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
}
