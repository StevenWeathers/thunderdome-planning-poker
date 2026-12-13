package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiStub struct {
	WikiDataSvc
	wikiID  string
	err     error
	input   thunderdome.WikiPageInput
	version int
	admin   bool
	calls   int
}

func (s *wikiStub) ProjectWikiID(context.Context, string) (string, error) { return s.wikiID, nil }

func (s *wikiStub) EnsureProjectWiki(context.Context, string) (string, error) { return "w1", nil }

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

func (s *wikiStub) DeletePage(_ context.Context, _ string, _ string, _ string, admin bool) error {
	s.admin = admin
	return s.err
}

func wikiService(stub *wikiStub) *Service {
	return &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WikiDataSvc: stub}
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
			handler, method := wikiService(stub).handleWikiPageUpdate(), http.MethodPut
			if tt.create {
				handler, method = wikiService(stub).handleWikiPageCreate(), http.MethodPost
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
		rec := serveProject(wikiService(stub).handleWikiPageDelete(), http.MethodDelete, "", "REGISTERED", role, path)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, admin, stub.admin, role)
	}

	stub := &wikiStub{wikiID: "w1", err: thunderdome.ErrWikiPageForbidden}
	rec := serveProject(wikiService(stub).handleWikiPageDelete(), http.MethodDelete, "", "REGISTERED", "MEMBER", path)
	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestIsWikiPageWrite(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   bool
	}{
		{http.MethodPost, "/p/api/projects/1/wiki/pages", true},
		{http.MethodPut, "/p/api/projects/1/wiki/pages/2", true},
		{http.MethodPut, "/p/api/projects/1/wiki/pages/2/position", false},
		{http.MethodPost, "/p/api/projects/1/wiki/pages/2", false},
		{http.MethodPatch, "/p/api/projects/1/wiki/pages/2", false},
		{http.MethodPost, "/p/api/projects/1/items", false},
		{http.MethodPost, "/p/api/teams/1/wiki/pages", false},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		assert.Equal(t, tt.want, isWikiPageWrite(req, "/p"), tt.method+" "+tt.path)
	}
}
