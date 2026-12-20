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

type scopeFeatureStub struct {
	ScopeFeatureDataSvc
	kind   thunderdome.ScopeFeatureKind
	id     string
	hidden []string
	saved  bool
}

func (s *scopeFeatureStub) GetScopeFeatures(_ context.Context, kind thunderdome.ScopeFeatureKind, id string) (thunderdome.ScopeFeatureSettings, error) {
	s.kind, s.id = kind, id
	return thunderdome.ScopeFeatureSettings{Hidden: s.hidden, Inherited: []string{"wiki"}}, nil
}

func (s *scopeFeatureStub) SetScopeFeatures(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, hidden []string) error {
	s.kind, s.id, s.hidden, s.saved = kind, id, hidden, true
	return nil
}

func scopeFeatureRouter(user *thunderdome.User, features *scopeFeatureStub, team logoTeamStub, org OrganizationDataSvc) http.Handler {
	return New(Service{
		Config: &Config{},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  avatarAuthStub{user: user},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{
			ScopeFeatureDataSvc: features,
			TeamDataSvc:         team,
			OrganizationDataSvc: org,
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestTeamScopeFeatures(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	path := "/api/teams/" + logoTeamID + "/features"

	tests := []struct {
		name   string
		method string
		team   logoTeamStub
		body   string
		status int
		saved  bool
	}{
		{"a viewer reads them", http.MethodGet, logoTeamStub{member: true, teamRole: "VIEWER"}, "", http.StatusOK, false},
		{"someone outside the team can't read them", http.MethodGet, logoTeamStub{}, "", http.StatusForbidden, false},
		{"a team admin hides features", http.MethodPut, logoTeamStub{member: true, teamRole: "ADMIN"}, `{"hidden":["wiki","poker"]}`, http.StatusOK, true},
		{"a member can't hide features", http.MethodPut, logoTeamStub{member: true, teamRole: "MEMBER"}, `{"hidden":["poker"]}`, http.StatusForbidden, false},
		{"an unknown feature", http.MethodPut, logoTeamStub{member: true, teamRole: "ADMIN"}, `{"hidden":["bogus"]}`, http.StatusBadRequest, false},
		{"a missing list", http.MethodPut, logoTeamStub{member: true, teamRole: "ADMIN"}, `{}`, http.StatusBadRequest, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &scopeFeatureStub{hidden: []string{}}
			handler := scopeFeatureRouter(registered, stub, tt.team, scopeOrgStub{})
			req := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.saved, stub.saved)
			if tt.saved {
				assert.Equal(t, thunderdome.ScopeFeatureTeam, stub.kind)
				assert.Equal(t, logoTeamID, stub.id)
				assert.Equal(t, []string{"poker", "wiki"}, stub.hidden)
				assert.Contains(t, rec.Body.String(), `"inherited":["wiki"]`)
			}
		})
	}
}

func TestOrganizationScopeFeatures(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	path := "/api/organizations/" + logoTeamID + "/features"

	tests := []struct {
		name   string
		method string
		org    logoOrgStub
		body   string
		status int
	}{
		{"a member reads them", http.MethodGet, logoOrgStub{role: "MEMBER"}, "", http.StatusOK},
		{"an admin hides features", http.MethodPut, logoOrgStub{role: "ADMIN"}, `{"hidden":["projects"]}`, http.StatusOK},
		{"a member can't hide features", http.MethodPut, logoOrgStub{role: "MEMBER"}, `{"hidden":["projects"]}`, http.StatusForbidden},
		{"someone outside can't read them", http.MethodGet, logoOrgStub{}, "", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &scopeFeatureStub{hidden: []string{}}
			handler := scopeFeatureRouter(registered, stub, logoTeamStub{}, scopeOrgStub{tt.org})
			req := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, thunderdome.ScopeFeatureOrganization, stub.kind)
			}
		})
	}
}

// scopeOrgStub is an organization that exists, which the organization middleware looks up first
type scopeOrgStub struct {
	logoOrgStub
}

func (scopeOrgStub) OrganizationGetByID(context.Context, string) (*thunderdome.Organization, error) {
	return &thunderdome.Organization{ID: logoTeamID}, nil
}
