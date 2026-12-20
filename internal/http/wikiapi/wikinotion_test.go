package wikiapi

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiNotionStub struct {
	wikiImportStub
	under *string
}

func (s *wikiNotionStub) ImportPages(ctx context.Context, wikiID string, userID string, under *string,
	pages []thunderdome.WikiImportPage,
) error {
	s.under = under
	return s.wikiImportStub.ImportPages(ctx, wikiID, userID, under, pages)
}

func notionZip(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for name, content := range map[string]string{
		"Home 11111111111111111111111111111111.md":   "# Home\n\nHello [there](Home%2011111111111111111111111111111111.md)\n",
		"Tasks 22222222222222222222222222222222.csv": "Name\nA\n",
	} {
		file, err := archive.Create(name)
		require.NoError(t, err)
		_, err = file.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())

	return out.Bytes()
}

func TestWikiNotionImport(t *testing.T) {
	tests := []struct {
		name          string
		role          string
		query         string
		contentType   string
		body          []byte
		subscriptions bool
		wantStatus    int
		wantBody      string
		wantUnder     string
	}{
		{name: "brings the pages in", role: "MEMBER", contentType: "application/zip",
			wantStatus: http.StatusOK, wantBody: `"skippedDatabases":["Tasks"]`},
		{name: "needs no subscription", role: "MEMBER", contentType: "application/zip", subscriptions: true,
			wantStatus: http.StatusOK, wantBody: `"pages":1`},
		{name: "goes under a page", role: "MEMBER", contentType: "application/zip", query: "?parentId=" + testPageID,
			wantStatus: http.StatusOK, wantBody: `"pages":1`, wantUnder: testPageID},
		{name: "a parent is an ID", role: "MEMBER", contentType: "application/zip", query: "?parentId=top",
			wantStatus: http.StatusBadRequest, wantBody: "WIKI_PARENT_INVALID"},
		{name: "not for those who only read", role: thunderdome.EntityViewerUserType, contentType: "application/zip",
			wantStatus: http.StatusForbidden},
		{name: "not from a type another site can send", role: "MEMBER", contentType: "text/plain",
			wantStatus: http.StatusBadRequest, wantBody: "NOTION_EXPORT_INVALID"},
		{name: "is a zip", role: "MEMBER", contentType: "application/zip", body: []byte("hi"),
			wantStatus: http.StatusBadRequest, wantBody: "NOTION_EXPORT_INVALID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiNotionStub{}
			s := wikiService(&wikiStub{})
			s.WikiDataSvc = stub
			s.Config.SubscriptionsEnabled = tt.subscriptions
			s.Guard.Options.SubscriptionsEnabled = s.Config.SubscriptionsEnabled
			s.TeamDataSvc = &unsubscribedTeam{}
			body := tt.body
			if body == nil {
				body = notionZip(t)
			}

			req := httptest.NewRequest(http.MethodPost, "/"+tt.query, bytes.NewReader(body))
			req.Header.Set("Content-Type", tt.contentType)
			req.SetPathValue("teamId", testEntityID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserTeamRoles, &thunderdome.UserTeamRoleInfo{TeamRole: &tt.role})
			rec := httptest.NewRecorder()
			s.handleWikiNotionImport("teamId")(rec, req.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			if tt.wantStatus != http.StatusOK {
				assert.Empty(t, stub.imported)
				return
			}
			require.Len(t, stub.imported, 1)
			assert.Equal(t, "Home", stub.imported[0].Title)
			if tt.wantUnder == "" {
				assert.Nil(t, stub.under)
			} else {
				require.NotNil(t, stub.under)
				assert.Equal(t, tt.wantUnder, *stub.under)
			}
		})
	}
}

type notionStub struct {
	IntegrationSvc
	pages  []wikiimport.NotionPage
	source wikiimport.Source
	err    error
	asked  []string
}

func (s *notionStub) WikiPages(_ context.Context, _ integration.Actor, connectionID string) ([]wikiimport.NotionPage, error) {
	s.asked = []string{connectionID}
	return s.pages, s.err
}

