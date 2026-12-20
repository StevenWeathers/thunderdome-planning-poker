package wikiapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiStub struct {
	WikiDataSvc
	wikiID   string
	err      error
	input    thunderdome.WikiPageInput
	version  int
	admin    bool
	calls    int
	limit    int
	image    thunderdome.ProjectImage
	maxTotal int64
	scope    thunderdome.WikiScope
	searched string
	look     thunderdome.WikiPageLook
}

func (s *wikiStub) WikiID(_ context.Context, scope thunderdome.WikiScope) (string, error) {
	s.scope = scope
	return s.wikiID, nil
}

func (s *wikiStub) EnsureWiki(_ context.Context, scope thunderdome.WikiScope) (string, error) {
	s.scope = scope
	return "w1", nil
}

func (s *wikiStub) GetPage(context.Context, string, string) (*thunderdome.WikiPage, error) {
	return &thunderdome.WikiPage{BodyHTML: "<p>saved</p>"}, nil
}

func (s *wikiStub) CreatePage(_ context.Context, _ string, _ string, _ *string, input thunderdome.WikiPageInput) (string, error) {
	s.calls++
	s.input = input
	return "p1", s.err
}

func (s *wikiStub) UpdatePage(_ context.Context, _ string, _ string, _ string, version int, input thunderdome.WikiPageInput) error {
	s.calls++
	s.input, s.version = input, version
	return s.err
}

func (s *wikiStub) ListVersions(_ context.Context, _ string, _ string, limit int, _ int) ([]*thunderdome.WikiPageVersionSummary, error) {
	s.limit = limit
	return []*thunderdome.WikiPageVersionSummary{}, s.err
}

func (s *wikiStub) GetVersion(_ context.Context, _ string, _ string, version int) (*thunderdome.WikiPageVersion, error) {
	s.version = version
	return &thunderdome.WikiPageVersion{BodyHTML: "<p>then</p>"}, s.err
}

func (s *wikiStub) ListTrash(context.Context, string) ([]*thunderdome.WikiTrashedPage, error) {
	s.calls++
	return []*thunderdome.WikiTrashedPage{}, s.err
}

func (s *wikiStub) RestorePage(_ context.Context, _ string, _ string, _ string, admin bool) error {
	s.admin = admin
	return s.err
}

func (s *wikiStub) DeletePage(_ context.Context, _ string, _ string, _ string, admin bool) error {
	s.admin = admin
	return s.err
}

func wikiService(stub *wikiStub) *Service {
	return &Service{Config: &Config{}, Guard: &access.Guard{Logger: otelzap.New(zap.NewNop())}, Logger: otelzap.New(zap.NewNop()),
		WikiDataSvc: stub}
}

const testPageID = "0b0a1d8e-4a57-4f4e-9f43-2d4f9b0f3a11"

func TestWikiPageSaves(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}

	tests := []struct {
		name       string
		create     bool
		body       string
		wikiID     string
		err        error
		wantStatus int
		wantBody   string
		wantCalls  int
	}{
		{name: "creates a page", create: true, body: `{"title":" Plan ","bodyHtml":"<p>x</p>"}`,
			wantStatus: http.StatusOK, wantBody: "saved", wantCalls: 1},
		{name: "needs a title", create: true, body: `{"title":"   "}`,
			wantStatus: http.StatusBadRequest, wantBody: "WIKI_PAGE_INVALID"},
		{name: "a parent is an ID", create: true, body: `{"title":"a","parentId":"top"}`,
			wantStatus: http.StatusBadRequest},
		{name: "takes no more than a megabyte", create: true,
			body:       `{"title":"a","bodyHtml":"` + strings.Repeat("x", thunderdome.WikiPageMaxBytes) + `"}`,
			wantStatus: http.StatusRequestEntityTooLarge, wantBody: "REQUEST_TOO_LARGE"},
		{name: "saves a page", body: `{"title":"Plan","version":3}`, wikiID: "w1",
			wantStatus: http.StatusOK, wantBody: "saved", wantCalls: 1},
		{name: "a save says the version it started from", body: `{"title":"Plan"}`, wikiID: "w1",
			wantStatus: http.StatusBadRequest},
		{name: "says when someone else saved first", body: `{"title":"Plan","version":3}`, wikiID: "w1",
			err: thunderdome.ErrWikiPageChanged, wantStatus: http.StatusConflict, wantBody: "WIKI_PAGE_CHANGED",
			wantCalls: 1},
		{name: "a project with no wiki has no pages", body: `{"title":"Plan","version":1}`,
			wantStatus: http.StatusNotFound, wantBody: "WIKI_PAGE_NOT_FOUND"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiStub{wikiID: tt.wikiID, err: tt.err}
			handler, method := wikiService(stub).handleWikiPageUpdate("projectId"), http.MethodPut
			if tt.create {
				handler, method = wikiService(stub).handleWikiPageCreate("projectId"), http.MethodPost
			}

			rec := serveProject(handler, method, tt.body, "REGISTERED", "MEMBER", path)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			assert.Equal(t, tt.wantCalls, stub.calls)
			if tt.wantStatus == http.StatusOK {
				assert.Equal(t, "Plan", stub.input.Title)
			}
		})
	}
}

