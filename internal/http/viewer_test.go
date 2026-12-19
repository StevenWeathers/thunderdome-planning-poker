package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	viewerTestUserID    = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
	viewerTestEntityID  = "0f8fad5b-d9cb-469f-a165-70867728950e"
	viewerTestProjectID = "7c9e6679-7425-40de-944b-e07fc1f90ae7"
)

type viewerTeamStub struct {
	TeamDataSvc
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

type viewerProjectStub struct {
	ProjectDataSvc
	// roles is keyed by project ID, projects missing from it are ones the user can't open
	roles map[string]string
}

func (s *viewerProjectStub) IsUserProjectMember(_ context.Context, _ string, projectID string) (bool, string, error) {
	role, ok := s.roles[projectID]
	return ok, role, nil
}

func viewerRoles(team string, org string) thunderdome.UserTeamRoleInfo {
	roles := thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: &team}
	if org != "" {
		roles.OrganizationRole = &org
	}
	return roles
}

func viewerRequest(method string, pathName string) (*http.Request, *httptest.ResponseRecorder) {
	validate = validator.New()
	ctx := context.WithValue(context.Background(), contextKeyUserID, viewerTestUserID)
	ctx = context.WithValue(ctx, contextKeyUserType, thunderdome.RegisteredUserType)
	req := httptest.NewRequestWithContext(ctx, method, "/", nil)
	req.SetPathValue(pathName, viewerTestEntityID)

	return req, httptest.NewRecorder()
}

