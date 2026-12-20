package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiCloneStub struct {
	*wikiStub
	pageID, userID, title string
	withChildren          bool
	calls                 int
	err                   error
}

func (s *wikiCloneStub) ClonePage(_ context.Context, _ string, pageID string, userID string, title string,
	withChildren bool,
) (string, error) {
	s.calls++
	s.pageID, s.userID, s.title, s.withChildren = pageID, userID, title, withChildren
	return "p2", s.err
}

func TestWikiPageClone(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}

	tests := []struct {
		name       string
		body       string
		role       string
		wikiID     string
		err        error
		wantStatus int
		wantBody   string
		wantCalls  int
		wantTitle  string
		wantKids   bool
	}{
		{name: "copies a page", body: `{"title":"Copy of Plan"}`, wikiID: "w1", wantStatus: http.StatusOK,
			wantBody: "saved", wantCalls: 1, wantTitle: "Copy of Plan"},
		{name: "copies the pages below when asked", body: `{"includeChildren":true}`, wikiID: "w1",
			wantStatus: http.StatusOK, wantCalls: 1, wantKids: true},
		{name: "a viewer can't", body: `{}`, role: "VIEWER", wikiID: "w1", wantStatus: http.StatusForbidden},
		{name: "a wiki with nothing in it has no page", body: `{}`, wantStatus: http.StatusNotFound},
		{name: "a page that isn't there", body: `{}`, wikiID: "w1", err: thunderdome.ErrWikiPageNotFound,
			wantStatus: http.StatusNotFound, wantCalls: 1},
		{name: "a wiki that is full", body: `{}`, wikiID: "w1", err: thunderdome.ErrWikiFull,
			wantStatus: http.StatusConflict, wantBody: "WIKI_FULL", wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiCloneStub{wikiStub: &wikiStub{wikiID: tt.wikiID}, err: tt.err}
			s := wikiService(stub.wikiStub)
			s.WikiDataSvc = stub

			rec := serveProject(s.handleWikiPageClone("projectId"), http.MethodPost, tt.body, "REGISTERED", tt.role, path)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			assert.Equal(t, tt.wantCalls, stub.calls)
			if tt.wantCalls > 0 {
				assert.Equal(t, testPageID, stub.pageID)
				assert.Equal(t, testUserID, stub.userID)
				assert.Equal(t, tt.wantTitle, stub.title)
				assert.Equal(t, tt.wantKids, stub.withChildren)
			}
		})
	}
}
