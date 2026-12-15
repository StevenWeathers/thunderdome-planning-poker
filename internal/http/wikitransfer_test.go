package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiTransferStub struct {
	*wikiStub
	targets  []*thunderdome.WikiTarget
	transfer thunderdome.WikiTransfer
	calls    int
	fail     error
}

func (s *wikiTransferStub) TransferTargets(_ context.Context, scope thunderdome.WikiScope) ([]*thunderdome.WikiTarget, error) {
	s.scope = scope
	copies := make([]*thunderdome.WikiTarget, len(s.targets))
	for i, target := range s.targets {
		found := *target
		copies[i] = &found
	}
	return copies, nil
}

func (s *wikiTransferStub) TransferPage(_ context.Context, transfer thunderdome.WikiTransfer) (string, error) {
	s.calls++
	s.transfer = transfer
	return "new-page", s.fail
}

type wikiTransferProjectStub struct {
	ProjectDataSvc
	role string
}

func (s wikiTransferProjectStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return s.role != "", s.role, nil
}

const (
	transferProject = "0f9c3b0e-6a5f-4c52-9d83-6b2f7d1a4e01"
	transferTeam    = "0f9c3b0e-6a5f-4c52-9d83-6b2f7d1a4e02"
	transferDept    = "0f9c3b0e-6a5f-4c52-9d83-6b2f7d1a4e03"
	transferOrg     = "0f9c3b0e-6a5f-4c52-9d83-6b2f7d1a4e04"
)

func transferTargets() []*thunderdome.WikiTarget {
	return []*thunderdome.WikiTarget{
		{Kind: "team", ID: transferTeam, Name: "Team", DepartmentID: transferDept, OrganizationID: transferOrg},
		{Kind: "department", ID: transferDept, Name: "Department", DepartmentID: transferDept, OrganizationID: transferOrg},
		{Kind: "organization", ID: transferOrg, Name: "Organization", OrganizationID: transferOrg},
		{Kind: "project", ID: transferProject, Name: "Project", DepartmentID: transferDept, OrganizationID: transferOrg},
	}
}

func transferService(stub *wikiTransferStub, roles wikiOwnerRoles, projectRole string) *Service {
	s := wikiService(stub.wikiStub)
	s.WikiDataSvc = stub
	s.Config.FeatureProject = true
	s.OrganizationDataSvc = wikiOwnerOrgStub{roles: roles}
	s.TeamDataSvc = wikiOwnerTeamStub{roles: roles}
	s.ProjectDataSvc = wikiTransferProjectStub{role: projectRole}

	return s
}

