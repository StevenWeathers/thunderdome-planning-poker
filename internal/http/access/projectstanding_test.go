package access

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type membership struct {
	member bool
	role   string
	err    error
}

func (m membership) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return m.member, m.role, m.err
}

func TestProjectStandingOf(t *testing.T) {
	tests := []struct {
		name     string
		userType string
		m        membership
		want     ProjectStanding
		wantErr  bool
	}{
		{"application admin", thunderdome.AdminUserType, membership{err: errors.New("unused")},
			ProjectStanding{Open: true, Edit: true, Admin: true}, false},
		{"project admin", thunderdome.RegisteredUserType, membership{member: true, role: thunderdome.AdminUserType},
			ProjectStanding{Open: true, Edit: true, Admin: true, Role: thunderdome.AdminUserType}, false},
		{"member", thunderdome.RegisteredUserType, membership{member: true, role: thunderdome.EntityMemberUserType},
			ProjectStanding{Open: true, Edit: true, Role: thunderdome.EntityMemberUserType}, false},
		{"viewer only watches", thunderdome.RegisteredUserType,
			membership{member: true, role: thunderdome.EntityViewerUserType},
			ProjectStanding{Open: true, Role: thunderdome.EntityViewerUserType}, false},
		{"not a member", thunderdome.RegisteredUserType, membership{}, ProjectStanding{}, false},
		{"membership unreadable", thunderdome.RegisteredUserType,
			membership{member: true, role: thunderdome.AdminUserType, err: errors.New("db")}, ProjectStanding{}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ProjectStandingOf(context.Background(), tc.m, "user", tc.userType, "project")

			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.wantErr, err != nil)
		})
	}
}
