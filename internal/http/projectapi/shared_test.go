package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-playground/validator/v10"
)

const (
	scopeLookupID  = "55555555-5555-4555-8555-555555555555"
	scopeProjectID = "44444444-4444-4444-8444-444444444444"
	scopeItemID    = "66666666-6666-4666-8666-666666666666"
	ownerUserID    = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
	childID        = "0f8fad5b-d9cb-469f-a165-70867728950e"
)
const inviteCodeTestID = "7f4a0d4e-0a4b-4d52-8f0e-2c7f1f1c9a11"
const inviteCodeTestCode = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

type inviteCodeStub struct {
	resolveErr error
	kind       string
	issued     []string
	verified   []string
	queued     []string
	cleared    []string
	queueErr   error
}

func (c *inviteCodeStub) InviteSendQueue(_ context.Context, kind string, inviteID string, reason string) error {
	c.queued = append(c.queued, kind+":"+inviteID+":"+reason)

	return c.queueErr
}

func (c *inviteCodeStub) InviteSendGone(_ context.Context, kind string, inviteID string) error {
	c.cleared = append(c.cleared, kind+":"+inviteID)

	return nil
}

func (c *inviteCodeStub) InviteCodeIssue(_ context.Context, kind string, inviteID string) (string, error) {
	c.issued = append(c.issued, kind+":"+inviteID)

	return inviteCodeTestCode, nil
}

func (c *inviteCodeStub) InviteCodeResolve(_ context.Context, kind string, code string) (string, error) {
	c.kind = kind
	if c.resolveErr != nil || code != inviteCodeTestCode {
		if c.resolveErr == nil {
			return "", thunderdome.ErrInviteNotFound
		}

		return "", c.resolveErr
	}

	return inviteCodeTestID, nil
}

func (c *inviteCodeStub) InviteCodeVerifyEmail(_ context.Context, userID string, _ string) error {
	c.verified = append(c.verified, userID)

	return nil
}

type viewerTeamStub struct {
	access.Teams
	roles thunderdome.UserTeamRoleInfo
	scope *thunderdome.SessionScope
}

func (s *viewerTeamStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	return &s.roles, nil
}

func (s *viewerTeamStub) ViewerSessionScope(context.Context, thunderdome.SessionType, string,
	string) (*thunderdome.SessionScope, error) {
	return s.scope, nil
}

func viewerRoles(team string, org string) thunderdome.UserTeamRoleInfo {
	roles := thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: &team}
	if org != "" {
		roles.OrganizationRole = &org
	}
	return roles
}

const viewerTestEntityID = "0f8fad5b-d9cb-469f-a165-70867728950e"

func viewerRequest(method string, pathName string) (*http.Request, *httptest.ResponseRecorder) {
	validate = validator.New()
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, viewerTestUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
	req := httptest.NewRequestWithContext(ctx, method, "/", nil)
	req.SetPathValue(pathName, viewerTestEntityID)

	return req, httptest.NewRecorder()
}

const viewerTestUserID = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"

// notificationStub records the last notification sent
type notificationStub struct {
	NotificationDataSvc
	action string
	userID string
	ids    []string
}

func (s *notificationStub) NotifyRoadmapUpdate(_ context.Context, roadmapID string, actorID string, health string,
	admins bool,
) error {
	s.action, s.userID, s.ids = "roadmap", actorID, []string{roadmapID, health, strconv.FormatBool(admins)}
	return nil
}

func (s *notificationStub) NotifyAddedToTeam(_ context.Context, teamID string, userID string) error {
	s.action, s.userID, s.ids = "added", userID, []string{teamID}
	return nil
}
