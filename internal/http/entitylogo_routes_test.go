package http

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const logoTeamID = "6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11"

type logoStub struct {
	EntityLogoDataSvc
	saved   *thunderdome.EntityLogo
	kind    thunderdome.EntityLogoKind
	ownerID string
	deleted []string
	err     error
}

func (s *logoStub) SetLogo(_ context.Context, kind thunderdome.EntityLogoKind, ownerID string, logo thunderdome.EntityLogo) (int64, error) {
	s.saved, s.kind, s.ownerID = &logo, kind, ownerID
	return 1700000000000, s.err
}

func (s *logoStub) GetLogo(context.Context, thunderdome.EntityLogoKind, string) (*thunderdome.EntityLogo, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &thunderdome.EntityLogo{ContentType: "image/png", Data: []byte("pixels")}, nil
}

func (s *logoStub) DeleteLogo(_ context.Context, kind thunderdome.EntityLogoKind, ownerID string) error {
	s.deleted = append(s.deleted, string(kind)+" "+ownerID)
	return s.err
}

type logoTeamStub struct {
	TeamDataSvc
	teamRole   string
	member     bool
	subscribed bool
}

func (s logoTeamStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	roles := &thunderdome.UserTeamRoleInfo{TeamID: logoTeamID}
	if s.member {
		roles.AssociationLevel = "TEAM"
		roles.TeamRole = &s.teamRole
	}
	return roles, nil
}

func (s logoTeamStub) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

type logoOrgStub struct {
	OrganizationDataSvc
	role       string
	subscribed bool
}

func (s logoOrgStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	if s.role == "" {
		return "", errors.New("not a member")
	}
	return s.role, nil
}

func (s logoOrgStub) OrganizationIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

