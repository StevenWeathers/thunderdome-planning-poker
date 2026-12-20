package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type archiveStub struct {
	projectStub
	owner    thunderdome.ProjectOwnerFilter
	archived string
	restored string
	by       string
	includes bool
}

func (a *archiveStub) ArchiveProject(_ context.Context, owner thunderdome.ProjectOwnerFilter, id string, by string) error {
	a.owner, a.archived, a.by = owner, id, by
	return a.err
}

func (a *archiveStub) RestoreProject(_ context.Context, owner thunderdome.ProjectOwnerFilter, id string) error {
	a.owner, a.restored = owner, id
	return a.err
}

func (a *archiveStub) GetProjectsByTeam(_ context.Context, _ string, _ string, _ int, _ int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error) {
	a.includes = opts.IncludeArchived
	return []*thunderdome.Project{}, 0, nil
}

func TestProjectArchiveHandlers(t *testing.T) {
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		path    map[string]string
		owner   thunderdome.ProjectOwnerFilter
		restore bool
	}{
		{"a project", (*Service).handleProjectArchive, map[string]string{"projectId": testProjectID}, thunderdome.ProjectOwnerFilter{}, false},
		{"restoring a project", (*Service).handleProjectRestore, map[string]string{"projectId": testProjectID}, thunderdome.ProjectOwnerFilter{}, true},
		{"an organization's", (*Service).handleOrganizationProjectArchive, map[string]string{"orgId": testEntityID, "projectId": testProjectID}, thunderdome.ProjectOwnerFilter{OrganizationID: testEntityID}, false},
		{"a department's", (*Service).handleDepartmentProjectArchive, map[string]string{"departmentId": testEntityID, "projectId": testProjectID}, thunderdome.ProjectOwnerFilter{DepartmentID: testEntityID}, false},
		{"a team's", (*Service).handleTeamProjectArchive, map[string]string{"teamId": testEntityID, "projectId": testProjectID}, thunderdome.ProjectOwnerFilter{TeamID: testEntityID}, false},
		{"restoring a team's", (*Service).handleTeamProjectRestore, map[string]string{"teamId": testEntityID, "projectId": testProjectID}, thunderdome.ProjectOwnerFilter{TeamID: testEntityID}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &archiveStub{}
			svc := projectService(nil)
			svc.ProjectDataSvc = stub
			rec := serveProject(tt.handler(svc), http.MethodPut, "", "REGISTERED", "ADMIN", tt.path)
			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, tt.owner, stub.owner)
			if tt.restore {
				assert.Equal(t, testProjectID, stub.restored)
				assert.Empty(t, stub.archived)
			} else {
				assert.Equal(t, testProjectID, stub.archived)
				assert.Equal(t, testUserID, stub.by)
			}
		})
	}

	t.Run("a project the owner doesn't have is not found", func(t *testing.T) {
		stub := &archiveStub{}
		stub.err = thunderdome.ErrProjectNotFound
		svc := projectService(nil)
		svc.ProjectDataSvc = stub
		rec := serveProject(svc.handleTeamProjectArchive(), http.MethodPut, "", "REGISTERED", "ADMIN",
			map[string]string{"teamId": testEntityID, "projectId": testProjectID})
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("a bad ID is rejected", func(t *testing.T) {
		svc := projectService(nil)
		svc.ProjectDataSvc = &archiveStub{}
		rec := serveProject(svc.handleProjectArchive(), http.MethodPut, "", "REGISTERED", "ADMIN",
			map[string]string{"projectId": "nope"})
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestProjectListArchivedQuery(t *testing.T) {
	for query, want := range map[string]bool{"": false, "?archived=true": true, "?archived=false": false} {
		stub := &archiveStub{}
		svc := projectService(nil)
		svc.ProjectDataSvc = stub
		req := httptest.NewRequest(http.MethodGet, "/"+query, nil)
		req.SetPathValue("teamId", testEntityID)
		ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
		svc.handleGetTeamProjects().ServeHTTP(httptest.NewRecorder(), req.WithContext(ctx))
		assert.Equal(t, want, stub.includes, query)
	}
}

type archivedMiddlewareStub struct {
	ProjectDataSvc
	archived bool
}

func (a archivedMiddlewareStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return true, "ADMIN", nil
}

func (a archivedMiddlewareStub) IsProjectArchived(context.Context, string) (bool, error) {
	return a.archived, nil
}

func TestArchivedProjectIsReadOnly(t *testing.T) {
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

	tests := []struct {
		name     string
		method   string
		archived bool
		admin    bool
		anyState bool
		want     int
	}{
		{"an active project takes changes", http.MethodPost, false, false, false, http.StatusOK},
		{"an archived project can be read", http.MethodGet, true, false, false, http.StatusOK},
		{"an archived project refuses changes", http.MethodPost, true, false, false, http.StatusConflict},
		{"an archived project refuses admin changes", http.MethodPut, true, true, false, http.StatusConflict},
		{"restoring is still allowed", http.MethodDelete, true, true, true, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &Service{Guard: &access.Guard{Projects: archivedMiddlewareStub{archived: tt.archived}, Logger: otelzap.New(zap.NewNop())}}
			h := svc.Guard.ProjectUserOnly(ok)
			if tt.admin {
				h = svc.Guard.ProjectAdminOnly(ok)
			}
			if tt.anyState {
				h = svc.Guard.ProjectAdminOnlyAnyState(ok)
			}
			req := httptest.NewRequest(tt.method, "/", nil)
			req.SetPathValue("projectId", testProjectID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserType, thunderdome.RegisteredUserType)
			ctx = context.WithValue(ctx, web.ContextKeyUserID, testUserID)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req.WithContext(ctx))
			assert.Equal(t, tt.want, rec.Code, rec.Body.String())
		})
	}
}