func TestWikiTransferTargets(t *testing.T) {
	path := map[string]string{"projectId": testProjectID}
	kinds := func(body string) []string {
		var found []string
		for _, kind := range []string{`"kind":"team"`, `"kind":"department"`, `"kind":"organization"`, `"kind":"project"`} {
			if strings.Contains(body, kind) {
				found = append(found, strings.Trim(strings.Split(kind, ":")[1], `"`))
			}
		}
		return found
	}

	t.Run("only the wikis the person can write are offered, each with where it is", func(t *testing.T) {
		stub := &wikiTransferStub{wikiStub: &wikiStub{}, targets: transferTargets()}
		// a department viewer can read the department's wiki, which makes it no place to put a page
		s := transferService(stub, wikiOwnerRoles{org: "MEMBER", department: "VIEWER", team: "MEMBER"}, "MEMBER")

		rec := serveProject(s.handleGetWikiTransferTargets("projectId"), http.MethodGet, "", "REGISTERED", "MEMBER", path)

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, []string{"team", "organization", "project"}, kinds(rec.Body.String()))
		assert.Equal(t, thunderdome.WikiScope{ProjectID: testProjectID}, stub.scope)
		body := rec.Body.String()
		assert.Contains(t, body, `"apiPrefix":"/api/teams/`+transferTeam+`"`)
		assert.Contains(t, body, `"wikiPath":"/organization/`+transferOrg+`/department/`+transferDept+`/team/`+transferTeam+`/wiki"`)
		assert.Contains(t, body, `"apiPrefix":"/api/organizations/`+transferOrg+`"`)
		assert.Contains(t, body, `"wikiPath":"/organization/`+transferOrg+`/wiki"`)
		assert.Contains(t, body, `"wikiPath":"/projects/`+transferProject+`/wiki"`)
	})

	t.Run("a department's wiki is under its organization in the API", func(t *testing.T) {
		stub := &wikiTransferStub{wikiStub: &wikiStub{}, targets: transferTargets()}
		s := transferService(stub, wikiOwnerRoles{org: "MEMBER", department: "MEMBER", team: "MEMBER"}, "MEMBER")

		rec := serveProject(s.handleGetWikiTransferTargets("projectId"), http.MethodGet, "", "REGISTERED", "MEMBER", path)

		assert.Contains(t, rec.Body.String(),
			`"apiPrefix":"/api/organizations/`+transferOrg+`/departments/`+transferDept+`"`)
	})

	t.Run("a global admin may write them all, and a person outside the owners none", func(t *testing.T) {
		stub := &wikiTransferStub{wikiStub: &wikiStub{}, targets: transferTargets()}
		s := transferService(stub, wikiOwnerRoles{}, "")
		rec := serveProject(s.handleGetWikiTransferTargets("projectId"), http.MethodGet, "", "ADMIN", "", path)
		assert.Len(t, kinds(rec.Body.String()), 4)

		rec = serveProject(s.handleGetWikiTransferTargets("projectId"), http.MethodGet, "", "REGISTERED", "MEMBER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, kinds(rec.Body.String()))
	})

	t.Run("projects are left out where the feature is off", func(t *testing.T) {
		stub := &wikiTransferStub{wikiStub: &wikiStub{}, targets: transferTargets()}
		s := transferService(stub, wikiOwnerRoles{org: "MEMBER", department: "MEMBER", team: "MEMBER"}, "MEMBER")
		s.Config.FeatureProject = false

		rec := serveProject(s.handleGetWikiTransferTargets("projectId"), http.MethodGet, "", "REGISTERED", "MEMBER", path)

		assert.NotContains(t, rec.Body.String(), `"kind":"project"`)
	})

	t.Run("viewers have none", func(t *testing.T) {
		stub := &wikiTransferStub{wikiStub: &wikiStub{}, targets: transferTargets()}
		s := transferService(stub, wikiOwnerRoles{org: "MEMBER", department: "MEMBER", team: "MEMBER"}, "MEMBER")

		rec := serveProject(s.handleGetWikiTransferTargets("projectId"), http.MethodGet, "", "REGISTERED", "VIEWER", path)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, kinds(rec.Body.String()))
	})
}

