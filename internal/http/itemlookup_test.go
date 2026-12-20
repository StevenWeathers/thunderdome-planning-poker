package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

const scopeLookupID = "55555555-5555-4555-8555-555555555555"

// TestItemLookupRoutes sends requests from a plain team, department and organization member
func TestItemLookupRoutes(t *testing.T) {
	handler := New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{
			TeamDataSvc:         routeTeamStub{},
			OrganizationDataSvc: routeOrgStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{WorkItemDataSvc: &itemLookupStub{}},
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

// a team's own subscription covers its item lookups on every path to the team, in an organization or not
func TestTeamItemLookupRoutesWithATeamSubscription(t *testing.T) {
	orgPath := "/api/organizations/" + scopeOrgID
	for _, subscribed := range []bool{true, false} {
		handler := New(Service{
			Config: &Config{FeatureProject: true, SubscriptionsEnabled: true},
			Logger: otelzap.New(zap.NewNop()),
			Cookie: routeCookieStub{},
			AccountServices: AccountServices{
				AuthDataSvc:  routeAuthStub{},
				AlertDataSvc: routeAlertStub{},
			},
			TeamServices: TeamServices{
				TeamDataSvc:         subscribedTeamStub{subscribed: subscribed},
				OrganizationDataSvc: unsubscribedOrgStub{},
			},
			SessionServices: SessionServices{
				PokerDataSvc:      routePokerStub{},
				RetroDataSvc:      routeRetroStub{},
				StoryboardDataSvc: routeStoryboardStub{},
			},
			ProjectServices: ProjectServices{WorkItemDataSvc: &itemLookupStub{}},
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
			Logger: otelzap.New(zap.NewNop()),
			Cookie: routeCookieStub{},
			AccountServices: AccountServices{
				AuthDataSvc:  routeAuthStub{},
				AlertDataSvc: routeAlertStub{},
			},
			TeamServices: TeamServices{
				TeamDataSvc:         subscribedTeamStub{subscribed: subscribed},
				OrganizationDataSvc: unsubscribedOrgStub{},
			},
			SessionServices: SessionServices{
				PokerDataSvc:      routePokerStub{},
				RetroDataSvc:      routeRetroStub{},
				StoryboardDataSvc: routeStoryboardStub{},
			},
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

type subscribedTeamStub struct {
	routeTeamStub
	subscribed bool
}

func (s subscribedTeamStub) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

type unsubscribedOrgStub struct{ routeOrgStub }
