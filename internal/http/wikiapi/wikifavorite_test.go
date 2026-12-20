package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiFavoriteStub struct {
	WikiDataSvc
	userID, viewerID, pageID string
	favorite                 bool
	err                      error
}

func (s *wikiFavoriteStub) SetPageFavorite(_ context.Context, userID string, viewerID string, pageID string, favorite bool,
) error {
	s.userID, s.viewerID, s.pageID, s.favorite = userID, viewerID, pageID, favorite
	return s.err
}

func TestUserWikiFavorite(t *testing.T) {
	path := map[string]string{"userId": testUserID, "pageId": testPageID}

	stub := &wikiFavoriteStub{}
	service := wikiService(&wikiStub{})
	service.WikiDataSvc = stub
	rec := serveProject(service.handleUserWikiFavorite(true), http.MethodPut, "",
		"REGISTERED", "", path)
	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, wikiFavoriteStub{userID: testUserID, viewerID: testUserID, pageID: testPageID, favorite: true}, *stub)

	stub = &wikiFavoriteStub{err: thunderdome.ErrWikiPageNotFound}
	s := wikiService(&wikiStub{})
	s.WikiDataSvc = stub
	rec = serveProject(s.handleUserWikiFavorite(true), http.MethodPut, "", "REGISTERED", "", path)
	assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
}
