package wikiapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiHomeStub struct {
	WikiDataSvc
	wikiID   string
	err      error
	calls    []string
	searched thunderdome.WikiSearchParams
	display  thunderdome.WikiPageDisplay
}

func (s *wikiHomeStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return s.wikiID, nil
}

func (s *wikiHomeStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiHomeStub) GetHome(context.Context, string) (*thunderdome.WikiHome, error) {
	s.calls = append(s.calls, "home")
	return &thunderdome.WikiHome{HomePageID: testPageID, PinnedIDs: []string{testEntityID}}, s.err
}

func (s *wikiHomeStub) SetHomePage(_ context.Context, _ string, pageID string) error {
	s.calls = append(s.calls, "set-home:"+pageID)
	return s.err
}

func (s *wikiHomeStub) SetPagePinned(_ context.Context, _ string, pageID string, userID string, pinned bool) error {
	s.calls = append(s.calls, "pin:"+pageID+":"+userID+":"+map[bool]string{true: "on", false: "off"}[pinned])
	return s.err
}

func (s *wikiHomeStub) RecordPageView(_ context.Context, _ string, pageID string, userID string) error {
	s.calls = append(s.calls, "view:"+pageID+":"+userID)
	return s.err
}

func (s *wikiHomeStub) ListRecentPages(_ context.Context, _ string, userID string) ([]*thunderdome.WikiRecentPage, error) {
	s.calls = append(s.calls, "recent:"+userID)
	return []*thunderdome.WikiRecentPage{{ID: testPageID, Title: "Plans"}}, s.err
}

func (s *wikiHomeStub) SetPageDisplay(_ context.Context, _ string, _ string, display thunderdome.WikiPageDisplay) error {
	s.calls, s.display = append(s.calls, "display"), display
	return s.err
}

func (s *wikiHomeStub) GetPage(context.Context, string, string) (*thunderdome.WikiPage, error) {
	return &thunderdome.WikiPage{BodyHTML: "<p>saved</p>"}, nil
}

func (s *wikiHomeStub) SearchPages(_ context.Context, _ string, params thunderdome.WikiSearchParams) (
	[]*thunderdome.WikiSearchResult, int, error,
) {
	s.searched = params
	return []*thunderdome.WikiSearchResult{}, 0, s.err
}

func TestWikiHomeHandlers(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	serve := func(stub *wikiHomeStub, handler func(*Service) http.HandlerFunc, method, body, role string) (int, string) {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		rec := serveProject(handler(s), method, body, "REGISTERED", role, path)
		return rec.Code, rec.Body.String()
	}
	getHome := func(s *Service) http.HandlerFunc { return s.handleGetWikiHome("projectId") }
	setHome := func(s *Service) http.HandlerFunc { return s.handleWikiHomeSet("projectId") }
	pin := func(s *Service) http.HandlerFunc { return s.handleWikiPagePin("projectId") }
	recent := func(s *Service) http.HandlerFunc { return s.handleGetWikiRecent("projectId") }
	display := func(s *Service) http.HandlerFunc { return s.handleWikiPageDisplay("projectId") }

	t.Run("the home page and the pinned pages are read by everyone who reads the wiki", func(t *testing.T) {
		code, body := serve(&wikiHomeStub{wikiID: "wiki"}, getHome, http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"homePageId":"`+testPageID+`"`)
		assert.Contains(t, body, `"pinnedIds":["`+testEntityID+`"]`)
	})

	t.Run("a wiki nobody has written in has no home and nothing pinned", func(t *testing.T) {
		stub := &wikiHomeStub{}
		code, body := serve(stub, getHome, http.MethodGet, "", "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"homePageId":""`)
		assert.Contains(t, body, `"pinnedIds":[]`)
		assert.Empty(t, stub.calls)
	})

	t.Run("the home page is chosen with a page ID, or taken away with none", func(t *testing.T) {
		stub := &wikiHomeStub{}
		code, _ := serve(stub, setHome, http.MethodPut, `{"pageId":"`+testPageID+`"}`, "ADMIN")
		assert.Equal(t, http.StatusOK, code)
		code, _ = serve(stub, setHome, http.MethodPut, `{"pageId":""}`, "ADMIN")
		assert.Equal(t, http.StatusOK, code)
		code, _ = serve(stub, setHome, http.MethodPut, `{"pageId":"home"}`, "ADMIN")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Equal(t, []string{"set-home:" + testPageID, "set-home:"}, stub.calls)
	})

	t.Run("a page that isn't there can't be the home page", func(t *testing.T) {
		code, body := serve(&wikiHomeStub{err: thunderdome.ErrWikiPageNotFound}, setHome, http.MethodPut,
			`{"pageId":"`+testPageID+`"}`, "ADMIN")
		assert.Equal(t, http.StatusNotFound, code)
		assert.Contains(t, body, "WIKI_PAGE_NOT_FOUND")
	})

	t.Run("a page is pinned and unpinned by who pins it", func(t *testing.T) {
		stub := &wikiHomeStub{}
		code, _ := serve(stub, pin, http.MethodPut, `{"pinned":true}`, "ADMIN")
		assert.Equal(t, http.StatusOK, code)
		code, _ = serve(stub, pin, http.MethodPut, `{"pinned":false}`, "ADMIN")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, []string{"pin:" + testPageID + ":" + testUserID + ":on", "pin:" + testPageID + ":" + testUserID + ":off"}, stub.calls)
	})

	t.Run("a viewer can't pin, as the wiki is read only to them", func(t *testing.T) {
		stub := &wikiHomeStub{}
		code, _ := serve(stub, pin, http.MethodPut, `{"pinned":true}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		assert.Empty(t, stub.calls)
	})

	t.Run("a full wiki says so", func(t *testing.T) {
		code, body := serve(&wikiHomeStub{err: thunderdome.ErrWikiPinnedFull}, pin, http.MethodPut, `{"pinned":true}`, "ADMIN")
		assert.Equal(t, http.StatusConflict, code)
		assert.Contains(t, body, "WIKI_PINNED_FULL")
	})

	t.Run("the person's own recent pages are listed, to viewers too", func(t *testing.T) {
		stub := &wikiHomeStub{wikiID: "wiki"}
		code, body := serve(stub, recent, http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"title":"Plans"`)
		assert.Equal(t, []string{"recent:" + testUserID}, stub.calls)
	})

	t.Run("how the subpages show is set by editors, to a way that exists", func(t *testing.T) {
		stub := &wikiHomeStub{wikiID: "wiki"}
		code, _ := serve(stub, display, http.MethodPut, `{"childrenSort":"title","showChildren":true}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, body := serve(stub, display, http.MethodPut, `{"childrenSort":"random"}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Contains(t, body, "WIKI_DISPLAY_INVALID")
		assert.Empty(t, stub.calls)
		code, _ = serve(stub, display, http.MethodPut, `{"childrenSort":"changed","showChildren":true}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, thunderdome.WikiPageDisplay{ChildrenSort: "changed", ShowChildren: true}, stub.display)
		code, _ = serve(stub, display, http.MethodPut, `{}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, thunderdome.WikiChildrenSortManual, stub.display.ChildrenSort, "none is by hand")
	})
}

