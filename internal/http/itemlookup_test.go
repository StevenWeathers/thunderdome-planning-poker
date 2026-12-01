package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const scopeLookupID = "55555555-5555-4555-8555-555555555555"

type itemLookupStub struct {
	WorkItemDataSvc
	err    error
	scope  thunderdome.ItemScope
	kind   thunderdome.ItemLookupKind
	saved  *thunderdome.ItemLookup
	hidden *bool
}

func (s *itemLookupStub) GetItemLookups(_ context.Context, scope thunderdome.ItemScope) (*thunderdome.ItemLookups, error) {
	s.scope = scope
	return &thunderdome.ItemLookups{}, s.err
}

func (s *itemLookupStub) CreateItemLookup(_ context.Context, scope thunderdome.ItemScope,
	kind thunderdome.ItemLookupKind, entry *thunderdome.ItemLookup,
) error {
	s.scope, s.kind, s.saved = scope, kind, entry
	return s.err
}

func (s *itemLookupStub) SetItemLookupHidden(_ context.Context, scope thunderdome.ItemScope,
	kind thunderdome.ItemLookupKind, _ string, hidden bool,
) error {
	s.scope, s.kind, s.hidden = scope, kind, &hidden
	return s.err
}

func TestItemLookupHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		kind    string
		body    string
		err     error
		status  int
		check   func(*testing.T, *itemLookupStub)
	}{
		{
			name: "creates a normalized entry in the scope of the route", status: http.StatusOK,
			handler: (*Service).handleDepartmentItemLookupCreate, kind: "statuses",
			body: `{"name":" In  QA ","color":"teal","sortOrder":45,"category":"done"}`,
			check: func(t *testing.T, s *itemLookupStub) {
				assert.Equal(t, thunderdome.ItemScope{DepartmentID: scopeDeptID}, s.scope)
				assert.Equal(t, thunderdome.ItemLookupStatus, s.kind)
				assert.Equal(t, "In QA", s.saved.Name)
				assert.Equal(t, "in-qa", s.saved.Key)
				assert.Equal(t, thunderdome.ItemCategoryDone, s.saved.Category)
			},
		},
		{name: "unknown list", status: http.StatusNotFound,
			handler: (*Service).handleTeamItemLookupCreate, kind: "labels", body: `{"name":"a"}`},
		{name: "blank name", status: http.StatusBadRequest,
			handler: (*Service).handleTeamItemLookupCreate, kind: "types", body: `{"name":" "}`},
		{name: "unknown color", status: http.StatusBadRequest,
			handler: (*Service).handleTeamItemLookupCreate, kind: "types", body: `{"name":"a","color":"brown"}`},
		{name: "unknown category", status: http.StatusBadRequest,
			handler: (*Service).handleTeamItemLookupCreate, kind: "statuses", body: `{"name":"a","category":"x"}`},
		{name: "negative order", status: http.StatusBadRequest,
			handler: (*Service).handleTeamItemLookupCreate, kind: "priorities", body: `{"name":"a","sortOrder":-1}`},
		{name: "name taken", status: http.StatusConflict, err: thunderdome.ErrItemLookupExists,
			handler: (*Service).handleOrganizationItemLookupCreate, kind: "types", body: `{"name":"a"}`},
		{name: "hidden must be named", status: http.StatusBadRequest,
			handler: (*Service).handleOrganizationItemLookupHidden, kind: "types", body: `{}`},
		{
			name: "shows an entry again", status: http.StatusOK,
			handler: (*Service).handleOrganizationItemLookupHidden, kind: "types", body: `{"hidden":false}`,
			check: func(t *testing.T, s *itemLookupStub) {
				assert.Equal(t, thunderdome.ItemScope{OrganizationID: scopeOrgID}, s.scope)
				assert.False(t, *s.hidden)
			},
		},
		{name: "last open status", status: http.StatusConflict, err: thunderdome.ErrItemLookupRequired,
			handler: (*Service).handleTeamItemLookupHidden, kind: "statuses", body: `{"hidden":true}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &itemLookupStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("orgId", scopeOrgID)
			req.SetPathValue("departmentId", scopeDeptID)
			req.SetPathValue("teamId", scopeTeamID)
			req.SetPathValue("kind", tt.kind)
			req.SetPathValue("lookupId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

// TestItemLookupRoutes sends requests from a plain team, department and organization member
func TestItemLookupRoutes(t *testing.T) {
	handler := New(Service{
		Config:              &Config{FeatureProject: true},
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         routeAuthStub{},
		AlertDataSvc:        routeAlertStub{},
		TeamDataSvc:         routeTeamStub{},
		OrganizationDataSvc: routeOrgStub{},
		PokerDataSvc:        routePokerStub{},
		RetroDataSvc:        routeRetroStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
		WorkItemDataSvc:     &itemLookupStub{},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

	do := func(method string, path string) int {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(`{"name":"a","hidden":true}`)))
		return rec.Code
	}

	orgPath := "/api/organizations/" + scopeOrgID
	deptPath := orgPath + "/departments/" + scopeDeptID
	for _, scope := range []string{
		orgPath, deptPath, "/api/teams/" + scopeTeamID, orgPath + "/teams/" + scopeTeamID,
		deptPath + "/teams/" + scopeTeamID,
	} {
		path := scope + "/item-lookups"
		t.Run(path, func(t *testing.T) {
			assert.Equal(t, http.StatusOK, do(http.MethodGet, path))
			assert.Equal(t, http.StatusForbidden, do(http.MethodPost, path+"/types"))
			assert.Equal(t, http.StatusForbidden, do(http.MethodPut, path+"/types/"+scopeLookupID))
			assert.Equal(t, http.StatusForbidden, do(http.MethodDelete, path+"/types/"+scopeLookupID))
			assert.Equal(t, http.StatusForbidden, do(http.MethodPut, path+"/types/"+scopeLookupID+"/hidden"))
		})
	}
}

type subscribedTeamStub struct {
	routeTeamStub
	subscribed bool
}

func (s subscribedTeamStub) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

type unsubscribedOrgStub struct{ routeOrgStub }

func (unsubscribedOrgStub) OrganizationIsSubscribed(context.Context, string) (bool, error) {
	return false, nil
}

// a team's own subscription covers its item lookups on every path to the team, in an organization or not
func TestTeamItemLookupRoutesWithATeamSubscription(t *testing.T) {
	orgPath := "/api/organizations/" + scopeOrgID
	for _, subscribed := range []bool{true, false} {
		handler := New(Service{
			Config:              &Config{FeatureProject: true, SubscriptionsEnabled: true},
			Logger:              otelzap.New(zap.NewNop()),
			Cookie:              routeCookieStub{},
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
			TeamDataSvc:         subscribedTeamStub{subscribed: subscribed},
			OrganizationDataSvc: unsubscribedOrgStub{},
			PokerDataSvc:        routePokerStub{},
			RetroDataSvc:        routeRetroStub{},
			StoryboardDataSvc:   routeStoryboardStub{},
			WorkItemDataSvc:     &itemLookupStub{},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		want := http.StatusForbidden
		if subscribed {
			want = http.StatusOK
		}
		for _, team := range []string{
			"/api/teams/" + scopeTeamID, orgPath + "/teams/" + scopeTeamID,
			orgPath + "/departments/" + scopeDeptID + "/teams/" + scopeTeamID,
		} {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, team+"/item-lookups", nil))

			assert.Equal(t, want, rec.Code, "%s subscribed %v: %s", team, subscribed, rec.Body.String())
		}
	}
}

// the same holds for a team's other custom scales, templates and tags. A plain team member sends the changes, so one
// that gets past the subscription check stops at the admin check.
func TestTeamCustomizationRoutesWithATeamSubscription(t *testing.T) {
	orgPath := "/api/organizations/" + scopeOrgID
	for _, subscribed := range []bool{true, false} {
		handler := New(Service{
			Config: &Config{
				FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true, SubscriptionsEnabled: true,
			},
			Logger:              otelzap.New(zap.NewNop()),
			Cookie:              routeCookieStub{},
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
			TeamDataSvc:         subscribedTeamStub{subscribed: subscribed},
			OrganizationDataSvc: unsubscribedOrgStub{},
			PokerDataSvc:        routePokerStub{},
			RetroDataSvc:        routeRetroStub{},
			StoryboardDataSvc:   routeStoryboardStub{},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		want := "TEAM_SUBSCRIPTION_REQUIRED"
		if subscribed {
			want = "REQUIRES_TEAM_ADMIN"
		}
		for _, team := range []string{
			"/api/teams/" + scopeTeamID, orgPath + "/teams/" + scopeTeamID,
			orgPath + "/departments/" + scopeDeptID + "/teams/" + scopeTeamID,
		} {
			for _, resource := range []string{
				"estimation-scales", "retro-templates", "retro-tags", "color-legend-templates", "persona-templates",
			} {
				path := team + "/" + resource
				for method, target := range map[string]string{
					http.MethodPost: path, http.MethodPut: path + "/" + scopeLookupID,
					http.MethodDelete: path + "/" + scopeLookupID,
				} {
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(`{}`)))

					assert.Contains(t, rec.Body.String(), `"`+want+`"`, "%s %s", method, target)
				}
			}
		}
	}
}