func TestWikiPageDelete(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}

	for role, admin := range map[string]bool{"ADMIN": true, "MEMBER": false} {
		stub := &wikiStub{wikiID: "w1"}
		rec := serveProject(wikiService(stub).handleWikiPageDelete("projectId"), http.MethodDelete, "", "REGISTERED", role, path)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, admin, stub.admin, role)
	}

	stub := &wikiStub{wikiID: "w1", err: thunderdome.ErrWikiPageForbidden}
	rec := serveProject(wikiService(stub).handleWikiPageDelete("projectId"), http.MethodDelete, "", "REGISTERED", "MEMBER", path)
	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestWikiHistoryAndTrash(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID, "version": "2"}
	stub := &wikiStub{wikiID: "w1"}
	svc := wikiService(stub)
	get := func(handler http.HandlerFunc, role string, path map[string]string) *httptest.ResponseRecorder {
		return serveProject(handler, http.MethodGet, "", "REGISTERED", role, path)
	}

	rec := get(svc.handleGetWikiPageVersion("projectId"), "VIEWER", path)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "then")
	assert.Equal(t, 2, stub.version)

	for _, version := range []string{"0", "-1", "x", "9999999999"} {
		rec = get(svc.handleGetWikiPageVersion("projectId"), "MEMBER",
			map[string]string{"projectId": testProjectID, "pageId": testPageID, "version": version})
		assert.Equal(t, http.StatusBadRequest, rec.Code, version)
	}

	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?limit=5000", nil)
	req.SetPathValue("projectId", testProjectID)
	req.SetPathValue("pageId", testPageID)
	svc.handleGetWikiPageVersions("projectId")(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, wikiVersionsLimitMax, stub.limit)

	rec = get(svc.handleGetWikiTrash("projectId"), "VIEWER", path)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Zero(t, stub.calls)
	rec = get(svc.handleGetWikiTrash("projectId"), "MEMBER", path)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, 1, stub.calls)

	for role, admin := range map[string]bool{"ADMIN": true, "MEMBER": false} {
		rec = serveProject(svc.handleWikiPageRestore("projectId"), http.MethodPost, "", "REGISTERED", role, path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, admin, stub.admin, role)
	}
}

func TestWikiBody(t *testing.T) {
	tests := []struct {
		method  string
		path    string
		upload  wikiUpload
		project bool
	}{
		{http.MethodPost, "/p/api/projects/1/wiki/pages", wikiUploadPage, true},
		{http.MethodPut, "/p/api/projects/1/wiki/pages/2", wikiUploadPage, true},
		{http.MethodPost, "/p/api/projects/1/wiki/files", wikiUploadImage, true},
		{http.MethodPut, "/p/api/teams/1/wiki/pages/2", wikiUploadPage, false},
		{http.MethodPut, "/p/api/projects/1/wiki/templates/2", wikiUploadPage, true},
		{http.MethodPut, "/p/api/teams/1/wiki/templates/2", wikiUploadPage, false},
		{http.MethodPost, "/p/api/teams/1/wiki/templates/2", wikiUploadNone, false},
		{http.MethodDelete, "/p/api/teams/1/wiki/templates/2", wikiUploadNone, false},
		{http.MethodPost, "/p/api/organizations/1/wiki/files", wikiUploadImage, false},
		{http.MethodPost, "/p/api/organizations/1/departments/2/wiki/pages", wikiUploadPage, false},
		{http.MethodPost, "/p/api/organizations/1/teams/2/wiki/pages", wikiUploadPage, false},
		{http.MethodPost, "/p/api/organizations/1/departments/2/teams/3/wiki/files", wikiUploadImage, false},
		{http.MethodPost, "/p/api/projects/1/wiki/preview", wikiUploadPage, true},
		{http.MethodPost, "/p/api/teams/1/wiki/convert", wikiUploadPage, false},
		{http.MethodPut, "/p/api/teams/1/wiki/preview", wikiUploadNone, false},
		{http.MethodPut, "/p/api/projects/1/wiki/pages/2/position", wikiUploadNone, false},
		{http.MethodPost, "/p/api/projects/1/wiki/pages/2", wikiUploadNone, false},
		{http.MethodPatch, "/p/api/projects/1/wiki/pages/2", wikiUploadNone, false},
		{http.MethodPost, "/p/api/projects/1/items", wikiUploadNone, false},
		{http.MethodPost, "/p/api/teams/1/users/wiki/pages", wikiUploadNone, false},
		{http.MethodPost, "/api/teams/1/wiki/pages", wikiUploadNone, false},
		{http.MethodPost, "/p/api/projects/1/wiki/attachments", wikiUploadFile, true},
		{http.MethodPost, "/p/api/organizations/1/teams/2/wiki/attachments", wikiUploadFile, false},
		{http.MethodGet, "/p/api/teams/1/wiki/attachments", wikiUploadNone, false},
	}
	for _, tt := range tests {
		upload, project := wikiBody(httptest.NewRequest(tt.method, tt.path, nil), "/p")
		assert.Equal(t, tt.upload, upload, tt.method+" "+tt.path)
		assert.Equal(t, tt.project, project, tt.method+" "+tt.path)
	}
}