func TestTeamUserOnlyViewer(t *testing.T) {
	tests := []struct {
		name   string
		method string
		roles  thunderdome.UserTeamRoleInfo
		want   int
	}{
		{name: "viewer reads", method: http.MethodGet, roles: viewerRoles("VIEWER", ""), want: http.StatusOK},
		{name: "viewer cannot create", method: http.MethodPost, roles: viewerRoles("VIEWER", ""), want: http.StatusForbidden},
		{name: "viewer cannot update", method: http.MethodPut, roles: viewerRoles("VIEWER", ""), want: http.StatusForbidden},
		{name: "viewer cannot delete", method: http.MethodDelete, roles: viewerRoles("VIEWER", ""), want: http.StatusForbidden},
		{name: "member creates", method: http.MethodPost, roles: viewerRoles("MEMBER", "VIEWER"), want: http.StatusOK},
		{name: "organization admin creates", method: http.MethodPost, roles: viewerRoles("VIEWER", "ADMIN"), want: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{TeamDataSvc: &viewerTeamStub{roles: tt.roles}, Logger: otelzap.New(zap.NewNop())}
			req, rec := viewerRequest(tt.method, "teamId")

			s.teamUserOnly(func(http.ResponseWriter, *http.Request) {})(rec, req)

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}

func TestProjectViewer(t *testing.T) {
	s := &Service{
		ProjectDataSvc: &viewerProjectStub{roles: map[string]string{viewerTestEntityID: "VIEWER"}},
		Logger:         otelzap.New(zap.NewNop()),
	}
	ok := func(http.ResponseWriter, *http.Request) {}

	tests := []struct {
		name    string
		method  string
		handler http.HandlerFunc
		want    int
	}{
		{name: "reads", method: http.MethodGet, handler: s.projectUserOnly(ok), want: http.StatusOK},
		{name: "cannot create", method: http.MethodPost, handler: s.projectUserOnly(ok), want: http.StatusForbidden},
		{name: "cannot patch", method: http.MethodPatch, handler: s.projectUserOnly(ok), want: http.StatusForbidden},
		{name: "exports", method: http.MethodPost, handler: s.projectReaderOnly(ok), want: http.StatusOK},
		{name: "is no admin", method: http.MethodGet, handler: s.projectAdminOnly(ok), want: http.StatusForbidden},
		{name: "cannot add sessions to it", method: http.MethodPost, handler: func(w http.ResponseWriter, r *http.Request) {
			s.confirmProjectAccess(w, r, []string{viewerTestEntityID})
		}, want: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, rec := viewerRequest(tt.method, "projectId")

			tt.handler(rec, req)

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}

func TestConfirmSessionParticipant(t *testing.T) {
	const viewerProject, memberProject, otherProject = "viewed", "joined", "unknown"
	team := &thunderdome.SessionScope{TeamID: viewerTestEntityID}

	tests := []struct {
		name  string
		scope *thunderdome.SessionScope
		roles thunderdome.UserTeamRoleInfo
		want  error
	}{
		{name: "no viewer roles"},
		{name: "team viewer", scope: team, roles: viewerRoles("VIEWER", ""), want: thunderdome.ErrViewerReadOnly},
		{
			name:  "team viewer who owns the session",
			scope: &thunderdome.SessionScope{TeamID: viewerTestEntityID, OwnsSession: true},
			roles: viewerRoles("VIEWER", ""), want: thunderdome.ErrViewerReadOnly,
		},
		{name: "team member", scope: team, roles: viewerRoles("MEMBER", "VIEWER")},
		{name: "no role in the team", scope: team},
		{
			name:  "project viewer",
			scope: &thunderdome.SessionScope{ProjectIDs: []string{viewerProject, otherProject}},
			want:  thunderdome.ErrViewerReadOnly,
		},
		{
			name:  "member of another of its projects",
			scope: &thunderdome.SessionScope{ProjectIDs: []string{viewerProject, memberProject}},
		},
		{
			name:  "own session without a team",
			scope: &thunderdome.SessionScope{ProjectIDs: []string{viewerProject}, OwnsSession: true},
		},
		{
			name:  "team member of a session in a viewed project",
			scope: &thunderdome.SessionScope{TeamID: viewerTestEntityID, ProjectIDs: []string{viewerProject}},
			roles: viewerRoles("MEMBER", ""),
		},
		{
			name:  "project member of a viewed team's session",
			scope: &thunderdome.SessionScope{TeamID: viewerTestEntityID, ProjectIDs: []string{memberProject}},
			roles: viewerRoles("VIEWER", ""),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				TeamDataSvc:    &viewerTeamStub{scope: tt.scope, roles: tt.roles},
				ProjectDataSvc: &viewerProjectStub{roles: map[string]string{viewerProject: "VIEWER", memberProject: "MEMBER"}},
			}

			err := s.confirmSessionParticipant(context.Background(), thunderdome.SessionTypePoker,
				viewerTestEntityID, viewerTestUserID)

			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestSessionViewerCannotWrite(t *testing.T) {
	s := &Service{
		TeamDataSvc: &viewerTeamStub{
			scope: &thunderdome.SessionScope{TeamID: viewerTestEntityID},
			roles: viewerRoles("VIEWER", ""),
		},
		RetroDataSvc:      &retroAccessStub{allowed: true},
		StoryboardDataSvc: &storyboardAccessViewerStub{},
		Logger:            otelzap.New(zap.NewNop()),
	}
	ok := func(http.ResponseWriter, *http.Request) {}

	for name, route := range map[string]struct {
		handler  http.HandlerFunc
		pathName string
	}{
		"retro":      {s.retroUserOnly(ok), "retroId"},
		"storyboard": {s.storyboardUserOnly(ok), "storyboardId"},
	} {
		t.Run(name, func(t *testing.T) {
			req, rec := viewerRequest(http.MethodPost, route.pathName)

			route.handler(rec, req)

			assert.Equal(t, http.StatusForbidden, rec.Code)
		})
	}
}

type storyboardAccessViewerStub struct {
	StoryboardDataSvc
}

func (s *storyboardAccessViewerStub) CanUserAccessStoryboard(context.Context, string, string) (bool, error) {
	return true, nil
}

func TestViewerCannotLinkSessionToProject(t *testing.T) {
	// a facilitator demoted to viewer must not gain a role that lets them take part again
	s := &Service{
		TeamDataSvc: &viewerTeamStub{
			scope: &thunderdome.SessionScope{TeamID: viewerTestEntityID, OwnsSession: true},
			roles: viewerRoles("VIEWER", ""),
		},
		Logger: otelzap.New(zap.NewNop()),
	}
	req, rec := viewerRequest(http.MethodPost, "projectId")
	req.SetPathValue("gameId", viewerTestEntityID)

	s.linkProjectSession(rec, req, "gameId", thunderdome.SessionTypePoker,
		func(string, string) error { return nil },
		func(string, string) error {
			t.Fatal("the session must not be linked")
			return nil
		})

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func (s *viewerProjectStub) IsProjectArchived(context.Context, string) (bool, error) {
	return false, nil
}

func TestDisabledMemberSessionAccess(t *testing.T) {
	open := &thunderdome.SessionScope{TeamID: viewerTestEntityID, Disabled: true}
	private := &thunderdome.SessionScope{TeamID: viewerTestEntityID, Disabled: true, Private: true}

	tests := []struct {
		name   string
		scope  *thunderdome.SessionScope
		method string
		want   int
	}{
		{name: "reads a session without a join code", scope: open, method: http.MethodGet, want: http.StatusOK},
		{name: "cannot change it", scope: open, method: http.MethodPost, want: http.StatusForbidden},
		{name: "cannot read one with a join code", scope: private, method: http.MethodGet, want: http.StatusForbidden},
		{name: "cannot change one", scope: private, method: http.MethodDelete, want: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{TeamDataSvc: &viewerTeamStub{scope: tt.scope}, Logger: otelzap.New(zap.NewNop())}
			req, rec := viewerRequest(tt.method, "retroId")

			if s.confirmParticipantRequest(rec, req, thunderdome.SessionTypeRetro, viewerTestEntityID) {
				rec.WriteHeader(http.StatusOK)
			}

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}
