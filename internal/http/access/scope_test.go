package access

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type scopeOrgs struct {
	Organizations
	orgRole, departmentRole string
	err                     error
}

func (s scopeOrgs) OrganizationUserRole(context.Context, string, string) (string, error) {
	return s.orgRole, s.err
}

func (s scopeOrgs) DepartmentUserRole(context.Context, string, string, string) (string, string, error) {
	return s.orgRole, s.departmentRole, s.err
}

type scopeTeams struct {
	Teams
	roles *thunderdome.UserTeamRoleInfo
	err   error
}

func (s scopeTeams) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	return s.roles, s.err
}

func scopeGuard(orgs Organizations, teams Teams) *Guard {
	return &Guard{Logger: otelzap.New(zap.NewNop()), Organizations: orgs, Teams: teams}
}

func ptr(s string) *string { return &s }

const (
	admin  = thunderdome.AdminUserType
	member = thunderdome.EntityMemberUserType
	user   = thunderdome.RegisteredUserType
)

func TestOrgScope(t *testing.T) {
	tests := []struct {
		name, userType, role string
		err                  error
		adminOnly            bool
		wantRole, wantCode   string
		wantStatus           int
	}{
		{"application admin", admin, "", errors.New("unused"), true, admin, "", 0},
		{"member", user, member, nil, false, member, "", 0},
		{"admin", user, admin, nil, true, admin, "", 0},
		{"member needs admin", user, member, nil, true, "", "REQUIRES_ORG_ADMIN", http.StatusForbidden},
		{"not a member", user, "", errors.New("none"), false, "", "ORGANIZATION_USER_REQUIRED", http.StatusForbidden},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := scopeGuard(scopeOrgs{orgRole: tc.role, err: tc.err}, nil)

			role, d := g.orgScope(context.Background(), "u", tc.userType, "o", tc.adminOnly)

			if tc.wantStatus == 0 {
				assert.Nil(t, d)
				assert.Equal(t, tc.wantRole, role)
				return
			}
			assert.Equal(t, tc.wantStatus, d.status)
			assert.Contains(t, d.err.Error(), tc.wantCode)
		})
	}
}

func TestDepartmentScope(t *testing.T) {
	tests := []struct {
		name, userType, orgRole, deptRole string
		err                               error
		adminOnly                         bool
		wantCode                          string
	}{
		{"application admin", admin, "", "", errors.New("unused"), true, ""},
		{"department member", user, member, member, nil, false, ""},
		{"organization admin without department role", user, admin, "", nil, false, ""},
		{"department admin", user, member, admin, nil, true, ""},
		{"organization admin", user, admin, member, nil, true, ""},
		{"no roles", user, member, "", nil, false, "REQUIRES_DEPARTMENT_USER"},
		{"lookup fails", user, "", "", errors.New("none"), true, "REQUIRES_DEPARTMENT_USER"},
		{"member needs admin", user, member, member, nil, true, "REQUIRES_DEPARTMENT_OR_ORGANIZATION_ADMIN"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := scopeGuard(scopeOrgs{orgRole: tc.orgRole, departmentRole: tc.deptRole, err: tc.err}, nil)

			orgRole, deptRole, d := g.departmentScope(context.Background(), "u", tc.userType, "o", "d", tc.adminOnly)

			if tc.wantCode == "" {
				assert.Nil(t, d)
				if tc.userType == admin {
					assert.Equal(t, admin, orgRole)
					assert.Equal(t, admin, deptRole)
				}
				return
			}
			assert.Equal(t, http.StatusForbidden, d.status)
			assert.Contains(t, d.err.Error(), tc.wantCode)
		})
	}
}

func TestTeamAllowed(t *testing.T) {
	tests := []struct {
		name, userType string
		roles          thunderdome.UserTeamRoleInfo
		adminOnly      bool
		want           bool
	}{
		{"application admin", admin, thunderdome.UserTeamRoleInfo{}, true, true},
		{"team member", user, thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr(member)}, false, true},
		{"team member needs admin", user, thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr(member)}, true, false},
		{"team admin", user, thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr(admin)}, true, true},
		{"department admin", user, thunderdome.UserTeamRoleInfo{DepartmentRole: ptr(admin)}, true, true},
		{"organization admin", user, thunderdome.UserTeamRoleInfo{OrganizationRole: ptr(admin)}, false, true},
		{"organization member only", user, thunderdome.UserTeamRoleInfo{OrganizationRole: ptr(member)}, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, teamAllowed(tc.userType, &tc.roles, tc.adminOnly))
		})
	}
}

func TestTeamScope(t *testing.T) {
	notFound := errors.New("TEAM_NOT_FOUND")
	tests := []struct {
		name, userType string
		roles          *thunderdome.UserTeamRoleInfo
		err            error
		isRead         bool
		wantStatus     int
	}{
		{"member reads", user, &thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr(member)}, nil, true, 0},
		{"member writes", user, &thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr(member)}, nil, false, 0},
		{"viewer reads", user, &thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr(thunderdome.EntityViewerUserType)}, nil, true, 0},
		{"viewer writes", user, &thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr(thunderdome.EntityViewerUserType)}, nil, false, http.StatusForbidden},
		{"not in team", user, &thunderdome.UserTeamRoleInfo{}, nil, true, http.StatusForbidden},
		{"lookup fails", user, nil, errors.New("db"), true, http.StatusForbidden},
		{"no such team", user, nil, notFound, true, http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := scopeGuard(nil, scopeTeams{roles: tc.roles, err: tc.err})

			roles, d := g.teamScope(context.Background(), "u", tc.userType, "t", tc.isRead)

			if tc.wantStatus == 0 {
				assert.Nil(t, d)
				assert.Equal(t, tc.roles, roles)
				return
			}
			assert.Equal(t, tc.wantStatus, d.status)
		})
	}
}