func logoRouter(user *thunderdome.User, logos *logoStub, teams logoTeamStub, orgs logoOrgStub, config *Config) http.Handler {
	return New(Service{
		Config: config,
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  avatarAuthStub{user: user},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{
			EntityLogoDataSvc:   logos,
			TeamDataSvc:         teams,
			OrganizationDataSvc: orgs,
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestTeamLogoUpload(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	admin := &thunderdome.User{ID: otherUserID, Type: thunderdome.AdminUserType}
	large := avatarPicture(t, 300)
	require.Greater(t, int64(len(large)), maxJSONRequestBodyBytes)

	tests := []struct {
		name          string
		user          *thunderdome.User
		team          logoTeamStub
		uploads       bool
		subscriptions bool
		contentType   string
		body          []byte
		status        int
	}{
		{"a team admin uploads", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, true, false, "image/png", large, http.StatusOK},
		{"a subscribed team when subscriptions are on", registered, logoTeamStub{member: true, teamRole: "ADMIN", subscribed: true}, true, true, "image/png", large, http.StatusOK},
		{"an unsubscribed team when subscriptions are on", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, true, true, "image/png", large, http.StatusForbidden},
		{"a global admin bypasses the subscription", admin, logoTeamStub{member: true, teamRole: "ADMIN"}, true, true, "image/png", large, http.StatusOK},
		{"a team member who isn't an admin can't", registered, logoTeamStub{member: true, teamRole: "MEMBER"}, true, false, "image/png", large, http.StatusForbidden},
		{"a viewer can't", registered, logoTeamStub{member: true, teamRole: "VIEWER"}, true, false, "image/png", large, http.StatusForbidden},
		{"someone outside the team can't", registered, logoTeamStub{}, true, false, "image/png", large, http.StatusForbidden},
		{"uploads turned off", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, false, false, "image/png", avatarPicture(t, 10), http.StatusNotFound},
		{"uploads turned off, which also takes the exemption from the JSON limit", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, false, false, "image/png", large, http.StatusRequestEntityTooLarge},
		{"not declared as an image", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, true, false, "text/plain", large, http.StatusBadRequest},
		{"not really an image", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, true, false, "image/png", []byte("<html><script>"), http.StatusBadRequest},
		{"svg", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, true, false, "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), http.StatusBadRequest},
		{"too large", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, true, false, "image/png", make([]byte, thunderdome.EntityLogoMaxBytes+1), http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &logoStub{}
			handler := logoRouter(tt.user, stub, tt.team, logoOrgStub{}, &Config{
				FeatureLogoUploads: tt.uploads, SubscriptionsEnabled: tt.subscriptions,
			})
			req := httptest.NewRequest(http.MethodPost, "/api/teams/"+logoTeamID+"/logo", bytes.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status != http.StatusOK {
				assert.Nil(t, stub.saved)
				return
			}
			assert.Contains(t, rec.Body.String(), `"logoVersion":1700000000000`)
			assert.Equal(t, thunderdome.EntityLogoTeam, stub.kind)
			assert.Equal(t, logoTeamID, stub.ownerID)
			assert.Equal(t, "image/png", stub.saved.ContentType)
		})
	}
}

func TestTeamLogoReadAndRemove(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	admin := &thunderdome.User{ID: otherUserID, Type: thunderdome.AdminUserType}

	t.Run("a team member sees it", func(t *testing.T) {
		rec := httptest.NewRecorder()
		logoRouter(registered, &logoStub{}, logoTeamStub{member: true, teamRole: "VIEWER"}, logoOrgStub{}, &Config{}).ServeHTTP(rec,
			httptest.NewRequest(http.MethodGet, "/api/teams/"+logoTeamID+"/logo", nil))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "image/png", rec.Header().Get("Content-Type"))
		assert.Equal(t, "private, max-age=3600", rec.Header().Get("Cache-Control"))
		assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
		assert.Equal(t, "pixels", rec.Body.String())
	})

	t.Run("someone outside the team doesn't", func(t *testing.T) {
		rec := httptest.NewRecorder()
		logoRouter(registered, &logoStub{}, logoTeamStub{}, logoOrgStub{}, &Config{}).ServeHTTP(rec,
			httptest.NewRequest(http.MethodGet, "/api/teams/"+logoTeamID+"/logo", nil))

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.NotContains(t, rec.Body.String(), "pixels")
	})

	t.Run("a team without one is not found", func(t *testing.T) {
		rec := httptest.NewRecorder()
		logoRouter(registered, &logoStub{err: thunderdome.ErrLogoNotFound}, logoTeamStub{member: true, teamRole: "MEMBER"}, logoOrgStub{}, &Config{}).ServeHTTP(rec,
			httptest.NewRequest(http.MethodGet, "/api/teams/"+logoTeamID+"/logo", nil))

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	removal := []struct {
		name    string
		user    *thunderdome.User
		team    logoTeamStub
		status  int
		deleted []string
	}{
		// removing stays possible when uploads are off and the subscription has ended, as the config here is
		{"a team admin removes it", registered, logoTeamStub{member: true, teamRole: "ADMIN"}, http.StatusOK, []string{"team " + logoTeamID}},
		{"a global admin removes any", admin, logoTeamStub{}, http.StatusOK, []string{"team " + logoTeamID}},
		{"not a member", registered, logoTeamStub{member: true, teamRole: "MEMBER"}, http.StatusForbidden, nil},
		{"not outside the team", registered, logoTeamStub{}, http.StatusForbidden, nil},
	}
	for _, tt := range removal {
		t.Run(tt.name, func(t *testing.T) {
			stub := &logoStub{}
			rec := httptest.NewRecorder()

			logoRouter(tt.user, stub, tt.team, logoOrgStub{}, &Config{SubscriptionsEnabled: true}).ServeHTTP(rec,
				httptest.NewRequest(http.MethodDelete, "/api/teams/"+logoTeamID+"/logo", nil))

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.deleted, stub.deleted)
		})
	}
}

func TestOrganizationLogo(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	picture := avatarPicture(t, 20)

	upload := func(org logoOrgStub, subscriptions bool) (*httptest.ResponseRecorder, *logoStub) {
		stub := &logoStub{}
		req := httptest.NewRequest(http.MethodPost, "/api/organizations/"+logoTeamID+"/logo", bytes.NewReader(picture))
		req.Header.Set("Content-Type", "image/png")
		rec := httptest.NewRecorder()
		logoRouter(registered, stub, logoTeamStub{}, org, &Config{FeatureLogoUploads: true, SubscriptionsEnabled: subscriptions}).ServeHTTP(rec, req)

		return rec, stub
	}

	rec, stub := upload(logoOrgStub{role: "ADMIN", subscribed: true}, true)
	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, thunderdome.EntityLogoOrganization, stub.kind)

	rec, stub = upload(logoOrgStub{role: "ADMIN"}, true)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Contains(t, rec.Body.String(), "ORGANIZATION_SUBSCRIPTION_REQUIRED")
	assert.Nil(t, stub.saved)

	rec, stub = upload(logoOrgStub{role: "MEMBER", subscribed: true}, true)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Nil(t, stub.saved)

	rec, _ = upload(logoOrgStub{role: "ADMIN"}, false)
	assert.Equal(t, http.StatusOK, rec.Code, "without subscriptions enabled it is free")
}