func (s *wikiStub) Mentionable(context.Context, thunderdome.WikiScope) ([]*thunderdome.WikiMentionable, error) {
	s.calls++
	return []*thunderdome.WikiMentionable{{ID: testPageID, Name: "Ada"}}, s.err
}

func (s *wikiStub) LinkedItems(context.Context, string, string) ([]*thunderdome.WikiLinkedItem, error) {
	return []*thunderdome.WikiLinkedItem{}, nil
}

func (s *wikiStub) ItemPages(context.Context, string, string, string) ([]*thunderdome.WikiItemPage, error) {
	return []*thunderdome.WikiItemPage{}, s.err
}

func (s *wikiStub) PageLocation(_ context.Context, pageID string) (*thunderdome.WikiItemPage, error) {
	return &thunderdome.WikiItemPage{ID: pageID}, nil
}

func (s *wikiStub) SearchPages(_ context.Context, viewerID string, params thunderdome.WikiSearchParams) (
	[]*thunderdome.WikiSearchResult, int, error,
) {
	s.searched = fmt.Sprintf("search %q %q %d %d", viewerID, params.Search, params.Limit, params.Offset)
	if params.WikiID != "" || params.OwnerID != "" || params.ChangedFrom != "" || params.ChangedTo != "" {
		s.searched += fmt.Sprintf(" wiki=%q owner=%q from=%q to=%q", params.WikiID, params.OwnerID, params.ChangedFrom,
			params.ChangedTo)
	}
	return []*thunderdome.WikiSearchResult{}, 0, s.err
}

func TestSearchUserWikiPages(t *testing.T) {
	const userID = "33333333-3333-3333-3333-333333333333"
	const otherID = "44444444-4444-4444-4444-444444444444"
	tests := []struct {
		name     string
		query    string
		session  string
		userType string
		code     int
		searched string
	}{
		{"searches as the user", "q=%20plans%20&limit=5000", userID, thunderdome.RegisteredUserType,
			http.StatusOK, fmt.Sprintf(`search %q "plans" %d 0`, userID, thunderdome.ItemListMaxLimit)},
		{"an admin searches everything", "q=plans&limit=10", userID, thunderdome.AdminUserType,
			http.StatusOK, `search "" "plans" 10 0`},
		{"an admin searching for someone else sees what they do", "q=plans&limit=10", otherID,
			thunderdome.AdminUserType, http.StatusOK, fmt.Sprintf(`search %q "plans" 10 0`, userID)},
		{"narrowed to a person and the days a page was saved in", "q=plans&limit=10&ownerId=" + otherID +
			"&changedFrom=2026-12-01&changedTo=2026-12-31", userID, thunderdome.RegisteredUserType, http.StatusOK,
			fmt.Sprintf(`search %q "plans" 10 0 wiki="" owner=%q from="2026-12-01" to="2026-12-31"`, userID, otherID)},
		{"narrowed with no words", "limit=10&ownerId=" + otherID, userID, thunderdome.RegisteredUserType,
			http.StatusOK, fmt.Sprintf(`search %q "" 10 0 wiki="" owner=%q from="" to=""`, userID, otherID)},
		{"the owner is an ID", "q=plans&ownerId=someone", userID, thunderdome.RegisteredUserType,
			http.StatusBadRequest, ""},
		{"the days are days", "q=plans&changedFrom=yesterday", userID, thunderdome.RegisteredUserType,
			http.StatusBadRequest, ""},
		{"the days are real days", "q=plans&changedTo=2026-13-01", userID, thunderdome.RegisteredUserType,
			http.StatusBadRequest, ""},
		{"nothing to search for", "q=%20", userID, thunderdome.RegisteredUserType, http.StatusBadRequest, ""},
		{"too long", "q=" + strings.Repeat("a", thunderdome.ItemSearchMaxLength+1), userID,
			thunderdome.RegisteredUserType, http.StatusBadRequest, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiStub{}
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)
			req.SetPathValue("userId", userID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, tt.session)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, tt.userType)
			rec := httptest.NewRecorder()
			wikiService(stub).handleSearchUserWikiPages()(rec, req.WithContext(ctx))

			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.searched, stub.searched)
		})
	}
}

func (s *wikiStub) ResolveLinks(context.Context, []thunderdome.WikiLinkRef, string) ([]*thunderdome.WikiResolvedLink, error) {
	return []*thunderdome.WikiResolvedLink{}, nil
}
