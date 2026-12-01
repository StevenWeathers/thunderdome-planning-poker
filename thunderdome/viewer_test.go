package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUserTeamRoleInfoEffectiveRole(t *testing.T) {
	role := func(r string) *string {
		if r == "" {
			return nil
		}
		return &r
	}

	tests := []struct {
		name                         string
		team, department, org, wants string
		viewer                       bool
	}{
		{name: "no roles"},
		{name: "team viewer", team: "VIEWER", org: "MEMBER", wants: "VIEWER", viewer: true},
		{name: "team member beats org viewer", team: "MEMBER", org: "VIEWER", wants: "MEMBER"},
		{name: "department viewer beats org member", department: "VIEWER", org: "MEMBER", wants: "VIEWER", viewer: true},
		{name: "department member beats org viewer", department: "MEMBER", org: "VIEWER", wants: "MEMBER"},
		{name: "org viewer alone", org: "VIEWER", wants: "VIEWER", viewer: true},
		{name: "team admin", team: "ADMIN", org: "VIEWER", wants: "ADMIN"},
		{name: "org admin over team viewer", team: "VIEWER", org: "ADMIN", wants: "ADMIN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			roles := &UserTeamRoleInfo{
				TeamRole: role(tt.team), DepartmentRole: role(tt.department), OrganizationRole: role(tt.org),
			}

			assert.Equal(t, tt.wants, roles.EffectiveRole())
			assert.Equal(t, tt.viewer, roles.IsViewer())
		})
	}
}
