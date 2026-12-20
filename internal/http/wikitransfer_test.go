package http

import (
	"context"
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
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
		Config: &Config{FeatureWiki: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{
			OrganizationDataSvc: wikiOwnerOrgStub{roles: roles},
			TeamDataSvc:         wikiOwnerTeamStub{roles: roles},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{WikiDataSvc: stub},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}
