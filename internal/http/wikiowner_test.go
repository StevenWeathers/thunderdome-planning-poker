package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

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

// the whole router with projects off, which the wikis of the other owners don't need
func wikiOwnerRouter(roles wikiOwnerRoles, stub *wikiStub, config Config, subscribed bool) http.Handler {
	config.FeatureWiki = true

	return New(Service{
		Config: &config,
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{
			OrganizationDataSvc: wikiOwnerOrgStub{roles: roles, subscribed: subscribed},
			TeamDataSvc:         wikiOwnerTeamStub{roles: roles, subscribed: subscribed},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{WikiDataSvc: stub},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func wikiOwnerDo(handler http.Handler, method string, path string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if strings.HasSuffix(path, "/files") {
		req.Header.Set("Content-Type", "image/png")
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestWikiOwnerAccess(t *testing.T) {
	orgPath := "/api/organizations/" + scopeOrgID
	deptPath := orgPath + "/departments/" + scopeDeptID
	org := thunderdome.WikiScope{OrganizationID: scopeOrgID}
	dept := thunderdome.WikiScope{DepartmentID: scopeDeptID}
	team := thunderdome.WikiScope{TeamID: scopeTeamID}

	// what each may do: read, write, see the trash and delete what is in it
	type may struct{ read, write, trash, purge bool }
	nothing, reads, writes, all := may{}, may{read: true}, may{true, true, true, false}, may{true, true, true, true}

	tests := []struct {
		name  string
		path  string
		scope thunderdome.WikiScope
		roles wikiOwnerRoles
		may   may
	}{
		{"organization outsider", orgPath, org, wikiOwnerRoles{}, nothing},
		{"organization viewer", orgPath, org, wikiOwnerRoles{org: "VIEWER"}, reads},
		{"organization member", orgPath, org, wikiOwnerRoles{org: "MEMBER"}, writes},
		{"organization admin", orgPath, org, wikiOwnerRoles{org: "ADMIN"}, all},
		{"department of an organization member only", deptPath, dept, wikiOwnerRoles{org: "MEMBER"}, nothing},
		{"department viewer", deptPath, dept, wikiOwnerRoles{org: "MEMBER", department: "VIEWER"}, reads},
		{"department member", deptPath, dept, wikiOwnerRoles{org: "MEMBER", department: "MEMBER"}, writes},
		{"department admin", deptPath, dept, wikiOwnerRoles{org: "VIEWER", department: "ADMIN"}, all},
		{"department of an organization admin", deptPath, dept, wikiOwnerRoles{org: "ADMIN"}, all},
		{"team of an organization member only", "/api/teams/" + scopeTeamID, team, wikiOwnerRoles{org: "MEMBER"}, nothing},
		{"team viewer", "/api/teams/" + scopeTeamID, team, wikiOwnerRoles{team: "VIEWER"}, reads},
		{"team member", orgPath + "/teams/" + scopeTeamID, team, wikiOwnerRoles{org: "VIEWER", team: "MEMBER"}, writes},
		{"team admin", deptPath + "/teams/" + scopeTeamID, team, wikiOwnerRoles{team: "ADMIN"}, all},
		{"team of a department admin", deptPath + "/teams/" + scopeTeamID, team, wikiOwnerRoles{department: "ADMIN"}, all},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiStub{wikiID: "w1"}
			handler := wikiOwnerRouter(tt.roles, stub, Config{}, false)
			wikiPath := tt.path + "/wiki"
			check := func(allowed bool, method string, path string, body string) {
				want := http.StatusForbidden
				if allowed {
					want = http.StatusOK
				}
				rec := wikiOwnerDo(handler, method, path, body)
				assert.Equal(t, want, rec.Code, "%s %s: %s", method, path, rec.Body.String())
			}

			check(tt.may.read, http.MethodGet, wikiPath+"/pages/"+testPageID, "")
			check(tt.may.write, http.MethodPost, wikiPath+"/pages", `{"title":"Plan"}`)
			check(tt.may.trash, http.MethodGet, wikiPath+"/trash", "")
			check(tt.may.purge, http.MethodDelete, wikiPath+"/trash/"+testPageID, "")
			if tt.may.write {
				assert.Equal(t, tt.scope, stub.scope, "the wiki of the owner the path names")
				check(true, http.MethodDelete, wikiPath+"/pages/"+testPageID, "")
				assert.Equal(t, tt.may.purge, stub.admin, "only admins delete what others made")
			}
		})
	}
}

// only those who can write a wiki are told who there is to mention
func TestWikiMentionable(t *testing.T) {
	tests := []struct {
		name  string
		roles wikiOwnerRoles
		want  int
	}{
		{"outsider", wikiOwnerRoles{}, http.StatusForbidden},
		{"viewer", wikiOwnerRoles{team: "VIEWER"}, http.StatusForbidden},
		{"member", wikiOwnerRoles{team: "MEMBER"}, http.StatusOK},
		{"admin", wikiOwnerRoles{team: "ADMIN"}, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiStub{wikiID: "w1"}
			handler := wikiOwnerRouter(tt.roles, stub, Config{}, false)

			rec := wikiOwnerDo(handler, http.MethodGet, "/api/teams/"+scopeTeamID+"/wiki/mentionable", "")

			assert.Equal(t, tt.want, rec.Code, rec.Body.String())
			if tt.want == http.StatusOK {
				assert.Contains(t, rec.Body.String(), `"name":"Ada"`)
			} else {
				assert.Zero(t, stub.calls)
			}
		})
	}
}

func TestWikiOwnerImages(t *testing.T) {
	// larger than the limit on JSON requests
	large := string(pngHeader) + strings.Repeat("x", int(2*maxJSONRequestBodyBytes))
	orgPath := "/api/organizations/" + scopeOrgID
	uploads := Config{FeatureProjectImageUploads: true}
	paid := Config{FeatureProjectImageUploads: true, SubscriptionsEnabled: true}

	tests := []struct {
		name       string
		path       string
		config     Config
		subscribed bool
		wantLimit  int64
	}{
		{"self hosted", orgPath, uploads, false, thunderdome.ProjectImagesMaxTotalBytes},
		{"free organization", orgPath, paid, false, thunderdome.ProjectImagesMaxFreeBytes},
		{"subscribed organization", orgPath, paid, true, thunderdome.ProjectImagesMaxTotalBytes},
		{"subscribed department", orgPath + "/departments/" + scopeDeptID, paid, true, thunderdome.ProjectImagesMaxTotalBytes},
		{"free team", "/api/teams/" + scopeTeamID, paid, false, thunderdome.ProjectImagesMaxFreeBytes},
		{"subscribed team", "/api/teams/" + scopeTeamID, paid, true, thunderdome.ProjectImagesMaxTotalBytes},
	}
	roles := wikiOwnerRoles{org: "MEMBER", department: "MEMBER", team: "MEMBER"}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiStub{wikiID: "w1"}
			handler := wikiOwnerRouter(roles, stub, tt.config, tt.subscribed)

			rec := wikiOwnerDo(handler, http.MethodPost, tt.path+"/wiki/files", large)

			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, tt.wantLimit, stub.maxTotal)
			assert.Len(t, stub.image.Data, len(large))
		})
	}
}
