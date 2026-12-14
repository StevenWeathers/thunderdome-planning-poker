package http

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const testImageID = "0f8fad5b-d9cb-469f-a165-70867728950e"

type wikiShareStub struct {
	WikiDataSvc
	asked string
}

func (s *wikiShareStub) GetSharedPage(_ context.Context, token string) (*thunderdome.SharedWikiPage, error) {
	if token != "token" {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	return &thunderdome.SharedWikiPage{
		Title: "Plan", WikiID: "wiki", Cover: "color:blue",
		BodyHTML: `<p><img src="/api/teams/t/wiki/files/` + testImageID + `"></p>`,
	}, nil
}

func (s *wikiShareStub) GetImage(_ context.Context, wikiID string, imageID string) (*thunderdome.ProjectImage, error) {
	s.asked = wikiID + " " + imageID
	return &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("png")}, nil
}

func TestSharedWikiPage(t *testing.T) {
	stub := &wikiShareStub{}
	s := wikiService(&wikiStub{})
	s.WikiDataSvc = stub
	serve := func(handler http.HandlerFunc, path map[string]string) (int, string) {
		rec := serveProject(handler, http.MethodGet, "", "", "", path)
		return rec.Code, rec.Body.String()
	}

	code, body := serve(s.handleGetSharedWikiPage(), map[string]string{"token": "token"})
	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, body, "/api/shared/wiki-pages/token/files/"+testImageID)
	assert.NotContains(t, body, "/api/teams/t")
	assert.Contains(t, body, "color:blue")
	assert.NotContains(t, body, `"wiki"`, "nothing says which wiki it is")

	code, _ = serve(s.handleGetSharedWikiPage(), map[string]string{"token": "other"})
	assert.Equal(t, http.StatusNotFound, code)

	code, _ = serve(s.handleGetSharedWikiFile(), map[string]string{"token": "token", "fileId": testPageID})
	assert.Equal(t, http.StatusNotFound, code, "only the images the page shows")
	assert.Empty(t, stub.asked)
	code, body = serve(s.handleGetSharedWikiFile(), map[string]string{"token": "token", "fileId": testImageID})
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "png", body)
	assert.Equal(t, "wiki "+testImageID, stub.asked)
}
