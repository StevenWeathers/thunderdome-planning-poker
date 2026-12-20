package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type checklistStub struct {
	WorkItemDataSvc
	err       error
	added     []string
	patch     thunderdome.ItemChecklistEntryPatch
	deleted   string
	converted string
}

func (s *checklistStub) ListItemChecklist(context.Context, string, string) ([]*thunderdome.ItemChecklistEntry, error) {
	return []*thunderdome.ItemChecklistEntry{{ID: "e1", Text: "write"}}, s.err
}

func (s *checklistStub) AddItemChecklistEntries(_ context.Context, _ string, _ string, _ string, texts []string,
) ([]*thunderdome.ItemChecklistEntry, error) {
	s.added = texts
	return []*thunderdome.ItemChecklistEntry{}, s.err
}

func (s *checklistStub) UpdateItemChecklistEntry(_ context.Context, _ string, _ string, _ string, _ string,
	patch thunderdome.ItemChecklistEntryPatch,
) (*thunderdome.ItemChecklistEntry, error) {
	s.patch = patch
	return &thunderdome.ItemChecklistEntry{ID: "e1"}, s.err
}

func (s *checklistStub) DeleteItemChecklistEntry(_ context.Context, _ string, _ string, id string, _ string) error {
	s.deleted = id
	return s.err
}

func (s *checklistStub) ConvertItemChecklistEntry(_ context.Context, _ string, _ string, id string, _ string,
) (*thunderdome.Item, error) {
	s.converted = id
	return &thunderdome.Item{ID: "child"}, s.err
}

func checklistHandler(member bool, stub *checklistStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  routeProjectStub{member: member},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func checklistPath(rest string) string {
	return "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/checklist" + rest
}

func TestItemChecklist(t *testing.T) {
	yes, first := true, 0
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		member bool
		err    error
		status int
		check  func(t *testing.T, stub *checklistStub)
	}{
		{"a member lists", http.MethodGet, checklistPath(""), "", true, nil, http.StatusOK, nil},
		{"an outsider can't list", http.MethodGet, checklistPath(""), "", false, nil, http.StatusForbidden, nil},
		{"a pasted list adds a line each", http.MethodPost, checklistPath(""), `{"text":" one \r\n\r\ntwo\n"}`, true, nil,
			http.StatusOK, func(t *testing.T, s *checklistStub) { assert.Equal(t, []string{"one", "two"}, s.added) }},
		{"an outsider can't add", http.MethodPost, checklistPath(""), `{"text":"one"}`, false, nil, http.StatusForbidden, nil},
		{"blank text", http.MethodPost, checklistPath(""), `{"text":"  \n "}`, true, nil, http.StatusBadRequest, nil},
		{"text too long", http.MethodPost, checklistPath(""), `{"text":"` + strings.Repeat("a", 256) + `"}`, true, nil,
			http.StatusBadRequest, nil},
		{"too many", http.MethodPost, checklistPath(""), `{"text":"one"}`, true, thunderdome.ErrChecklistLimitReached,
			http.StatusConflict, nil},
		{"item archived", http.MethodPost, checklistPath(""), `{"text":"one"}`, true, thunderdome.ErrItemArchived,
			http.StatusConflict, nil},
		{"a member checks and moves", http.MethodPut, checklistPath("/" + scopeProjectID), `{"checked":true,"position":0}`,
			true, nil, http.StatusOK, func(t *testing.T, s *checklistStub) {
				assert.Equal(t, thunderdome.ItemChecklistEntryPatch{Checked: &yes, Position: &first}, s.patch)
			}},
		{"an outsider can't change", http.MethodPut, checklistPath("/" + scopeProjectID), `{"checked":true}`, false, nil,
			http.StatusForbidden, nil},
		{"a change to nothing", http.MethodPut, checklistPath("/" + scopeProjectID), `{"text":" "}`, true, nil,
			http.StatusBadRequest, nil},
		{"a place before the first", http.MethodPut, checklistPath("/" + scopeProjectID), `{"position":-1}`, true, nil,
			http.StatusBadRequest, nil},
		{"gone", http.MethodPut, checklistPath("/" + scopeProjectID), `{"checked":true}`, true,
			thunderdome.ErrChecklistEntryNotFound, http.StatusNotFound, nil},
		{"a member removes", http.MethodDelete, checklistPath("/" + scopeProjectID), "", true, nil, http.StatusOK,
			func(t *testing.T, s *checklistStub) { assert.Equal(t, scopeProjectID, s.deleted) }},
		{"an outsider can't remove", http.MethodDelete, checklistPath("/" + scopeProjectID), "", false, nil,
			http.StatusForbidden, nil},
		{"not an ID", http.MethodDelete, checklistPath("/nope"), "", true, nil, http.StatusBadRequest, nil},
		{"a member converts", http.MethodPost, checklistPath("/" + scopeProjectID + "/convert"), "", true, nil,
			http.StatusOK, func(t *testing.T, s *checklistStub) { assert.Equal(t, scopeProjectID, s.converted) }},
		{"nothing below the item", http.MethodPost, checklistPath("/" + scopeProjectID + "/convert"), "", true,
			thunderdome.ErrChecklistNoSubItemType, http.StatusConflict, nil},
		{"an outsider can't convert", http.MethodPost, checklistPath("/" + scopeProjectID + "/convert"), "", false, nil,
			http.StatusForbidden, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &checklistStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			checklistHandler(tt.member, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil && tt.status == http.StatusOK {
				tt.check(t, stub)
			}
		})
	}
}
