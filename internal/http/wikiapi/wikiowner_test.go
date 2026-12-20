package wikiapi

import (
	"context"
	"errors"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *wikiStub) PurgePage(context.Context, string, string) error { return s.err }

// wikiOwnerRoles is the roles whoever asks has in the organization, department and team of the path, empty for none
type wikiOwnerRoles struct{ org, department, team string }

type wikiOwnerOrgStub struct {
	routeOrgStub
	roles      wikiOwnerRoles
	subscribed bool
}

func (s wikiOwnerOrgStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	if s.roles.org == "" {
		return "", errors.New("ORGANIZATION_USER_REQUIRED")
	}
	return s.roles.org, nil
}

func (s wikiOwnerOrgStub) DepartmentUserRole(context.Context, string, string, string) (string, string, error) {
	return s.roles.org, s.roles.department, nil
}

func (s wikiOwnerOrgStub) OrganizationIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

type wikiOwnerTeamStub struct {
	TeamDataSvc
	roles      wikiOwnerRoles
	subscribed bool
}

func (s wikiOwnerTeamStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	optional := func(role string) *string {
		if role == "" {
			return nil
		}
		return &role
	}
	level := "TEAM"
	if s.roles.team == "" {
		level = "ORGANIZATION"
	}

	return &thunderdome.UserTeamRoleInfo{
		AssociationLevel: level,
		TeamRole:         optional(s.roles.team),
		DepartmentRole:   optional(s.roles.department),
		OrganizationRole: optional(s.roles.org),
	}, nil
}

func (s wikiOwnerTeamStub) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}
