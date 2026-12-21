package wikiapi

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

func (s *wikiShareStub) GetSharedPage(_ context.Context, token string, _ string) (*thunderdome.SharedWikiPage, error) {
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

const (
	treeRootID  = "1f8fad5b-d9cb-469f-a165-70867728950e"
	treeChildID = "2f8fad5b-d9cb-469f-a165-70867728950e"
	treeOtherID = "3f8fad5b-d9cb-469f-a165-70867728950e"
)

type wikiShareTreeStub struct {
	WikiDataSvc
	askedPage string
	subpages  []bool
}

func (s *wikiShareTreeStub) GetSharedPage(_ context.Context, token string, pageID string) (*thunderdome.SharedWikiPage, error) {
	s.askedPage = pageID
	if token != "token" || (pageID != "" && pageID != treeRootID && pageID != treeChildID) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	tree := []*thunderdome.SharedWikiPageSummary{
		{ID: treeRootID, Title: "Home"}, {ID: treeChildID, ParentID: &[]string{treeRootID}[0], Title: "Guide"},
	}
	page := &thunderdome.SharedWikiPage{
		ID: treeRootID, RootID: treeRootID, Title: "Home", WikiID: "wiki", Tree: tree,
		BodyHTML: `<p><a href="/teams/t/wiki/` + treeChildID + `#setup">Guide</a> <a href="/teams/t/wiki/` + treeOtherID +
			`">Secret</a> <a href="/teams/t/wiki/` + treeRootID + `">Home</a> <img src="/api/teams/t/wiki/files/` + testImageID + `"></p>`,
	}
	if pageID == treeChildID {
		page.ID, page.Title = treeChildID, "Guide"
	}

	return page, nil
}

func (s *wikiShareTreeStub) GetPageShare(context.Context, string, string) (*thunderdome.WikiShare, error) {
	return &thunderdome.WikiShare{Token: "token", Subpages: true}, nil
}

func (s *wikiShareTreeStub) CreatePageShare(_ context.Context, _ string, _ string, subpages bool) (string, error) {
	s.subpages = append(s.subpages, subpages)
	return "token", nil
}

func (s *wikiShareTreeStub) GetImage(context.Context, string, string) (*thunderdome.ProjectImage, error) {
	return &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("png")}, nil
}

func TestSharedWikiTree(t *testing.T) {
	stub := &wikiShareTreeStub{}
	s := wikiService(&wikiStub{})
	s.WikiDataSvc = stub
	serve := func(handler http.HandlerFunc, path map[string]string) (int, string) {
		rec := serveProject(handler, http.MethodGet, "", "", "", path)
		return rec.Code, rec.Body.String()
	}

	t.Run("links lead to the pages of the tree and are text for any other", func(t *testing.T) {
		code, body := serve(s.handleGetSharedWikiPage(), map[string]string{"token": "token"})
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `href=\"/shared/wiki/token/`+treeChildID+`#setup\"`)
		assert.Contains(t, body, `href=\"/shared/wiki/token\"`, "the page of the link is the link")
		assert.Contains(t, body, "Secret")
		assert.NotContains(t, body, treeOtherID, "nothing of a page outside the tree, not even its address")
		assert.NotContains(t, body, "/teams/t/wiki/")
		assert.Contains(t, body, `"tree":[{"id":"`+treeRootID+`","parentId":null`)
	})

	t.Run("a sub page is asked for by its ID, and its images are served by it", func(t *testing.T) {
		code, body := serve(s.handleGetSharedWikiPage(), map[string]string{"token": "token", "pageId": treeChildID})
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, treeChildID, stub.askedPage)
		assert.Contains(t, body, "/api/shared/wiki-pages/token/pages/"+treeChildID+"/files/"+testImageID)

		code, _ = serve(s.handleGetSharedWikiFile(),
			map[string]string{"token": "token", "pageId": treeChildID, "fileId": testImageID})
		assert.Equal(t, http.StatusOK, code)
		code, _ = serve(s.handleGetSharedWikiFile(),
			map[string]string{"token": "token", "pageId": treeChildID, "fileId": treeOtherID})
		assert.Equal(t, http.StatusNotFound, code, "only the images the page shows")
	})

	t.Run("a page outside the tree is not found", func(t *testing.T) {
		code, _ := serve(s.handleGetSharedWikiPage(), map[string]string{"token": "token", "pageId": treeOtherID})
		assert.Equal(t, http.StatusNotFound, code)
		code, _ = serve(s.handleGetSharedWikiFile(),
			map[string]string{"token": "token", "pageId": treeOtherID, "fileId": testImageID})
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("a link is made for the page, or with its sub pages", func(t *testing.T) {
		path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
		create := func(body string) (int, string) {
			rec := serveProject(s.handleWikiShareCreate("projectId"), http.MethodPost, body, "ADMIN", "ADMIN", path)
			return rec.Code, rec.Body.String()
		}

		code, _ := create("")
		assert.Equal(t, http.StatusOK, code)
		code, body := create(`{"subpages":true}`)
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"subpages":true`)
		code, _ = create(`{"subpages":`)
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Equal(t, []bool{false, true}, stub.subpages)

		rec := serveProject(s.handleGetWikiShare("projectId"), http.MethodGet, "", "ADMIN", "ADMIN", path)
		assert.Contains(t, rec.Body.String(), `"subpages":true`)
	})
}

func (s *wikiShareTreeStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

type wikiShareLockedStub struct{ wikiShareTreeStub }

func (s *wikiShareLockedStub) GetPageShare(context.Context, string, string) (*thunderdome.WikiShare, error) {
	return &thunderdome.WikiShare{Token: "token", Lock: &thunderdome.ShareLock{Reason: "abuse"}}, nil
}

func (s *wikiShareLockedStub) CreatePageShare(context.Context, string, string, bool) (string, error) {
	return "", thunderdome.ErrPublicLinkLocked
}

// the data service finds nothing by the link of what is locked
func (s *wikiShareLockedStub) GetSharedPage(context.Context, string, string) (*thunderdome.SharedWikiPage, error) {
	return nil, thunderdome.ErrWikiPageNotFound
}

func TestWikiShareLocked(t *testing.T) {
	s := wikiService(&wikiStub{})
	s.WikiDataSvc = &wikiShareLockedStub{}
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}

	rec := serveProject(s.handleWikiShareCreate("projectId"), http.MethodPost, "", "ADMIN", "ADMIN", path)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Contains(t, rec.Body.String(), "PUBLIC_LINK_LOCKED")

	rec = serveProject(s.handleGetWikiShare("projectId"), http.MethodGet, "", "ADMIN", "ADMIN", path)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"locked":true,"lockReason":"abuse"`)

	for name, handler := range map[string]http.HandlerFunc{
		"page": s.handleGetSharedWikiPage(), "file": s.handleGetSharedWikiFile(),
	} {
		for _, pageID := range []string{"", testPageID} {
			rec = serveProject(handler, http.MethodGet, "", "", "",
				map[string]string{"token": "token", "pageId": pageID, "fileId": testImageID})
			assert.Equal(t, http.StatusNotFound, rec.Code, name)
		}
	}
}
