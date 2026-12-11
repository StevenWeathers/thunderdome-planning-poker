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
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type pokerSettingsStub struct{ PokerDataSvc }

func (pokerSettingsStub) settings() (*thunderdome.PokerSettings, error) {
	return &thunderdome.PokerSettings{JoinCode: "join-code"}, nil
}

func (s pokerSettingsStub) GetSettingsByOrganization(context.Context, string) (*thunderdome.PokerSettings, error) {
	return s.settings()
}

func (s pokerSettingsStub) GetSettingsByDepartment(context.Context, string) (*thunderdome.PokerSettings, error) {
	return s.settings()
}

func (s pokerSettingsStub) GetSettingsByTeam(context.Context, string) (*thunderdome.PokerSettings, error) {
	return s.settings()
}

type retroSettingsStub struct{ RetroDataSvc }

func (retroSettingsStub) settings() (*thunderdome.RetroSettings, error) {
	return &thunderdome.RetroSettings{JoinCode: "join-code"}, nil
}

func (s retroSettingsStub) GetSettingsByOrganization(context.Context, string) (*thunderdome.RetroSettings, error) {
	return s.settings()
}

func (s retroSettingsStub) GetSettingsByDepartment(context.Context, string) (*thunderdome.RetroSettings, error) {
	return s.settings()
}

func (s retroSettingsStub) GetSettingsByTeam(context.Context, string) (*thunderdome.RetroSettings, error) {
	return s.settings()
}

// going through the router checks that handlers read the path parameters the routes declare
func TestSettingsRoutesReadTheirPathParameters(t *testing.T) {
	handler := New(Service{
		Config:              &Config{FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true},
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         routeAuthStub{},
		AlertDataSvc:        routeAlertStub{},
		TeamDataSvc:         routeTeamStub{},
		OrganizationDataSvc: routeOrgStub{},
		PokerDataSvc:        pokerSettingsStub{},
		RetroDataSvc:        retroSettingsStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

	orgPath := "/api/organizations/" + scopeOrgID
	for _, scope := range []string{orgPath, orgPath + "/departments/" + scopeDeptID, "/api/teams/" + scopeTeamID} {
		for _, kind := range []string{"/poker-settings", "/retro-settings"} {
			t.Run(scope+kind, func(t *testing.T) {
				rec := httptest.NewRecorder()

				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, scope+kind, nil))

				require.Equal(t, http.StatusOK, rec.Code)
				assert.Contains(t, rec.Body.String(), "join-code")
			})
		}
	}
}

type scaleStub struct {
	PokerDataSvc
	organizationID string
	teamID         string
}

func (s scaleStub) GetEstimationScale(context.Context, string) (*thunderdome.EstimationScale, error) {
	return &thunderdome.EstimationScale{OrganizationID: s.organizationID, TeamID: s.teamID}, nil
}

type templateStub struct {
	RetroTemplateDataSvc
	organizationID string
}

func (s templateStub) GetTemplateByID(context.Context, string) (*thunderdome.RetroTemplate, error) {
	return &thunderdome.RetroTemplate{OrganizationID: &s.organizationID}, nil
}