func TestWikiPageTransfer(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	member := wikiOwnerRoles{org: "MEMBER", department: "MEMBER", team: "MEMBER"}

	tests := []struct {
		name        string
		body        string
		roles       wikiOwnerRoles
		userType    string
		projectRole string
		fail        error
		wantStatus  int
		wantBody    string
		wantCalls   int
		check       func(*testing.T, thunderdome.WikiTransfer)
	}{
		{
			name: "clones a page to the team", wantStatus: http.StatusOK, wantCalls: 1, wantBody: `"id":"new-page"`,
			body: `{"kind":"team","id":"` + transferTeam + `","includeChildren":true}`, roles: member, projectRole: "MEMBER",
			check: func(t *testing.T, got thunderdome.WikiTransfer) {
				assert.Equal(t, thunderdome.WikiScope{TeamID: transferTeam}, got.DestScope)
				assert.Equal(t, "w1", got.DestWikiID)
				assert.Equal(t, testPageID, got.PageID)
				assert.Equal(t, testUserID, got.UserID)
				assert.True(t, got.IncludeChildren)
				assert.False(t, got.Move)
				assert.False(t, got.Admin)
				assert.Equal(t, "/api/teams/"+transferTeam+"/wiki", got.FilesAddress)
				assert.Equal(t, "/organization/"+transferOrg+"/department/"+transferDept+"/team/"+transferTeam+"/wiki",
					got.PagesAddress)
				assert.Equal(t, int64(thunderdome.ProjectImagesMaxTotalBytes), got.MaxImagesBytes)
			},
		},
		{
			name: "moves it under one of the organization's pages, as the admin it is", wantStatus: http.StatusOK,
			wantCalls: 1, userType: "ADMIN",
			body: `{"kind":"organization","id":"` + transferOrg + `","move":true,"parentId":"` + testPageID + `","title":"Moved"}`,
			check: func(t *testing.T, got thunderdome.WikiTransfer) {
				assert.True(t, got.Move)
				assert.True(t, got.Admin)
				assert.Equal(t, "Moved", got.Title)
				require.NotNil(t, got.ParentID)
				assert.Equal(t, testPageID, *got.ParentID)
				assert.Equal(t, thunderdome.WikiScope{OrganizationID: transferOrg}, got.DestScope)
				assert.Equal(t, "/api/organizations/"+transferOrg+"/wiki", got.FilesAddress)
				assert.True(t, got.AttachmentsAllowed)
			},
		},
		{
			name: "a wiki the person can't write is no place, which is not told from one that isn't there",
			body: `{"kind":"department","id":"` + transferDept + `"}`, roles: wikiOwnerRoles{org: "MEMBER", department: "VIEWER", team: "MEMBER"},
			projectRole: "MEMBER", wantStatus: http.StatusForbidden, wantBody: "WIKI_TRANSFER_INVALID",
		},
		{
			name: "a wiki that isn't above or below it", body: `{"kind":"team","id":"` + testEntityID + `"}`,
			roles: member, projectRole: "MEMBER", wantStatus: http.StatusForbidden, wantBody: "WIKI_TRANSFER_INVALID",
		},
		{
			name: "viewers don't send pages", body: `{"kind":"team","id":"` + transferTeam + `"}`, roles: member,
			projectRole: "VIEWER", wantStatus: http.StatusForbidden,
		},
		{
			name: "it has to be one of the four", body: `{"kind":"wiki","id":"` + transferTeam + `"}`,
			roles: member, projectRole: "MEMBER", wantStatus: http.StatusBadRequest,
		},
		{
			name: "it has to be an ID", body: `{"kind":"team","id":"team"}`, roles: member, projectRole: "MEMBER",
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "the parent is an ID", body: `{"kind":"team","id":"` + transferTeam + `","parentId":"top"}`,
			roles: member, projectRole: "MEMBER", wantStatus: http.StatusBadRequest,
		},
		{
			name: "pages that others made are an admin's to move", fail: thunderdome.ErrWikiPageForbidden,
			body: `{"kind":"team","id":"` + transferTeam + `","move":true}`, roles: member, projectRole: "MEMBER",
			wantStatus: http.StatusForbidden, wantBody: "WIKI_PAGE_FORBIDDEN", wantCalls: 1,
		},
		{
			name: "the other wiki is full", fail: thunderdome.ErrWikiFull, body: `{"kind":"team","id":"` + transferTeam + `"}`,
			roles: member, projectRole: "MEMBER", wantStatus: http.StatusConflict, wantBody: "WIKI_FULL", wantCalls: 1,
		},
		{
			name: "the other wiki has no room for the images", fail: thunderdome.ErrImageQuotaReached,
			body: `{"kind":"team","id":"` + transferTeam + `"}`, roles: member, projectRole: "MEMBER",
			wantStatus: http.StatusConflict, wantBody: thunderdome.ErrImageQuotaReached.Error(), wantCalls: 1,
		},
		{
			name: "the other wiki takes no files", fail: thunderdome.ErrAttachmentsUnavailable,
			body: `{"kind":"team","id":"` + transferTeam + `"}`, roles: member, projectRole: "MEMBER",
			wantStatus: http.StatusConflict, wantBody: thunderdome.ErrAttachmentsUnavailable.Error(), wantCalls: 1,
		},
		{
			name: "the page changed while it was copied", fail: thunderdome.ErrWikiPageChanged,
			body: `{"kind":"team","id":"` + transferTeam + `"}`, roles: member, projectRole: "MEMBER",
			wantStatus: http.StatusConflict, wantBody: "WIKI_PAGE_CHANGED", wantCalls: 1,
		},
		{
			name: "the parent isn't in the other wiki", fail: thunderdome.ErrWikiParentInvalid,
			body: `{"kind":"team","id":"` + transferTeam + `"}`, roles: member, projectRole: "MEMBER",
			wantStatus: http.StatusBadRequest, wantBody: "WIKI_PARENT_INVALID", wantCalls: 1,
		},
		{
			name: "the page isn't there", fail: thunderdome.ErrWikiPageNotFound,
			body: `{"kind":"team","id":"` + transferTeam + `"}`, roles: member, projectRole: "MEMBER",
			wantStatus: http.StatusNotFound, wantCalls: 1,
		},
		{
			name: "an unknown failure is no one's to read", fail: errors.New("disk on fire"),
			body: `{"kind":"team","id":"` + transferTeam + `"}`, roles: member, projectRole: "MEMBER",
			wantStatus: http.StatusInternalServerError, wantCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiTransferStub{wikiStub: &wikiStub{wikiID: "w1"}, targets: transferTargets(), fail: tt.fail}
			s := transferService(stub, tt.roles, tt.projectRole)
			userType := "REGISTERED"
			if tt.userType != "" {
				userType = tt.userType
			}
			s.Config.FeatureProjectAttachments = true
			s.Logger = otelzap.New(zap.NewNop())

			role := tt.projectRole
			rec := serveProject(s.handleWikiPageTransfer("projectId"), http.MethodPost, tt.body, userType, role, path)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			assert.Equal(t, tt.wantCalls, stub.calls)
			if tt.check != nil {
				tt.check(t, stub.transfer)
			}
			if tt.wantStatus == http.StatusInternalServerError {
				assert.NotContains(t, rec.Body.String(), "disk on fire")
			}
		})
	}
}

