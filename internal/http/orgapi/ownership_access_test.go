package orgapi

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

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
