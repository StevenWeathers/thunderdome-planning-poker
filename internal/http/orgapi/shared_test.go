package orgapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	testProjectID = "6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11"
	testEntityID  = "2c5a083a-2ec3-4b0f-9c5b-0e2c4a5d7f90"
	testUserID    = "9b1f6a77-9e5b-4c5e-8d2d-6a0e4f7b2c11"
	ownerUserID   = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
	otherUserID   = "0b8e4c7a-91f3-4a6e-8d2b-5e7c3f1a2b44"
	childID       = "0f8fad5b-d9cb-469f-a165-70867728950e"
	targetID      = "7c9e6679-7425-40de-944b-e07fc1f90ae7"
)

func ptr(s string) *string { return &s }

// accessRequest is a request by ownerUserID, optionally on a team route with the user's team roles
func accessRequest(userType string, teamID string, roles *thunderdome.UserTeamRoleInfo) *http.Request {
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
	if roles != nil {
		ctx = context.WithValue(ctx, web.ContextKeyUserTeamRoles, roles)
	}
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	r.SetPathValue("teamId", teamID)

	return r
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

const scopeTeamID = "11111111-1111-4111-8111-111111111111"
const scopeOrgID = "22222222-2222-4222-8222-222222222222"
const scopeDeptID = "33333333-3333-4333-8333-333333333333"

// notificationStub records the last notification sent
type notificationStub struct {
	NotificationDataSvc
	action string
	userID string
	ids    []string
}

func (s *notificationStub) NotifyAddedToTeam(_ context.Context, teamID string, userID string) error {
	s.action, s.userID, s.ids = "added", userID, []string{teamID}
	return nil
}

const notificationUserID = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"

func serveProject(h http.HandlerFunc, method string, body string, userType string, role string, path map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/", strings.NewReader(body))
	for name, value := range path {
		req.SetPathValue(name, value)
	}
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
	ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, role)
	rec := httptest.NewRecorder()
	h(rec, req.WithContext(ctx))

	return rec
}
