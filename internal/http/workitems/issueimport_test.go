package workitems

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type issuesStub struct {
	IntegrationSvc
	conn    thunderdome.Connection
	issues  []thunderdome.ExternalIssue
	err     error
	fetched []string
}

func (s *issuesStub) Issues(_ context.Context, _ integration.Actor, _ string, keys []string,
) (thunderdome.Connection, []thunderdome.ExternalIssue, error) {
	s.fetched = keys
	return s.conn, s.issues, s.err
}

type importerStub struct {
	refused error
	added   []thunderdome.ImportedStory
}

func (s *importerStub) CanAddStories(context.Context, string, string) error { return s.refused }

func (s *importerStub) AddImportedStories(_ context.Context, _ string, _ string, stories []thunderdome.ImportedStory,
) error {
	s.added = stories
	return nil
}

func importStories(integrations *issuesStub, games *importerStub, body string) *httptest.ResponseRecorder {
	validate = validator.New()
	s := &Service{IntegrationSvc: integrations, Logger: otelzap.New(zap.NewNop())}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.SetPathValue("battleId", childID)
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
	res := httptest.NewRecorder()
	s.handlePokerImport(games)(res, req.WithContext(ctx))

	return res
}

const importBody = `{"connectionId":"b3a1f6de-2b1c-4a57-8f1e-5a0f3c9e7d22","issueKeys":["ABC-1","ABC-2"]}`

func TestHandlePokerImport(t *testing.T) {
	integrations := &issuesStub{
		conn: thunderdome.Connection{Provider: thunderdome.ProviderJiraCloud, BaseURL: "HTTPS://Work.atlassian.net/"},
		issues: []thunderdome.ExternalIssue{
			{ID: "10001", Key: "ABC-1", ContainerKey: "ABC", URL: "https://work.atlassian.net/browse/ABC-1",
				Title: "First", Type: "Sub-task", Priority: "Highest", DescriptionHTML: "<p>Do it</p>"},
			{ID: "10002", Key: "ABC-2", Title: "Second", Type: "Improvement"},
		},
	}
	games := &importerStub{}

	res := importStories(integrations, games, importBody)

	assert.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, []string{"ABC-1", "ABC-2"}, integrations.fetched)
	require.Len(t, games.added, 2)
	assert.Equal(t, thunderdome.ImportedStory{
		Name: "First", Type: "Subtask", Priority: 2, Description: "<p>Do it</p>",
		Source: thunderdome.ExternalRef{
			Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://work.atlassian.net", ContainerKey: "ABC",
			ExternalID: "10001", ExternalKey: "ABC-1", URL: "https://work.atlassian.net/browse/ABC-1",
		},
	}, games.added[0])
	assert.Equal(t, "Story", games.added[1].Type)
	assert.Equal(t, int32(99), games.added[1].Priority)
}

func TestHandlePokerImportRefusals(t *testing.T) {
	tests := []struct {
		name    string
		games   importerStub
		err     error
		body    string
		status  int
		code    string
		fetched bool
	}{
		{name: "not a facilitator, so the tool isn't called", games: importerStub{refused: errors.New("no")},
			body: importBody, status: http.StatusForbidden, code: "REQUIRES_FACILITATOR"},
		{name: "no keys", body: `{"connectionId":"b3a1f6de-2b1c-4a57-8f1e-5a0f3c9e7d22","issueKeys":[]}`,
			status: http.StatusBadRequest, code: "CONNECTION_INVALID"},
		{name: "another person's connection", err: thunderdome.ErrConnectionNotFound, body: importBody,
			status: http.StatusNotFound, code: "CONNECTION_NOT_FOUND", fetched: true},
		{name: "a missing issue", err: &thunderdome.IssueQueryError{Message: "ABC-2 does not exist."}, body: importBody,
			status: http.StatusBadRequest, code: "ISSUE_QUERY_REJECTED: ABC-2 does not exist.", fetched: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			integrations := &issuesStub{err: tt.err}

			res := importStories(integrations, &tt.games, tt.body)

			assert.Equal(t, tt.status, res.Code)
			assert.Contains(t, res.Body.String(), tt.code)
			assert.Equal(t, tt.fetched, integrations.fetched != nil)
			assert.Nil(t, tt.games.added)
		})
	}
}

func TestImportedStoriesAskForImagesOnlyWhereThereAreSome(t *testing.T) {
	conn := thunderdome.Connection{ID: "c1", Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net"}
	issues := []thunderdome.ExternalIssue{
		{ID: "1", Key: "ABC-1", Title: "With", ImageHTML: `<img src="https://a.atlassian.net/s.png">`},
		{ID: "2", Key: "ABC-2", Title: "Without"},
	}

	asked := importedStories(conn, issues, "u1", true)
	assert.Equal(t, &thunderdome.StoryImageCopy{
		UserID: "u1", ConnectionID: "c1", HTML: `<img src="https://a.atlassian.net/s.png">`,
	}, asked[0].Images)
	assert.Nil(t, asked[1].Images)

	for _, story := range importedStories(conn, issues, "u1", false) {
		assert.Nil(t, story.Images)
	}
}
