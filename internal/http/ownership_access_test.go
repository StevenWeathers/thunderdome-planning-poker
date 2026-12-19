package http

import (
	"context"
	"errors"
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

const (
	scopeTeamID    = "11111111-1111-4111-8111-111111111111"
	scopeOrgID     = "22222222-2222-4222-8222-222222222222"
	scopeDeptID    = "33333333-3333-4333-8333-333333333333"
	scopeProjectID = "44444444-4444-4444-8444-444444444444"
)

func ptr(s string) *string { return &s }

// accessRequest is a request by ownerUserID, optionally on a team route with the user's team roles
func accessRequest(userType string, teamID string, roles *thunderdome.UserTeamRoleInfo) *http.Request {
	ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
	ctx = context.WithValue(ctx, contextKeyUserType, userType)
	if roles != nil {
		ctx = context.WithValue(ctx, contextKeyUserTeamRoles, roles)
	}
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	r.SetPathValue("teamId", teamID)

	return r
}

type routeCookieStub struct{ CookieManager }

func (routeCookieStub) ValidateSessionCookie(http.ResponseWriter, *http.Request) (string, error) {
	return "session", nil
}

type routeAuthStub struct{ AuthDataSvc }

func (routeAuthStub) GetSessionUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}, nil
}

// the websocket services bind data service methods when constructed
type (
	routePokerStub      struct{ PokerDataSvc }
	routeRetroStub      struct{ RetroDataSvc }
	routeStoryboardStub struct{ StoryboardDataSvc }
)

type routeAlertStub struct{ AlertDataSvc }

func (routeAlertStub) GetActiveAlerts(context.Context) []any { return nil }

// routeTeamStub makes the session user a plain member of a department team
type routeTeamStub struct{ TeamDataSvc }

func (routeTeamStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	return &thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr("MEMBER")}, nil
}

type routeOrgStub struct{ OrganizationDataSvc }

func (routeOrgStub) OrganizationPathExists(context.Context, string, string, string) (bool, error) {
	return true, nil
}

func (routeOrgStub) OrganizationGetByID(context.Context, string) (*thunderdome.Organization, error) {
	return &thunderdome.Organization{}, nil
}

func (routeOrgStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	return "MEMBER", nil
}

func (routeOrgStub) DepartmentUserRole(context.Context, string, string, string) (string, string, error) {
	return "MEMBER", "MEMBER", nil
}

// TestMemberRouteRestrictions sends requests from a plain team, department and organization member
func TestMemberRouteRestrictions(t *testing.T) {
	newHandler := func() http.Handler {
		return New(Service{
			Config: &Config{
				FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true,
			},
			Logger:              otelzap.New(zap.NewNop()),
			Cookie:              routeCookieStub{},
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
			TeamDataSvc:         routeTeamStub{},
			OrganizationDataSvc: routeOrgStub{},
			PokerDataSvc:        routePokerStub{},
			RetroDataSvc:        routeRetroStub{},
			StoryboardDataSvc:   routeStoryboardStub{},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
	}
	do := func(handler http.Handler, method string, path string) int {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(`{}`)))
		return rec.Code
	}
	orgPath := "/api/organizations/" + scopeOrgID
	deptPath := orgPath + "/departments/" + scopeDeptID
	handler := newHandler()

	for _, path := range []string{orgPath + "/teams/" + scopeTeamID, deptPath + "/teams/" + scopeTeamID} {
		t.Run("member cannot invite: "+path, func(t *testing.T) {
			assert.Equal(t, http.StatusForbidden, do(handler, http.MethodPost, path+"/invites"))
		})
	}
	for _, kind := range []string{"battles", "retros", "storyboards"} {
		t.Run("member cannot create "+kind+" owned by another user", func(t *testing.T) {
			path := deptPath + "/teams/" + scopeTeamID + "/users/" + otherUserID + "/" + kind
			assert.Equal(t, http.StatusForbidden, do(handler, http.MethodPost, path))
		})
	}

	for _, path := range []string{
		orgPath + "/invites",
		deptPath + "/invites",
		"/api/teams/" + scopeTeamID + "/invites",
		orgPath + "/teams/" + scopeTeamID + "/invites",
		deptPath + "/teams/" + scopeTeamID + "/invites",
	} {
		t.Run("member cannot list invites: "+path, func(t *testing.T) {
			assert.Equal(t, http.StatusForbidden, do(handler, http.MethodGet, path))
		})
	}
}

