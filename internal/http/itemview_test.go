package http

import (
	"context"
	"net/http"
	"net/http/httptest"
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
				ProjectDataSvc:  routeProjectStub{member: tt.member},
				WorkItemDataSvc: stub,
			},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler.ServeHTTP(rec, req)

		assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		assert.Equal(t, tt.member, stub.called)
	}
}
