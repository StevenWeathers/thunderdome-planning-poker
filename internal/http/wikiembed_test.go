package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiEmbedStub struct {
	WikiDataSvc
	wikiID  string
	err     error
	wiki    string
	viewer  string
	queried thunderdome.WikiEmbedQuery
}

func (s *wikiEmbedStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return s.wikiID, nil
}

func (s *wikiEmbedStub) EmbeddedItems(_ context.Context, wikiID string, viewerID string, query thunderdome.WikiEmbedQuery,
) ([]*thunderdome.WikiEmbeddedItem, error) {
	s.wiki, s.viewer, s.queried = wikiID, viewerID, query
	return []*thunderdome.WikiEmbeddedItem{{Key: "TD-1", Title: "Plan", Assignees: []string{}}}, s.err
}

func TestWikiItemsHandler(t *testing.T) {
	path := map[string]string{"projectId": testProjectID}
	serve := func(stub *wikiEmbedStub, target, role string) (int, string) {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		req := httptest.NewRequest(http.MethodGet, target, nil)
		for name, value := range path {
			req.SetPathValue(name, value)
		}
		ctx := context.WithValue(req.Context(), contextKeyUserID, testUserID)
		ctx = context.WithValue(ctx, contextKeyUserType, "REGISTERED")
		ctx = context.WithValue(ctx, contextKeyUserProjectRole, role)
		rec := httptest.NewRecorder()
		s.handleGetWikiItems("projectId")(rec, req.WithContext(ctx))
		return rec.Code, rec.Body.String()
	}

	t.Run("the table's items are read by anyone who reads the wiki, as asked", func(t *testing.T) {
		stub := &wikiEmbedStub{wikiID: "wiki"}
		code, body := serve(stub, "/items?project=TD&status=open&type=Bug&sprint=current&release=1.0&assignee=me&label=ops&limit=5",
			"VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"key":"TD-1"`)
		assert.Equal(t, "wiki", stub.wiki)
		assert.Equal(t, testUserID, stub.viewer)
		assert.Equal(t, thunderdome.WikiEmbedQuery{
			Project: "TD", Status: "open", Type: "Bug", Sprint: "current", Release: "1.0", Assignee: "me", Label: "ops",
			UserID: testUserID, Limit: 5,
		}, stub.queried)
	})

	t.Run("a project that can't be used is not found, whatever the reason", func(t *testing.T) {
		code, body := serve(&wikiEmbedStub{wikiID: "wiki", err: thunderdome.ErrWikiEmbedProject}, "/items?project=XX", "MEMBER")
		assert.Equal(t, http.StatusNotFound, code)
		assert.Contains(t, body, "WIKI_EMBED_PROJECT_NOT_FOUND")
	})

	t.Run("a failure reads as an internal error", func(t *testing.T) {
		code, body := serve(&wikiEmbedStub{wikiID: "wiki", err: assert.AnError}, "/items?project=TD", "MEMBER")
		assert.Equal(t, http.StatusInternalServerError, code)
		assert.NotContains(t, body, assert.AnError.Error())
	})
}