func TestOwnedByRequestScope(t *testing.T) {
	roles := &thunderdome.UserTeamRoleInfo{OrganizationID: ptr(scopeOrgID)}

	tests := []struct {
		name     string
		isPublic bool
		orgID    string
		teamID   string
		pathTeam string
		want     bool
	}{
		{name: "public", isPublic: true, want: true},
		{name: "path team", teamID: scopeTeamID, pathTeam: scopeTeamID, want: true},
		{name: "path team organization", orgID: scopeOrgID, pathTeam: scopeTeamID, want: true},
		{name: "another team", teamID: otherUserID, pathTeam: scopeTeamID},
		{name: "another organization", orgID: otherUserID, pathTeam: scopeTeamID},
		{name: "private without a team", teamID: scopeTeamID},
		{name: "organization without a team", orgID: scopeOrgID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := accessRequest(thunderdome.RegisteredUserType, tt.pathTeam, roles)
			assert.Equal(t, tt.want, ownedByRequestScope(r, tt.isPublic, tt.orgID, tt.teamID))
		})
	}
}

type projectMemberStub struct {
	ProjectDataSvc
	member bool
}

func (s projectMemberStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return s.member, "MEMBER", nil
}

func TestConfirmProjectAccess(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name     string
		userType string
		member   bool
		ids      []string
		want     bool
		status   int
	}{
		{name: "no projects", want: true, status: http.StatusOK},
		{name: "member", member: true, ids: []string{scopeProjectID}, want: true, status: http.StatusOK},
		{name: "not a member", ids: []string{scopeProjectID}, status: http.StatusForbidden},
		{name: "invalid id", member: true, ids: []string{"nope"}, status: http.StatusBadRequest},
		{name: "site admin", userType: thunderdome.AdminUserType, ids: []string{scopeProjectID}, want: true, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				Config:         &Config{},
				Logger:         otelzap.New(zap.NewNop()),
				ProjectDataSvc: projectMemberStub{member: tt.member},
			}
			rec := httptest.NewRecorder()

			got := s.confirmProjectAccess(rec, accessRequest(tt.userType, "", nil), tt.ids)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.status, rec.Code)
		})
	}
}

func TestConfirmTeamManager(t *testing.T) {
	tests := []struct {
		name     string
		userType string
		roles    *thunderdome.UserTeamRoleInfo
		want     bool
	}{
		{name: "organization or department route", want: true},
		{name: "team admin of a personal team", roles: &thunderdome.UserTeamRoleInfo{TeamRole: ptr("ADMIN")}, want: true},
		{name: "team admin of an organization team",
			roles: &thunderdome.UserTeamRoleInfo{TeamRole: ptr("ADMIN"), OrganizationID: ptr(scopeOrgID)}},
		{name: "organization admin", want: true,
			roles: &thunderdome.UserTeamRoleInfo{OrganizationID: ptr(scopeOrgID), OrganizationRole: ptr("ADMIN")}},
		{name: "department admin", want: true,
			roles: &thunderdome.UserTeamRoleInfo{OrganizationID: ptr(scopeOrgID), DepartmentRole: ptr("ADMIN")}},
		{name: "site admin", userType: thunderdome.AdminUserType, want: true,
			roles: &thunderdome.UserTeamRoleInfo{OrganizationID: ptr(scopeOrgID)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Logger: otelzap.New(zap.NewNop())}

			got := s.confirmTeamManager(httptest.NewRecorder(), accessRequest(tt.userType, scopeTeamID, tt.roles))

			assert.Equal(t, tt.want, got)
		})
	}
}

type orgMembershipStub struct {
	OrganizationDataSvc
	err            error
	departmentRole string
}

func (s orgMembershipStub) DepartmentUserRole(context.Context, string, string, string) (string, string, error) {
	return "MEMBER", s.departmentRole, nil
}

func (s orgMembershipStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	return "MEMBER", s.err
}

