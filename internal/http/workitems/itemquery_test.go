package workitems

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type crossStub struct {
	WorkItemDataSvc
	err    error
	called bool
	query  thunderdome.CrossItemQuery
	view   thunderdome.QueryViewInput
	viewer thunderdome.ItemViewer
}

func (s *crossStub) QueryItems(_ context.Context, viewer thunderdome.ItemViewer, input thunderdome.CrossItemQuery, _ int, _ int) ([]*thunderdome.CrossItem, int, error) {
	s.called, s.viewer, s.query = true, viewer, input
	return []*thunderdome.CrossItem{}, 0, s.err
}

func (s *crossStub) CreateQueryView(_ context.Context, _ string, input thunderdome.QueryViewInput) (*thunderdome.QueryView, error) {
	s.called, s.view = true, input
	return &thunderdome.QueryView{ID: "view"}, s.err
}

func (s *crossStub) DeleteQueryView(_ context.Context, _ string, _ string) error {
	s.called = true
	return s.err
}

func TestCrossProjectQueryHandlers(t *testing.T) {
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		method  string
		target  string
		body    string
		viewID  string
		err     error
		status  int
		called  bool
	}{
		{"run a query", (*Service).handleQueryUserItems, http.MethodGet,
			"/?query=%20type%20%3D%20Bug%20&groupBy=project&archivedProjects=true&tz=Europe%2FParis", "", "", nil, http.StatusOK, true},
		{"unknown grouping", (*Service).handleQueryUserItems, http.MethodGet, "/?groupBy=color", "", "", nil, http.StatusBadRequest, false},
		{"unknown zone", (*Service).handleQueryUserItems, http.MethodGet, "/?tz=Mars%2FBase", "", "", nil, http.StatusBadRequest, false},
		{"a query that went wrong", (*Service).handleQueryUserItems, http.MethodGet, "/?query=type", "", "",
			&thunderdome.ItemQueryError{Message: "Expected an operator", Position: 4}, http.StatusBadRequest, true},
		{"save a view", (*Service).handleQueryViewCreate, http.MethodPost, "/",
			`{"name":" Bugs ","query":"type = bug","groupBy":"project"}`, "", nil, http.StatusOK, true},
		{"a view of nothing", (*Service).handleQueryViewCreate, http.MethodPost, "/", `{"name":"a","query":""}`, "", nil,
			http.StatusBadRequest, false},
		{"a view that can't be read", (*Service).handleQueryViewCreate, http.MethodPost, "/", `{"name":"a","query":"type ="}`, "",
			nil, http.StatusBadRequest, false},
		{"a shared view needs a scope id", (*Service).handleQueryViewCreate, http.MethodPost, "/",
			`{"name":"a","query":"type = bug","scope":"team"}`, "", nil, http.StatusBadRequest, false},
		{"not allowed to share", (*Service).handleQueryViewCreate, http.MethodPost, "/", `{"name":"a","query":"type = bug"}`, "",
			thunderdome.ErrQueryViewForbidden, http.StatusForbidden, true},
		{"delete a view", (*Service).handleQueryViewDelete, http.MethodDelete, "/", "", scopeItemID, nil, http.StatusOK, true},
		{"the views of My work stay", (*Service).handleQueryViewDelete, http.MethodDelete, "/", "", "assigned", nil,
			http.StatusForbidden, false},
		{"nor change", (*Service).handleQueryViewUpdate, http.MethodPut, "/", `{"name":"a","query":"type = bug"}`, "watching", nil,
			http.StatusForbidden, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &crossStub{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, tt.method, tt.target, strings.NewReader(tt.body))
			req.SetPathValue("userId", ownerUserID)
			req.SetPathValue("viewId", tt.viewID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
		})
	}

	t.Run("the query is passed on as the viewer's", func(t *testing.T) {
		stub := &crossStub{}
		s := &Service{Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
		ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/?query=%20type%20%3D%20Bug%20&groupBy=project&archivedProjects=true&tz=Europe%2FParis", nil)
		req.SetPathValue("userId", ownerUserID)
		s.handleQueryUserItems()(httptest.NewRecorder(), req)

		assert.Equal(t, thunderdome.CrossItemQuery{
			Query: "type = Bug", GroupBy: "project", IncludeArchivedProjects: true, TimeZone: "Europe/Paris",
		}, stub.query)
		assert.Equal(t, ownerUserID, stub.viewer.UserID)
	})
}