func TestWikiPageViewIsRecordedOnlyWhenAsked(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	for name, tt := range map[string]struct {
		query string
		calls []string
	}{
		"a page read by a tool is not a page opened": {"", nil},
		"a page opened in the app is":                {"?recent=true", []string{"view:" + testPageID + ":" + testUserID}},
		"anything else is not":                       {"?recent=yes", nil},
	} {
		t.Run(name, func(t *testing.T) {
			stub := &wikiHomeStub{wikiID: "wiki"}
			s := wikiService(&wikiStub{})
			s.WikiDataSvc = stub
			req := httptest.NewRequest(http.MethodGet, "/"+tt.query, strings.NewReader(""))
			for key, value := range path {
				req.SetPathValue(key, value)
			}
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
			ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, "VIEWER")
			rec := httptest.NewRecorder()
			s.handleGetWikiPage("projectId")(rec, req.WithContext(ctx))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.calls, stub.calls)
		})
	}
}

func TestSearchWikiPagesStaysInTheWiki(t *testing.T) {
	path := map[string]string{"projectId": testProjectID}
	run := func(stub *wikiHomeStub, query string) int {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		req := httptest.NewRequest(http.MethodGet, "/?"+query, nil)
		for key, value := range path {
			req.SetPathValue(key, value)
		}
		ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
		ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
		ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, "VIEWER")
		rec := httptest.NewRecorder()
		s.handleSearchWikiPages("projectId")(rec, req.WithContext(ctx))

		return rec.Code
	}

	t.Run("searches the wiki of the owner, which readers may", func(t *testing.T) {
		stub := &wikiHomeStub{wikiID: "wiki"}
		assert.Equal(t, http.StatusOK, run(stub, "q=plans&limit=5&ownerId="+testEntityID))
		assert.Equal(t, thunderdome.WikiSearchParams{
			Search: "plans", WikiID: "wiki", OwnerID: testEntityID, Limit: 5,
		}, stub.searched)
	})

	t.Run("finds nothing where nothing has been written, without searching", func(t *testing.T) {
		stub := &wikiHomeStub{}
		assert.Equal(t, http.StatusOK, run(stub, "q=plans"))
		assert.Empty(t, stub.searched.Search)
	})

	t.Run("wants words, an owner or days", func(t *testing.T) {
		assert.Equal(t, http.StatusBadRequest, run(&wikiHomeStub{wikiID: "wiki"}, "q="))
		assert.Equal(t, http.StatusBadRequest, run(&wikiHomeStub{wikiID: "wiki"}, "q=a&changedTo=soon"))
	})
}

func (s *wikiHomeStub) ResolveLinks(context.Context, []thunderdome.WikiLinkRef, string) ([]*thunderdome.WikiResolvedLink, error) {
	return []*thunderdome.WikiResolvedLink{}, nil
}
