package wikiapi

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiImportStub struct {
	wikiStub
	imported []thunderdome.WikiImportPage
}

func (s *wikiImportStub) ListPages(context.Context, string) ([]*thunderdome.WikiPageSummary, error) {
	return []*thunderdome.WikiPageSummary{}, nil
}

func (s *wikiImportStub) ImportPages(_ context.Context, _ string, _ string, _ *string, pages []thunderdome.WikiImportPage) error {
	s.imported = pages
	return nil
}

func confluenceZip(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for name, content := range map[string]string{
		"TD/index.html": `<ul><li><a href="Home_1.html">Home</a></li></ul>`,
		"TD/Home_1.html": `<div id="main-content"><p>Welcome <a href="Home_1.html">home</a></p>` +
			`<script>alert(1)</script></div>`,
	} {
		file, err := archive.Create(name)
		require.NoError(t, err)
		_, err = file.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())

	return out.Bytes()
}

func TestWikiConfluenceImport(t *testing.T) {
	tests := []struct {
		name          string
		role          string
		contentType   string
		body          []byte
		subscriptions bool
		wantStatus    int
		wantBody      string
	}{
		{name: "brings the pages in", role: thunderdome.AdminUserType, contentType: "application/zip",
			wantStatus: http.StatusOK, wantBody: `"pages":1`},
		{name: "is for admins", role: "MEMBER", contentType: "application/zip",
			wantStatus: http.StatusForbidden, wantBody: "WIKI_PAGE_FORBIDDEN"},
		{name: "needs a subscription", role: thunderdome.AdminUserType, contentType: "application/zip",
			subscriptions: true, wantStatus: http.StatusForbidden,
			wantBody: "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"},
		{name: "not from a type another site can send", role: thunderdome.AdminUserType, contentType: "text/plain",
			wantStatus: http.StatusBadRequest, wantBody: "CONFLUENCE_EXPORT_INVALID"},
		{name: "is a zip", role: thunderdome.AdminUserType, contentType: "application/zip", body: []byte("hi"),
			wantStatus: http.StatusBadRequest, wantBody: "CONFLUENCE_EXPORT_INVALID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiImportStub{}
			s := wikiService(&wikiStub{})
			s.WikiDataSvc = stub
			s.Config.PathPrefix = "/pre"
			s.Config.SubscriptionsEnabled = tt.subscriptions
			s.Guard.Options.SubscriptionsEnabled = s.Config.SubscriptionsEnabled
			s.TeamDataSvc = &unsubscribedTeam{}
			body := tt.body
			if body == nil {
				body = confluenceZip(t)
			}

			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
			req.Header.Set("Content-Type", tt.contentType)
			req.SetPathValue("teamId", testEntityID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserTeamRoles,
				&thunderdome.UserTeamRoleInfo{TeamRole: &tt.role})
			rec := httptest.NewRecorder()
			s.handleWikiConfluenceImport("teamId")(rec, req.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			if tt.wantStatus != http.StatusOK {
				assert.Empty(t, stub.imported)
				return
			}
			require.Len(t, stub.imported, 1)
			assert.Equal(t, `<p>Welcome <a href="/pre/team/`+testEntityID+`/wiki/`+stub.imported[0].ID+
				`">home</a></p>`, stub.imported[0].BodyHTML)
		})
	}
}

type unsubscribedTeam struct{ TeamDataSvc }

func (unsubscribedTeam) TeamIsSubscribed(context.Context, string) (bool, error) { return false, nil }

type spaceStub struct {
	IntegrationSvc
	source wikiimport.Source
	err    error
	asked  string
}

func (s *spaceStub) ReadSpace(_ context.Context, _ integration.Actor, connectionID string, spaceKey string, _ int,
) (wikiimport.Source, error) {
	s.asked = connectionID + " " + spaceKey
	return s.source, s.err
}

func TestWikiConnectionImport(t *testing.T) {
	zipped := confluenceZip(t)
	source, err := wikiimport.OpenExport(bytes.NewReader(zipped), int64(len(zipped)))
	require.NoError(t, err)

	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "brings the space in", body: `{"connectionId":"` + testPageID + `","spaceKey":"ENG"}`,
			wantStatus: http.StatusOK, wantBody: `"pages":1`},
		{name: "needs a space", body: `{"connectionId":"` + testPageID + `"}`, wantStatus: http.StatusBadRequest},
		{name: "says a space is too large", body: `{"connectionId":"` + testPageID + `","spaceKey":"ENG"}`,
			err: wikiimport.ErrTooLarge, wantStatus: http.StatusRequestEntityTooLarge,
			wantBody: "CONFLUENCE_EXPORT_TOO_LARGE"},
		{name: "says the token was refused", body: `{"connectionId":"` + testPageID + `","spaceKey":"ENG"}`,
			err: thunderdome.ErrConnectionReconnectRequired, wantStatus: http.StatusBadRequest,
			wantBody: "CONNECTION_RECONNECT_REQUIRED"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiImportStub{}
			s := wikiService(&wikiStub{})
			s.WikiDataSvc = stub
			s.IntegrationSvc = &spaceStub{source: source, err: tt.err}

			rec := serveProject(s.handleWikiConnectionImport("teamId"), http.MethodPost, tt.body,
				thunderdome.AdminUserType, "", map[string]string{"teamId": testEntityID})

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