func (s *notionStub) ReadWikiPages(_ context.Context, _ integration.Actor, connectionID string, pageIDs []string,
) (wikiimport.Source, error) {
	s.asked = append([]string{connectionID}, pageIDs...)
	return s.source, s.err
}

// notionSource is one page, as read from Notion
type notionSource struct{}

func (notionSource) Pages(int) ([]wikiimport.Page, error) {
	return []wikiimport.Page{{Ref: "n1", Title: "Roadmap", Body: "<p>Ship it</p>", Editor: true}}, nil
}

func (notionSource) Read(string, int64) ([]byte, bool) { return nil, false }

func (notionSource) Err() error { return nil }

func TestWikiNotionAPI(t *testing.T) {
	good := `"connectionId":"` + testPageID + `"`

	tests := []struct {
		name          string
		pages         bool
		body          string
		err           error
		subscriptions bool
		wantStatus    int
		wantBody      string
	}{
		{name: "lists the pages", pages: true, body: `{` + good + `}`, wantStatus: http.StatusOK,
			wantBody: `"title":"Roadmap"`},
		{name: "lists for subscribers only", pages: true, body: `{` + good + `}`, subscriptions: true,
			wantStatus: http.StatusForbidden, wantBody: "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"},
		{name: "says the token was refused", pages: true, body: `{` + good + `}`,
			err: thunderdome.ErrConnectionUnauthorized, wantStatus: http.StatusBadRequest,
			wantBody: "CONNECTION_UNAUTHORIZED"},
		{name: "says Notion is down", pages: true, body: `{` + good + `}`, err: wikiimport.ErrUnavailable,
			wantStatus: http.StatusServiceUnavailable, wantBody: "IMPORT_SOURCE_UNAVAILABLE"},
		{name: "needs a connection", pages: true, body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "imports the pages chosen", body: `{` + good + `,"pageIds":["` + testPageID + `"],"parentId":"` +
			testPageID + `"}`, wantStatus: http.StatusOK, wantBody: `"pages":1`},
		{name: "imports for subscribers only", body: `{` + good + `,"pageIds":["` + testPageID + `"]}`,
			subscriptions: true, wantStatus: http.StatusForbidden, wantBody: "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"},
		{name: "needs pages", body: `{` + good + `}`, wantStatus: http.StatusBadRequest},
		{name: "pages are IDs", body: `{` + good + `,"pageIds":["home"]}`, wantStatus: http.StatusBadRequest},
		{name: "a page that wasn't shared", body: `{` + good + `,"pageIds":["` + testPageID + `"]}`,
			err: wikiimport.ErrNotionPage, wantStatus: http.StatusBadRequest, wantBody: "NOTION_PAGE_NOT_FOUND"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiNotionStub{}
			notion := &notionStub{
				pages:  []wikiimport.NotionPage{{ID: testPageID, Title: "Roadmap"}},
				source: notionSource{}, err: tt.err,
			}
			s := wikiService(&wikiStub{})
			s.WikiDataSvc = stub
			s.IntegrationSvc = notion
			s.Config.SubscriptionsEnabled = tt.subscriptions
			s.Guard.Options.SubscriptionsEnabled = s.Config.SubscriptionsEnabled
			s.TeamDataSvc = &unsubscribedTeam{}
			handler := s.handleWikiNotionAPIImport("teamId")
			if tt.pages {
				handler = s.handleWikiNotionPages("teamId")
			}

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("teamId", testEntityID)
			role := "MEMBER"
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserTeamRoles, &thunderdome.UserTeamRoleInfo{TeamRole: &role})
			rec := httptest.NewRecorder()
			handler(rec, req.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			if tt.wantStatus == http.StatusOK && !tt.pages {
				require.Len(t, stub.imported, 1)
				assert.Contains(t, stub.imported[0].BodyHTML, "Ship it")
				require.NotNil(t, stub.under)
				assert.Equal(t, []string{testPageID, testPageID}, notion.asked)
			}
		})
	}
}