// the routes of every owner's wiki, which hold the sender to the access its own wiki asks
func TestWikiTransferRoutes(t *testing.T) {
	orgPath := "/api/organizations/" + scopeOrgID
	deptPath := orgPath + "/departments/" + scopeDeptID
	teamPath := "/api/teams/" + scopeTeamID
	paths := map[string]thunderdome.WikiScope{
		orgPath:                            {OrganizationID: scopeOrgID},
		deptPath:                           {DepartmentID: scopeDeptID},
		teamPath:                           {TeamID: scopeTeamID},
		orgPath + "/teams/" + scopeTeamID:  {TeamID: scopeTeamID},
		deptPath + "/teams/" + scopeTeamID: {TeamID: scopeTeamID},
		"/api/projects/" + transferProject: {ProjectID: transferProject},
	}
	body := `{"kind":"organization","id":"` + transferOrg + `"}`

	for path, scope := range paths {
		if scope.ProjectID != "" {
			continue // the project routes need the projects' own stubs
		}
		t.Run(path, func(t *testing.T) {
			roles := wikiOwnerRoles{org: "MEMBER", department: "MEMBER", team: "MEMBER"}
			stub := &wikiTransferStub{wikiStub: &wikiStub{wikiID: "w1"}, targets: transferTargets()}
			router := wikiTransferRouter(roles, stub)

			rec := wikiOwnerDo(router, http.MethodGet, path+"/wiki/transfer-targets", "")
			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, scope, stub.scope)
			assert.Contains(t, rec.Body.String(), `"kind":"organization"`)

			rec = wikiOwnerDo(router, http.MethodPost, path+"/wiki/pages/"+testPageID+"/transfer", body)
			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, 1, stub.calls)
			assert.Equal(t, thunderdome.WikiScope{OrganizationID: transferOrg}, stub.transfer.DestScope)
		})
	}

	t.Run("a viewer reads but sends nothing", func(t *testing.T) {
		stub := &wikiTransferStub{wikiStub: &wikiStub{wikiID: "w1"}, targets: transferTargets()}
		router := wikiTransferRouter(wikiOwnerRoles{org: "MEMBER", department: "VIEWER"}, stub)

		rec := wikiOwnerDo(router, http.MethodGet, deptPath+"/wiki/transfer-targets", "")
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.NotContains(t, rec.Body.String(), `"kind"`)
		rec = wikiOwnerDo(router, http.MethodPost, deptPath+"/wiki/pages/"+testPageID+"/transfer", body)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Zero(t, stub.calls)
	})

	t.Run("someone outside the owner reads nothing", func(t *testing.T) {
		stub := &wikiTransferStub{wikiStub: &wikiStub{wikiID: "w1"}, targets: transferTargets()}
		router := wikiTransferRouter(wikiOwnerRoles{}, stub)

		rec := wikiOwnerDo(router, http.MethodGet, orgPath+"/wiki/transfer-targets", "")
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Zero(t, stub.scope)
	})
}

// the whole router with projects off, as wikiOwnerRouter has it, around a stub that sends pages
func wikiTransferRouter(roles wikiOwnerRoles, stub *wikiTransferStub) http.Handler {
	return New(Service{
		Config:              &Config{FeatureWiki: true},
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         routeAuthStub{},
		AlertDataSvc:        routeAlertStub{},
		PokerDataSvc:        routePokerStub{},
		RetroDataSvc:        routeRetroStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
		OrganizationDataSvc: wikiOwnerOrgStub{roles: roles},
		TeamDataSvc:         wikiOwnerTeamStub{roles: roles},
		WikiDataSvc:         stub,
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}