func TestCanAddWithoutInvite(t *testing.T) {
	orgTeam := &thunderdome.UserTeamRoleInfo{OrganizationID: ptr(scopeOrgID)}
	deptTeam := &thunderdome.UserTeamRoleInfo{OrganizationID: ptr(scopeOrgID), DepartmentID: ptr(scopeDeptID)}

	tests := []struct {
		name  string
		roles *thunderdome.UserTeamRoleInfo
		err   error
		dept  string
		want  bool
	}{
		{name: "department user", roles: deptTeam, dept: "MEMBER", want: true},
		{name: "organization user outside the department", roles: deptTeam},
		{name: "personal team", roles: &thunderdome.UserTeamRoleInfo{}, want: true},
		{name: "organization user", roles: orgTeam, want: true},
		{name: "user outside the organization", roles: orgTeam, err: errors.New("not found")},
		{name: "unknown scope"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{OrganizationDataSvc: orgMembershipStub{err: tt.err, departmentRole: tt.dept}}

			got := s.canAddWithoutInvite(accessRequest(thunderdome.RegisteredUserType, scopeTeamID, tt.roles), otherUserID)

			assert.Equal(t, tt.want, got)
		})
	}
}

type unverifiedUserStub struct{ UserDataSvc }

func (unverifiedUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{}, nil
}

func TestOwnInvitesAccess(t *testing.T) {
	tests := []struct {
		name      string
		ldap      bool
		header    bool
		otherUser bool
		want      int
	}{
		{name: "unverified user", want: http.StatusForbidden},
		{name: "unverified LDAP user", ldap: true, want: http.StatusOK},
		{name: "unverified header auth user", header: true, want: http.StatusOK},
		{name: "another user's invites with LDAP", ldap: true, otherUser: true, want: http.StatusForbidden},
		{name: "another user's invites with header auth", header: true, otherUser: true, want: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				Config: &Config{ExternalAPIVerifyRequired: true, LdapEnabled: tt.ldap, HeaderAuthEnabled: tt.header},
				Logger: otelzap.New(zap.NewNop()), UserDataSvc: unverifiedUserStub{},
			}
			r := accessRequest(thunderdome.RegisteredUserType, "", nil)
			userID := r.Context().Value(contextKeyUserID).(string)
			if tt.otherUser {
				userID = otherUserID
			}
			r.SetPathValue("userId", userID)
			w := httptest.NewRecorder()

			s.ownInvitesAccess()(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })(w, r)

			assert.Equal(t, tt.want, w.Code)
		})
	}
}

type retroGetStub struct {
	RetroDataSvc
	joinCode  string
	statusErr error
}

func (s retroGetStub) RetroGetByID(string, string) (*thunderdome.Retro, error) {
	return &thunderdome.Retro{JoinCode: s.joinCode}, nil
}

func (s retroGetStub) GetRetroUserActiveStatus(string, string) error { return s.statusErr }

func TestHandleRetroGetJoinCode(t *testing.T) {
	validate = validator.New()
	notJoined := errors.New("sql: no rows in result set")

	tests := []struct {
		name     string
		userType string
		joinCode string
		err      error
		want     int
	}{
		{name: "open retro", err: notJoined, want: http.StatusOK},
		{name: "joined", joinCode: "code", want: http.StatusOK},
		{name: "currently connected", joinCode: "code", err: errors.New("DUPLICATE_RETRO_USER"), want: http.StatusOK},
		{name: "not joined", joinCode: "code", err: notJoined, want: http.StatusForbidden},
		{name: "site admin", userType: thunderdome.AdminUserType, joinCode: "code", err: notJoined, want: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				Logger:       otelzap.New(zap.NewNop()),
				RetroDataSvc: retroGetStub{joinCode: tt.joinCode, statusErr: tt.err},
				TeamDataSvc:  &viewerTeamStub{},
			}
			r := accessRequest(tt.userType, "", nil)
			r.SetPathValue("retroId", scopeProjectID)
			rec := httptest.NewRecorder()

			s.handleRetroGet()(rec, r)

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}

func (s projectMemberStub) IsProjectArchived(context.Context, string) (bool, error) {
	return false, nil
}
