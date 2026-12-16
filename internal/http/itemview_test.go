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

type viewStub struct {
	WorkItemDataSvc
	err    error
	userID string
	viewID string
	input  thunderdome.ItemViewInput
	called bool
}

func (s *viewStub) ListItemViews(_ context.Context, _ string, userID string) ([]*thunderdome.ItemView, error) {
	s.called, s.userID = true, userID
	return []*thunderdome.ItemView{}, s.err
}

func (s *viewStub) CreateItemView(_ context.Context, _ string, userID string, _ bool, input thunderdome.ItemViewInput) (*thunderdome.ItemView, error) {
	s.called, s.userID, s.input = true, userID, input
	return &thunderdome.ItemView{ID: "view"}, s.err
}

func (s *viewStub) UpdateItemView(_ context.Context, _ string, userID string, _ bool, viewID string, input thunderdome.ItemViewInput) (*thunderdome.ItemView, error) {
	s.called, s.userID, s.viewID, s.input = true, userID, viewID, input
	return &thunderdome.ItemView{ID: viewID}, s.err
}

func (s *viewStub) DeleteItemView(_ context.Context, _ string, userID string, _ bool, viewID string) error {
	s.called, s.userID, s.viewID = true, userID, viewID
	return s.err
}

func TestItemViewHandlers(t *testing.T) {
	good := `{"name":"  Mine ","filters":{"assigneeId":"` + scopeItemID + `","label":""}}`
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		err     error
		status  int
		called  bool
	}{
		{"list", (*Service).handleGetItemViews, "", nil, http.StatusOK, true},
		{"save a view", (*Service).handleItemViewCreate, good, nil, http.StatusOK, true},
		{"the name is missing", (*Service).handleItemViewCreate, `{"name":"","filters":{"label":"x"}}`, nil, http.StatusBadRequest, false},
		{"an unknown filter", (*Service).handleItemViewCreate, `{"name":"a","filters":{"limit":"1"}}`, nil, http.StatusBadRequest, false},
		{"no filters", (*Service).handleItemViewCreate, `{"name":"a","filters":{}}`, nil, http.StatusBadRequest, false},
		{"not json", (*Service).handleItemViewCreate, `nope`, nil, http.StatusBadRequest, false},
		{"the name is taken", (*Service).handleItemViewCreate, good, thunderdome.ErrItemViewExists, http.StatusConflict, true},
		{"too many views", (*Service).handleItemViewCreate, good, thunderdome.ErrItemViewLimitReached, http.StatusConflict, true},
		{"share a view", (*Service).handleItemViewCreate, `{"name":"a","shared":true,"filters":{"label":"x"}}`, nil, http.StatusOK, true},
		{"sharing isn't allowed", (*Service).handleItemViewCreate, good, thunderdome.ErrItemViewForbidden, http.StatusForbidden, true},
		{"too many shared views", (*Service).handleItemViewCreate, good, thunderdome.ErrItemViewSharedLimitReached, http.StatusConflict, true},
		{"update a view", (*Service).handleItemViewUpdate, good, nil, http.StatusOK, true},
		{"update one that isn't theirs", (*Service).handleItemViewUpdate, good, thunderdome.ErrItemViewNotFound, http.StatusNotFound, true},
		{"delete a view", (*Service).handleItemViewDelete, "", nil, http.StatusOK, true},
		{"delete one that isn't theirs", (*Service).handleItemViewDelete, "", thunderdome.ErrItemViewNotFound, http.StatusNotFound, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &viewStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("viewId", scopeItemID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
			if tt.called {
				assert.Equal(t, ownerUserID, stub.userID, "views are the signed in person's own")
			}
			if tt.called && tt.body == good {
				assert.Equal(t, thunderdome.ItemViewInput{
					Name: "Mine", Filters: map[string]string{"assigneeId": scopeItemID},
				}, stub.input)
			}
		})
	}
}

func TestItemViewRoutes(t *testing.T) {
	// viewers have views of their own, outsiders have none
	for _, tt := range []struct {
		member bool
		status int
	}{{true, http.StatusOK}, {false, http.StatusForbidden}} {
		stub := &viewStub{}
		req := httptest.NewRequest(http.MethodGet, "/api/projects/"+scopeProjectID+"/item-views", nil)
		rec := httptest.NewRecorder()

		New(Service{
			Config:            &Config{FeatureProject: true},
			Logger:            otelzap.New(zap.NewNop()),
			Cookie:            routeCookieStub{},
			AuthDataSvc:       routeAuthStub{},
			AlertDataSvc:      routeAlertStub{},
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
			ProjectDataSvc:    routeProjectStub{member: tt.member},
			WorkItemDataSvc:   stub,
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler.ServeHTTP(rec, req)

		assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		assert.Equal(t, tt.member, stub.called)
	}
}