func TestConfirmSettingsReferences(t *testing.T) {
	tests := []struct {
		name   string
		orgID  string
		teamID string
		want   bool
	}{
		{name: "same organization", orgID: scopeOrgID, want: true},
		{name: "another organization", orgID: otherUserID},
		{name: "a team's own", orgID: scopeOrgID, teamID: scopeTeamID},
	}
	organizationRequest := func() *http.Request {
		r := accessRequest(thunderdome.RegisteredUserType, "", nil)
		r.SetPathValue("orgId", scopeOrgID)

		return r
	}

	for _, tt := range tests {
		t.Run("scale: "+tt.name, func(t *testing.T) {
			s := &Service{Logger: otelzap.New(zap.NewNop()),
				PokerDataSvc: scaleStub{organizationID: tt.orgID, teamID: tt.teamID}}

			got := s.confirmSettingsScale(httptest.NewRecorder(), organizationRequest(), ptr(scopeProjectID))

			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("template of another organization", func(t *testing.T) {
		s := &Service{Logger: otelzap.New(zap.NewNop()), RetroTemplateDataSvc: templateStub{organizationID: otherUserID}}

		assert.False(t, s.confirmSettingsTemplate(httptest.NewRecorder(), organizationRequest(), ptr(scopeProjectID)))
	})

	t.Run("nothing chosen", func(t *testing.T) {
		s := &Service{}

		assert.True(t, s.confirmSettingsScale(httptest.NewRecorder(), organizationRequest(), nil))
		assert.True(t, s.confirmSettingsTemplate(httptest.NewRecorder(), organizationRequest(), ptr("")))
	})
}

type projectRoleStub struct{ ProjectDataSvc }

func (projectRoleStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return true, thunderdome.AdminUserType, nil
}

func TestProjectAdminOnlyKeepsTheRole(t *testing.T) {
	validate = validator.New()
	s := &Service{Logger: otelzap.New(zap.NewNop()), ProjectDataSvc: projectRoleStub{}}
	r := accessRequest(thunderdome.RegisteredUserType, "", nil)
	r.SetPathValue("projectId", scopeProjectID)
	var role any

	s.projectAdminOnly(func(_ http.ResponseWriter, r *http.Request) {
		role = r.Context().Value(contextKeyUserProjectRole)
	})(httptest.NewRecorder(), r)

	assert.Equal(t, thunderdome.AdminUserType, role)
}

type departmentTeamStub struct {
	TeamDataSvc
	added *bool
}

func (s departmentTeamStub) TeamAddUser(context.Context, string, string, string) (string, error) {
	*s.added = true
	return scopeTeamID, nil
}

func TestOrganizationTeamAddUserRequiresDepartmentMembership(t *testing.T) {
	validate = validator.New()

	for _, departmentRole := range []string{"", "MEMBER"} {
		t.Run("department role "+departmentRole, func(t *testing.T) {
			added := false
			notified := &notificationStub{}
			s := &Service{
				Config:              &Config{OrganizationsEnabled: true},
				Logger:              otelzap.New(zap.NewNop()),
				OrganizationDataSvc: orgMembershipStub{departmentRole: departmentRole},
				TeamDataSvc:         departmentTeamStub{added: &added},
				NotificationDataSvc: notified,
			}
			roles := &thunderdome.UserTeamRoleInfo{OrganizationID: ptr(scopeOrgID), DepartmentID: ptr(scopeDeptID)}
			base := accessRequest(thunderdome.RegisteredUserType, scopeTeamID, roles)
			r := httptest.NewRequestWithContext(base.Context(), http.MethodPost, "/",
				strings.NewReader(`{"userId":"`+otherUserID+`","role":"MEMBER"}`))
			r.SetPathValue("orgId", scopeOrgID)
			r.SetPathValue("teamId", scopeTeamID)

			s.handleOrganizationTeamAddUser()(httptest.NewRecorder(), r)

			assert.Equal(t, departmentRole != "", added)
			assert.Equal(t, added, notified.action == "added", "notified only once added")
		})
	}
}

type inviteUserStub struct{ UserDataSvc }

func (inviteUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{Email: "someone@example.com", Verified: true}, nil
}

type otherTeamInviteStub struct{ TeamDataSvc }

func (otherTeamInviteStub) TeamUserGetInviteByID(context.Context, string) (thunderdome.TeamUserInvite, error) {
	return thunderdome.TeamUserInvite{Email: "invited@example.com"}, nil
}

type otherOrgInviteStub struct{ OrganizationDataSvc }

func (otherOrgInviteStub) OrganizationUserGetInviteByID(context.Context, string) (thunderdome.OrganizationUserInvite, error) {
	return thunderdome.OrganizationUserInvite{Email: "invited@example.com"}, nil
}

func (otherOrgInviteStub) DepartmentUserGetInviteByID(context.Context, string) (thunderdome.DepartmentUserInvite, error) {
	return thunderdome.DepartmentUserInvite{Email: "invited@example.com"}, nil
}

func TestInviteEmailMismatchIsRejected(t *testing.T) {
	validate = validator.New()
	s := &Service{
		Config:              &Config{OrganizationsEnabled: true},
		Logger:              otelzap.New(zap.NewNop()),
		UserDataSvc:         inviteUserStub{},
		TeamDataSvc:         otherTeamInviteStub{},
		OrganizationDataSvc: otherOrgInviteStub{},
	}
	handlers := map[string]http.HandlerFunc{
		"team":         s.handleUserTeamInvite(),
		"organization": s.handleUserOrganizationInvite(),
		"department":   s.handleUserDepartmentInvite(),
	}

	for name, handler := range handlers {
		t.Run(name, func(t *testing.T) {
			r := accessRequest(thunderdome.RegisteredUserType, "", nil)
			r.SetPathValue("userId", ownerUserID)
			r.SetPathValue("inviteId", scopeProjectID)
			rec := httptest.NewRecorder()

			handler(rec, r)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Contains(t, rec.Body.String(), "INVITE_EMAIL_MISMATCH")
		})
	}
}

func (s projectRoleStub) IsProjectArchived(context.Context, string) (bool, error) { return false, nil }
