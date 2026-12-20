package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiWatchStub struct {
	WikiDataSvc
	viewerID string
	set      thunderdome.WikiPageWatch
	calls    int
	err      error
}

func (s *wikiWatchStub) ListWatchedPages(context.Context, string, string) ([]*thunderdome.WikiPageWatchEntry, error) {
	return []*thunderdome.WikiPageWatchEntry{{ID: testPageID, Title: "Plans"}}, s.err
}

func (s *wikiWatchStub) SetPageWatch(_ context.Context, _ string, viewerID string, _ string,
	watch thunderdome.WikiPageWatch,
) error {
	s.calls, s.viewerID, s.set = s.calls+1, viewerID, watch
	return s.err
}

func TestUserWikiWatch(t *testing.T) {
	path := map[string]string{"userId": testUserID, "pageId": testPageID}
	serve := func(stub *wikiWatchStub, handler func(*Service) http.HandlerFunc, method, body string) int {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		return serveProject(handler(s), method, body, "REGISTERED", "", path).Code
	}
	start := func(s *Service) http.HandlerFunc { return s.handleUserWikiWatch(true) }
	stop := func(s *Service) http.HandlerFunc { return s.handleUserWikiWatch(false) }
	list := func(s *Service) http.HandlerFunc { return s.handleGetUserWikiWatches() }

	stub := &wikiWatchStub{}
	assert.Equal(t, http.StatusOK, serve(stub, list, http.MethodGet, ""))

	assert.Equal(t, http.StatusOK, serve(stub, start, http.MethodPut, `{"includeChildren":true}`))
	assert.Equal(t, thunderdome.WikiPageWatch{Watching: true, IncludeChildren: true}, stub.set)
	assert.Equal(t, testUserID, stub.viewerID)
	assert.Equal(t, http.StatusOK, serve(stub, start, http.MethodPut, ``))
	assert.Equal(t, thunderdome.WikiPageWatch{Watching: true}, stub.set)
	assert.Equal(t, http.StatusOK, serve(stub, stop, http.MethodDelete, ""))
	assert.Equal(t, thunderdome.WikiPageWatch{}, stub.set)

	stub.err = thunderdome.ErrWikiPageNotFound
	assert.Equal(t, http.StatusNotFound, serve(stub, start, http.MethodPut, ""))
}
