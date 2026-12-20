package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiLinkStub struct {
	wikiStub
	kinds  []string
	search string
	viewer string
	limit  int
	err    error
}

func (s *wikiLinkStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiLinkStub) LinkTargets(_ context.Context, viewer string, kinds []string, search string,
) ([]*thunderdome.WikiLinkTarget, error) {
	s.viewer, s.kinds, s.search = viewer, kinds, search
	return []*thunderdome.WikiLinkTarget{{Kind: thunderdome.WikiLinkRetro, ID: "r1", Title: "Sprint retro"}}, s.err
}

func (s *wikiLinkStub) BrokenLinks(_ context.Context, _ string, limit int) ([]*thunderdome.WikiBrokenLink, error) {
	s.limit = limit
	return []*thunderdome.WikiBrokenLink{{PageID: "p1", PageTitle: "Hub", Kind: thunderdome.WikiLinkRetro, Text: "Old"}}, s.err
}

func TestWikiLinkHandlers(t *testing.T) {
	t.Run("the picker searches the kinds that are turned on for the person asking", func(t *testing.T) {
		stub := &wikiLinkStub{}
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		s.Config = &Config{FeatureRetro: true, FeaturePoker: true}

		rec := serveProjectQuery(s.handleGetLinkTargets(), "?q=%20sprint%20", "REGISTERED", "", nil)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "Sprint retro")
		assert.Equal(t, "sprint", stub.search)
		assert.Equal(t, testUserID, stub.viewer)
		assert.Equal(t, []string{thunderdome.WikiLinkRetro, thunderdome.WikiLinkGame}, stub.kinds)

		serveProjectQuery(s.handleGetLinkTargets(), "?q=x&kind=game", "REGISTERED", "", nil)
		assert.Equal(t, []string{thunderdome.WikiLinkGame}, stub.kinds)

		serveProjectQuery(s.handleGetLinkTargets(), "?q=x&kind=item", "REGISTERED", "", nil)
		assert.Empty(t, stub.kinds, "work items are not offered when projects are off")

		rec = serveProjectQuery(s.handleGetLinkTargets(), "?q=x&kind=page", "REGISTERED", "", nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		serveProjectQuery(s.handleGetLinkTargets(), "?q=x", "ADMIN", "", nil)
		assert.Empty(t, stub.viewer, "a global admin is searched as one")
	})

	t.Run("the broken links report is read by anyone who reads the wiki", func(t *testing.T) {
		stub := &wikiLinkStub{}
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		path := map[string]string{"projectId": testProjectID}

		rec := serveProject(s.handleGetWikiBrokenLinks("projectId"), http.MethodGet, "", "REGISTERED", "VIEWER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"text":"Old"`)
		assert.Equal(t, wikiBrokenLinksMax, stub.limit)

		stub.err = thunderdome.ErrWikiPageForbidden
		rec = serveProject(s.handleGetWikiBrokenLinks("projectId"), http.MethodGet, "", "REGISTERED", "MEMBER", path)
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}
