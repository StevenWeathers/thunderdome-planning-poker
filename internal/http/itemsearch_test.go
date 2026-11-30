package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type searchStub struct {
	WorkItemDataSvc
	viewer thunderdome.ItemViewer
	view   string
	done   bool
	search string
	limit  int
}

func (s *searchStub) ListWork(_ context.Context, viewer thunderdome.ItemViewer, view string, done bool, limit int,
	_ int,
) ([]*thunderdome.FoundItem, int, error) {
	s.viewer, s.view, s.done, s.limit = viewer, view, done, limit
	return []*thunderdome.FoundItem{}, 0, nil
}

func (s *searchStub) SearchItems(_ context.Context, viewer thunderdome.ItemViewer, search string, limit int, _ int,
) ([]*thunderdome.ItemSearchResult, int, error) {
	s.viewer, s.search, s.limit = viewer, search, limit
	return []*thunderdome.ItemSearchResult{}, 0, nil
}

func TestWorkAndSearchHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name          string
		handler       func(*Service) http.HandlerFunc
		query         string
		userType      string
		pathUser      string
		subscriptions bool
		status        int
		check         func(*testing.T, *searchStub)
	}{
		{name: "lists assigned work by default", handler: (*Service).handleGetUserWorkItems, status: http.StatusOK,
			check: func(t *testing.T, s *searchStub) {
				assert.Equal(t, "assigned", s.view)
				assert.False(t, s.done)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "watched, done included, a bounded page", handler: (*Service).handleGetUserWorkItems,
			query: "view=watching&done=true&limit=5000", status: http.StatusOK,
			check: func(t *testing.T, s *searchStub) {
				assert.Equal(t, "watching", s.view)
				assert.True(t, s.done)
				assert.Equal(t, thunderdome.ItemListMaxLimit, s.limit)
			}},
		{name: "unknown view", handler: (*Service).handleGetUserWorkItems, query: "view=all",
			status: http.StatusBadRequest},
		{name: "searches", handler: (*Service).handleSearchUserWorkItems, query: "q=%20sign%20in%20",
			status: http.StatusOK,
			check:  func(t *testing.T, s *searchStub) { assert.Equal(t, "sign in", s.search) }},
		{name: "needs something to search for", handler: (*Service).handleSearchUserWorkItems, query: "q=%20",
			status: http.StatusBadRequest},
		{name: "too long", handler: (*Service).handleSearchUserWorkItems, query: "q=" + strings.Repeat("a", 201),
			status: http.StatusBadRequest},
		{name: "only subscribed projects where required", handler: (*Service).handleSearchUserWorkItems, query: "q=a",
			subscriptions: true, status: http.StatusOK,
			check: func(t *testing.T, s *searchStub) { assert.True(t, s.viewer.SubscribedOnly) }},
		{name: "a global admin sees everything of their own", handler: (*Service).handleSearchUserWorkItems,
			query: "q=a", userType: thunderdome.AdminUserType, subscriptions: true, status: http.StatusOK,
			check: func(t *testing.T, s *searchStub) {
				assert.True(t, s.viewer.IsAdmin)
				assert.False(t, s.viewer.SubscribedOnly)
			}},
		{name: "an admin looking at another sees what they can", handler: (*Service).handleGetUserWorkItems,
			userType: thunderdome.AdminUserType, pathUser: scopeLookupID, status: http.StatusOK,
			check: func(t *testing.T, s *searchStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: scopeLookupID}, s.viewer)
			}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &searchStub{}
			s := &Service{
				Config: &Config{SubscriptionsEnabled: tt.subscriptions}, Logger: otelzap.New(zap.NewNop()),
				WorkItemDataSvc: stub,
			}
			userType := tt.userType
			if userType == "" {
				userType = thunderdome.RegisteredUserType
			}
			pathUser := tt.pathUser
			if pathUser == "" {
				pathUser = ownerUserID
			}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, contextKeyUserType, userType)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/?"+tt.query, nil)
			req.SetPathValue("userId", pathUser)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}
