package projectapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/orgapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	testProjectID = "6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11"
	testEntityID  = "2c5a083a-2ec3-4b0f-9c5b-0e2c4a5d7f90"
	testUserID    = "9b1f6a77-9e5b-4c5e-8d2d-6a0e4f7b2c11"
)

type projectStub struct {
	ProjectDataSvc
	err     error
	scope   thunderdome.ProjectScope
	invite  thunderdome.ProjectUserInvite
	users   []*thunderdome.ProjectUser
	created *thunderdome.Project
	added   []string
	invited []string
	linked  []string
	public  bool
	removed string
	direct  bool
	query   string
	viewer  string
	teams   []*thunderdome.ProjectTeam
	renewed bool
}

func (p *projectStub) CreateProject(_ context.Context, project *thunderdome.Project) error {
	p.created = project
	return p.err
}

func (p *projectStub) UpdateTeamProject(context.Context, *thunderdome.Project) error { return p.err }

func (p *projectStub) DeleteTeamProject(context.Context, string, string) error { return p.err }

func (p *projectStub) GetProjectsByTeam(_ context.Context, _ string, viewerID string, _ int, _ int, _ thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error) {
	p.viewer = viewerID
	return []*thunderdome.Project{}, 12, p.err
}

func (p *projectStub) GetProjectScope(context.Context, string) (*thunderdome.ProjectScope, error) {
	return &p.scope, nil
}

func (p *projectStub) GetProjectByID(context.Context, string) (*thunderdome.Project, error) {
	return &thunderdome.Project{ID: testProjectID, Name: "Apollo", IsPublic: p.public}, nil
}

func (p *projectStub) UpdateOrganizationProject(_ context.Context, project *thunderdome.Project) error {
	p.created = project
	return nil
}

func (p *projectStub) ProjectRemoveUser(_ context.Context, projectID string, userID string) error {
	p.removed = projectID + " " + userID
	return p.err
}

func (p *projectStub) GetProjectContext(context.Context, string, string) (*thunderdome.ProjectContext, error) {
	return &thunderdome.ProjectContext{
		IsDirectMember: p.direct,
		Organization:   &thunderdome.ProjectOwner{ID: testEntityID},
	}, nil
}

func (p *projectStub) GetProjectUsers(context.Context, string, int, int) ([]*thunderdome.ProjectUser, int, error) {
	return p.users, len(p.users), nil
}

func (p *projectStub) ProjectAddUser(_ context.Context, _ string, userID string, role string) error {
	p.added = append(p.added, userID+" "+role)
	return nil
}

func (p *projectStub) ProjectRefuseDisabled(context.Context, string, string, string) error {
	return nil
}

func (p *projectStub) ProjectInviteUser(_ context.Context, _ string, email string, _ string) (string, error) {
	p.invited = append(p.invited, email)
	return testEntityID, nil
}

func (p *projectStub) ProjectUserGetInviteByID(context.Context, string) (thunderdome.ProjectUserInvite, error) {
	return p.invite, nil
}

func (p *projectStub) ProjectDeleteUserInvite(context.Context, string, string) error { return nil }

func (p *projectStub) AssociatePoker(_ context.Context, projectID string, pokerID string) error {
	p.linked = append(p.linked, projectID+" "+pokerID)
	return nil
}

type projectPokerStub struct {
	PokerDataSvc
	facilitatorErr error
}

func (p projectPokerStub) ConfirmFacilitator(string, string) error { return p.facilitatorErr }

type projectUserStub struct {
	UserDataSvc
	email string
}

func (u projectUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: testUserID, Email: u.email}, nil
}

func (u projectUserStub) GetUserByEmail(_ context.Context, email string) (*thunderdome.User, error) {
	if email != u.email {
		return nil, sql.ErrNoRows
	}

	return &thunderdome.User{ID: testUserID, Email: u.email}, nil
}

type projectOrgStub struct {
	OrganizationDataSvc
	member bool
}

func (o projectOrgStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	if !o.member {
		return "", sql.ErrNoRows
	}

	return thunderdome.EntityMemberUserType, nil
}

type projectEmailStub struct{ Email }

func (projectEmailStub) SendProjectInvite(string, string, string) error { return nil }

func (projectEmailStub) SendProjectAdded(string, string, string) error { return nil }

type failingProjectEmailStub struct{ Email }

func (failingProjectEmailStub) SendProjectInvite(string, string, string) error {
	return errors.New("refused")
}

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

func projectService(projects *projectStub) *Service {
	logger := otelzap.New(zap.NewNop())
	orgs := &orgapi.Service{Config: &orgapi.Config{}, InviteCodeDataSvc: &inviteCodeStub{}, Logger: logger}

	return &Service{Config: &Config{}, Guard: &access.Guard{Logger: logger}, ProjectDataSvc: projects, Logger: logger,
		OrgAPI: func() *orgapi.Service { return orgs }, DisconnectFormerTeamMembers: func(context.Context) {}}
}

func TestScopedProjectHandlers(t *testing.T) {
	path := map[string]string{"teamId": testEntityID, "projectId": testProjectID}
	valid := `{"projectKey":" abc ","name":" Apollo "}`

	tests := []struct {
		name       string
		handler    func(*Service) http.HandlerFunc
		body       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"create normalizes the key", (*Service).handleTeamProjectCreate, valid, nil, http.StatusOK, `"projectKey":"ABC"`},
		{"create rejects a bad key", (*Service).handleTeamProjectCreate, `{"projectKey":"a-b","name":"n"}`, nil, http.StatusBadRequest, "PROJECT_KEY_INVALID"},
		{"create rejects a blank name", (*Service).handleTeamProjectCreate, `{"projectKey":"ABC","name":"  "}`, nil, http.StatusBadRequest, ""},
		{"create reports a used key", (*Service).handleTeamProjectCreate, valid, thunderdome.ErrProjectKeyExists, http.StatusConflict, "PROJECT_KEY_EXISTS"},
		{"update of a missing project", (*Service).handleTeamProjectUpdate, valid, thunderdome.ErrProjectNotFound, http.StatusNotFound, "PROJECT_NOT_FOUND"},
		{"delete of a missing project", (*Service).handleTeamProjectDelete, "", thunderdome.ErrProjectNotFound, http.StatusNotFound, "PROJECT_NOT_FOUND"},
		{"list includes the count", (*Service).handleGetTeamProjects, "", nil, http.StatusOK, `"count":12`},
		{"update with another key", (*Service).handleTeamProjectUpdate, valid, thunderdome.ErrProjectKeyImmutable, http.StatusBadRequest, "PROJECT_KEY_IMMUTABLE"},
		{"update may leave the key out", (*Service).handleTeamProjectUpdate, `{"name":"Apollo"}`, nil, http.StatusOK, ""},
		{"create may start with features off", (*Service).handleTeamProjectCreate, `{"projectKey":"ABC","name":"n","disabledFeatures":["timeline","sprints"]}`, nil, http.StatusOK, "\"projectKey\":\"ABC\""},
		{"create rejects an unknown feature", (*Service).handleTeamProjectCreate, `{"projectKey":"ABC","name":"n","disabledFeatures":["nope"]}`, nil, http.StatusBadRequest, "PROJECT_FEATURE_INVALID"},
		{"create needs a key", (*Service).handleTeamProjectCreate, `{"name":"Apollo"}`, nil, http.StatusBadRequest, "PROJECT_KEY_INVALID"},
		{"unexpected errors stay internal", (*Service).handleGetTeamProjects, "", errors.New("boom"), http.StatusInternalServerError, "Internal error."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := projectService(&projectStub{err: tt.err})

			rec := serveProject(tt.handler(s), http.MethodPost, tt.body, "REGISTERED", "ADMIN", path)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func TestProjectCanUse(t *testing.T) {
	scope := &thunderdome.ProjectScope{TeamID: "team", OrganizationID: "org"}

	assert.True(t, projectCanUse(scope, true, "other", "other"))
	assert.True(t, projectCanUse(scope, false, "", "team"))
	assert.True(t, projectCanUse(scope, false, "org", ""))
	assert.False(t, projectCanUse(scope, false, "org", "another team"))
	assert.False(t, projectCanUse(scope, false, "another org", ""))
	assert.False(t, projectCanUse(&thunderdome.ProjectScope{}, false, "", ""))
}

func TestHandleLinkProjectPokerGame(t *testing.T) {
	tests := []struct {
		name           string
		userType       string
		facilitatorErr error
		wantStatus     int
		wantLinked     int
	}{
		{"facilitator", "REGISTERED", nil, http.StatusOK, 1},
		{"not a facilitator", "REGISTERED", errors.New("no"), http.StatusForbidden, 0},
		{"global admin", thunderdome.AdminUserType, errors.New("no"), http.StatusOK, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projects := &projectStub{}
			s := projectService(projects)
			s.PokerDataSvc = projectPokerStub{facilitatorErr: tt.facilitatorErr}
			s.Guard.Teams = &viewerTeamStub{}

			rec := serveProject(s.handleLinkProjectPokerGame(), http.MethodPost, "", tt.userType, "MEMBER",
				map[string]string{"projectId": testProjectID, "gameId": testEntityID})

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Len(t, projects.linked, tt.wantLinked)
		})
	}
}

func TestHandleGetProjectUsersHidesEmailsFromMembers(t *testing.T) {
	for role, wantEmail := range map[string]bool{"ADMIN": true, "MEMBER": false} {
		t.Run(role, func(t *testing.T) {
			s := projectService(&projectStub{users: []*thunderdome.ProjectUser{{Email: "secret@thunderdome.dev"}}})

			rec := serveProject(s.handleGetProjectUsers(), http.MethodGet, "", "REGISTERED", role,
				map[string]string{"projectId": testProjectID})

			assert.Equal(t, wantEmail, strings.Contains(rec.Body.String(), "secret@thunderdome.dev"))
		})
	}
}

func TestHandleProjectInviteUser(t *testing.T) {
	const email = "person@thunderdome.dev"

	tests := []struct {
		name        string
		ldap        bool
		orgMember   bool
		wantAdded   int
		wantInvited int
	}{
		{"adds an organization user right away", false, true, 1, 0},
		{"invites an account outside the organization", false, false, 0, 1},
		{"invites a directory user from outside the organization", true, false, 0, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projects := &projectStub{scope: thunderdome.ProjectScope{OrganizationID: testEntityID}}
			s := projectService(projects)
			s.OrgAPI().Config.LdapEnabled = tt.ldap
			s.UserDataSvc = projectUserStub{email: email}
			s.OrganizationDataSvc = projectOrgStub{member: tt.orgMember}
			s.Email = projectEmailStub{}

			rec := serveProject(s.handleProjectInviteUser(), http.MethodPost,
				`{"email":"`+email+`","role":"MEMBER"}`, "REGISTERED", "ADMIN",
				map[string]string{"projectId": testProjectID})

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Len(t, projects.added, tt.wantAdded)
			assert.Len(t, projects.invited, tt.wantInvited)
		})
	}
}

func TestHandleProjectAddUserRequiresOwnerMembership(t *testing.T) {
	for member, wantStatus := range map[bool]int{true: http.StatusOK, false: http.StatusForbidden} {
		projects := &projectStub{scope: thunderdome.ProjectScope{OrganizationID: testEntityID}}
		s := projectService(projects)
		s.OrganizationDataSvc = projectOrgStub{member: member}
		s.UserDataSvc = projectUserStub{email: "person@thunderdome.dev"}
		s.Email = projectEmailStub{}

		rec := serveProject(s.handleProjectAddUser(), http.MethodPost,
			`{"user_id":"`+testUserID+`","role":"MEMBER"}`, "REGISTERED", "ADMIN",
			map[string]string{"projectId": testProjectID})

		assert.Equal(t, wantStatus, rec.Code)
	}
}

func TestHandleUserProjectInvite(t *testing.T) {
	invite := thunderdome.ProjectUserInvite{
		InviteID: testEntityID, ProjectID: testProjectID, Email: "person@thunderdome.dev", Role: "ADMIN",
	}

	tests := []struct {
		name       string
		email      string
		wantStatus int
		wantAdded  []string
	}{
		{"adds the invited user", "person@thunderdome.dev", http.StatusOK, []string{testUserID + " ADMIN"}},
		{"rejects someone else", "other@thunderdome.dev", http.StatusBadRequest, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projects := &projectStub{invite: invite}
			s := projectService(projects)
			s.UserDataSvc = projectUserStub{email: tt.email}

			rec := serveProject(s.handleUserProjectInvite(), http.MethodPost, "", "REGISTERED", "",
				map[string]string{"userId": testUserID, "inviteId": testEntityID})

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantAdded, projects.added)
		})
	}
}

func (p *projectStub) GetProjectTeams(context.Context, string, string) ([]*thunderdome.ProjectTeam, error) {
	return p.teams, nil
}

func TestProjectSessionScope(t *testing.T) {
	const ownTeam, otherTeam = "mine", "theirs"

	tests := []struct {
		name       string
		query      string
		userType   string
		wantStatus int
		wantTeam   string
	}{
		{"no team picked", "", "REGISTERED", http.StatusOK, ""},
		{"a team the user belongs to", ownTeam, "REGISTERED", http.StatusOK, ownTeam},
		{"a team the user doesn't belong to", otherTeam, "REGISTERED", http.StatusForbidden, ""},
		{"a team not on the project", "elsewhere", thunderdome.AdminUserType, http.StatusForbidden, ""},
		{"global admin", otherTeam, thunderdome.AdminUserType, http.StatusOK, otherTeam},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := projectService(&projectStub{
				scope: thunderdome.ProjectScope{OrganizationID: testEntityID},
				teams: []*thunderdome.ProjectTeam{{ID: ownTeam, CanUse: true}, {ID: otherTeam}},
			})
			gotTeam := ""
			handler := func(w http.ResponseWriter, r *http.Request) {
				r.URL.RawQuery = "teamId=" + tt.query
				if scope, _, ok := s.projectSessionScope(w, r); ok {
					gotTeam = scope.TeamID
				}
			}

			rec := serveProject(handler, http.MethodPost, "", tt.userType, "MEMBER",
				map[string]string{"projectId": testProjectID})

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantTeam, gotTeam)
		})
	}
}

func TestProjectVisibility(t *testing.T) {
	path := map[string]string{"teamId": testEntityID}

	t.Run("lists are limited to what the user can open", func(t *testing.T) {
		for userType, viewer := range map[string]string{"REGISTERED": testUserID, thunderdome.AdminUserType: ""} {
			projects := &projectStub{}
			s := projectService(projects)

			serveProject(s.handleGetTeamProjects(), http.MethodGet, "", userType, "", path)

			assert.Equal(t, viewer, projects.viewer, userType)
		}
	})

	t.Run("projects are private unless said otherwise", func(t *testing.T) {
		for body, public := range map[string]bool{
			`{"projectKey":"ABC","name":"n"}`:                 false,
			`{"projectKey":"ABC","name":"n","isPublic":true}`: true,
		} {
			projects := &projectStub{}
			s := projectService(projects)

			serveProject(s.handleTeamProjectCreate(), http.MethodPost, body, "REGISTERED", "", path)

			assert.Equal(t, public, projects.created.IsPublic, body)
		}
	})
}

func (p *projectStub) GetLinkableSessions(_ context.Context, kind thunderdome.ProjectSessionKind, _ string, userID string, search string, limit int, offset int) ([]*thunderdome.ProjectSession, int, error) {
	p.query = fmt.Sprintf("%s %s %q %d %d", kind, userID, search, limit, offset)

	return []*thunderdome.ProjectSession{{ID: testEntityID, Name: "Sprint"}}, 41, nil
}

func TestHandleGetLinkableProjectSessions(t *testing.T) {
	projects := &projectStub{}
	s := projectService(projects)
	handler := func(w http.ResponseWriter, r *http.Request) {
		r.URL.RawQuery = "search=+spr+&limit=20&offset=40"
		s.handleGetLinkableProjectRetros()(w, r)
	}

	// even a global admin is only offered what they facilitate
	rec := serveProject(handler, http.MethodGet, "", thunderdome.AdminUserType, "",
		map[string]string{"projectId": testProjectID})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, `retro `+testUserID+` "spr" 20 40`, projects.query)
	assert.Contains(t, rec.Body.String(), `"count":41`)
}

func (p *projectStub) ProjectRenewUserInvite(context.Context, string, string) (thunderdome.ProjectUserInvite, error) {
	p.renewed = true
	return p.invite, p.err
}

func (p *projectStub) ProjectGetUserInvites(context.Context, string) ([]thunderdome.ProjectUserInvite, error) {
	return []thunderdome.ProjectUserInvite{p.invite}, nil
}

type projectResendEmailStub struct {
	Email
	sent  *[]string
	added *[]string
}

func (e projectResendEmailStub) SendProjectAdded(_ string, email string, _ string) error {
	if e.added != nil {
		*e.added = append(*e.added, email)
	}

	return nil
}

func (e projectResendEmailStub) SendProjectInvite(_ string, email string, _ string) error {
	*e.sent = append(*e.sent, email)
	return nil
}

func TestHandleResendProjectUserInvite(t *testing.T) {
	const email = "person@thunderdome.dev"

	tests := []struct {
		name       string
		err        error
		orgMember  bool
		wantStatus int
		wantSent   []string
		wantAdded  []string
	}{
		{"emails an outsider again", nil, false, http.StatusOK, []string{email}, nil},
		{"adds someone who has joined the organization", nil, true, http.StatusOK, nil, []string{testUserID + " MEMBER"}},
		{"unknown invite", thunderdome.ErrProjectInviteNotFound, false, http.StatusNotFound, nil, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent []string
			projects := &projectStub{
				err:    tt.err,
				scope:  thunderdome.ProjectScope{OrganizationID: testEntityID},
				invite: thunderdome.ProjectUserInvite{InviteID: testEntityID, Email: email, Role: "MEMBER"},
			}
			s := projectService(projects)
			s.UserDataSvc = projectUserStub{email: email}
			s.OrganizationDataSvc = projectOrgStub{member: tt.orgMember}
			s.Email = projectResendEmailStub{sent: &sent}

			rec := serveProject(s.handleResendProjectUserInvite(), http.MethodPost, "", "REGISTERED", "ADMIN",
				map[string]string{"projectId": testProjectID, "inviteId": testEntityID})

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantSent, sent)
			assert.Equal(t, tt.wantAdded, projects.added)
		})
	}
}

func TestHandleProjectAddUserNotifies(t *testing.T) {
	const otherUser = "1e2d3c4b-5a6f-4081-92ab-b3c4d5e6f7a8"

	for userID, wantEmails := range map[string]int{otherUser: 1, testUserID: 0} {
		var sent, added []string
		s := projectService(&projectStub{scope: thunderdome.ProjectScope{OrganizationID: testEntityID}})
		s.OrganizationDataSvc = projectOrgStub{member: true}
		s.UserDataSvc = projectUserStub{email: "person@thunderdome.dev"}
		s.Email = projectResendEmailStub{sent: &sent, added: &added}

		rec := serveProject(s.handleProjectAddUser(), http.MethodPost,
			`{"user_id":"`+userID+`","role":"MEMBER"}`, "REGISTERED", "ADMIN",
			map[string]string{"projectId": testProjectID})

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Len(t, added, wantEmails, "adding yourself sends nothing")
	}
}

func TestUpdateKeepsVisibilityLeftOut(t *testing.T) {
	path := map[string]string{"orgId": testEntityID, "projectId": testProjectID}

	for body, want := range map[string]bool{
		`{"projectKey":"ABC","name":"n"}`:                  true,
		`{"projectKey":"ABC","name":"n","isPublic":false}`: false,
	} {
		projects := &projectStub{public: true}
		s := projectService(projects)

		rec := serveProject(s.handleOrganizationProjectUpdate(), http.MethodPut, body, "REGISTERED", "", path)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, want, projects.created.IsPublic, body)
	}
}

func TestHandleGetProjectByIDMeta(t *testing.T) {
	for userType, canManage := range map[string]string{"REGISTERED": "false", thunderdome.AdminUserType: "true"} {
		s := projectService(&projectStub{})

		rec := serveProject(s.handleGetProjectByID(), http.MethodGet, "", userType, "MEMBER",
			map[string]string{"projectId": testProjectID})

		assert.Contains(t, rec.Body.String(), `"role":"MEMBER","paid":true,"canManage":`+canManage)
	}
}

func TestHandleLeaveProject(t *testing.T) {
	tests := []struct {
		name        string
		orgMember   bool
		wantStatus  int
		wantRemoved string
	}{
		{"someone from outside the organization", false, http.StatusOK, testProjectID + " " + testUserID},
		{"an organization member", true, http.StatusForbidden, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projects := &projectStub{scope: thunderdome.ProjectScope{OrganizationID: testEntityID}}
			s := projectService(projects)
			s.OrganizationDataSvc = projectOrgStub{member: tt.orgMember}

			rec := serveProject(s.handleLeaveProject(), http.MethodDelete, "", "REGISTERED", "",
				map[string]string{"userId": testUserID, "projectId": testProjectID})

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantRemoved, projects.removed)
		})
	}
}

func TestHandleGetProjectByIDCanLeave(t *testing.T) {
	for _, tt := range []struct {
		direct, orgMember bool
		want              string
	}{
		{true, false, `"canLeave":true`},
		{true, true, `"canLeave":false`},
		{false, false, `"canLeave":false`},
	} {
		s := projectService(&projectStub{direct: tt.direct, scope: thunderdome.ProjectScope{OrganizationID: testEntityID}})
		s.OrganizationDataSvc = projectOrgStub{member: tt.orgMember}

		rec := serveProject(s.handleGetProjectByID(), http.MethodGet, "", "REGISTERED", "MEMBER",
			map[string]string{"projectId": testProjectID})

		assert.Contains(t, rec.Body.String(), tt.want, "direct %v member %v", tt.direct, tt.orgMember)
	}
}

func TestOutsideProjectInvitesNeedASubscription(t *testing.T) {
	const email = "person@thunderdome.dev"

	tests := []struct {
		name          string
		subscriptions bool
		subscribed    bool
		orgMember     bool
		userType      string
		wantStatus    int
	}{
		{"without subscriptions", false, false, false, "REGISTERED", http.StatusOK},
		{"a free project", true, false, false, "REGISTERED", http.StatusForbidden},
		{"a subscribed project", true, true, false, "REGISTERED", http.StatusOK},
		{"someone of the organization", true, false, true, "REGISTERED", http.StatusOK},
		{"a global admin", true, false, false, thunderdome.AdminUserType, http.StatusOK},
	}
	handlers := map[string]func(*Service) http.HandlerFunc{
		"invite": (*Service).handleProjectInviteUser,
		"resend": (*Service).handleResendProjectUserInvite,
	}

	for action, handler := range handlers {
		for _, tt := range tests {
			t.Run(action+" "+tt.name, func(t *testing.T) {
				var sent []string
				projects := &projectStub{
					scope:  thunderdome.ProjectScope{OrganizationID: testEntityID},
					invite: thunderdome.ProjectUserInvite{InviteID: testEntityID, Email: email, Role: "MEMBER"},
				}
				s := projectService(projects)
				s.Config.SubscriptionsEnabled = tt.subscriptions
				s.Guard.Options.SubscriptionsEnabled = s.Config.SubscriptionsEnabled
				s.Guard.Subscriptions = imageSubscriptionStub{subscribed: tt.subscribed}
				s.UserDataSvc = projectUserStub{email: email}
				s.OrganizationDataSvc = projectOrgStub{member: tt.orgMember}
				s.Email = projectResendEmailStub{sent: &sent}

				rec := serveProject(handler(s), http.MethodPost, `{"email":"`+email+`","role":"MEMBER"}`,
					tt.userType, "ADMIN", map[string]string{"projectId": testProjectID, "inviteId": testEntityID})

				assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
				if tt.wantStatus == http.StatusForbidden {
					assert.Contains(t, rec.Body.String(), "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED")
					assert.Empty(t, sent)
					assert.Empty(t, projects.invited)
					assert.False(t, projects.renewed, "a refused invite isn't left open")
				}
			})
		}
	}
}

// whether a project gets what needs its owner to be subscribed is told with it, so that the interface can say so
// before offering something that would be refused
func TestHandleGetProjectByIDSaysWhetherTheOwnerIsSubscribed(t *testing.T) {
	tests := []struct {
		name          string
		userType      string
		subscriptions bool
		subscribed    bool
		want          string
	}{
		{name: "an owner that is subscribed", userType: "REGISTERED", subscriptions: true, subscribed: true, want: "true"},
		{name: "an owner that is not", userType: "REGISTERED", subscriptions: true, want: "false"},
		{name: "an instance without subscriptions", userType: "REGISTERED", want: "true"},
		{name: "a global admin, as for what they may do", userType: thunderdome.AdminUserType, subscriptions: true, want: "true"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := projectService(&projectStub{})
			s.Config.SubscriptionsEnabled = tt.subscriptions
			s.Guard.Options.SubscriptionsEnabled = s.Config.SubscriptionsEnabled
			s.Guard.Subscriptions = imageSubscriptionStub{subscribed: tt.subscribed}

			rec := serveProject(s.handleGetProjectByID(), http.MethodGet, "", tt.userType, "MEMBER",
				map[string]string{"projectId": testProjectID})

			assert.Contains(t, rec.Body.String(), `"paid":`+tt.want)
		})
	}
}

func TestCreateStartsWithFeaturesOff(t *testing.T) {
	path := map[string]string{"teamId": testEntityID}
	tests := []struct {
		name string
		body string
		want []string
	}{
		{"none left out", `{"projectKey":"ABC","name":"n"}`, nil},
		{"settled order, sprints follow the backlog", `{"projectKey":"ABC","name":"n","disabledFeatures":["timeline","backlog"]}`, []string{"backlog", "sprints", "timeline", "cycles", "cooldown", "pitches", "hillCharts"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &projectStub{}
			rec := serveProject(projectService(stub).handleTeamProjectCreate(), http.MethodPost, tt.body, "REGISTERED", "ADMIN", path)

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.want, stub.created.DisabledFeatures)
			assert.NotContains(t, rec.Body.String(), "isabledFeatures")
		})
	}
}

func TestHandleProjectInviteUserQueuesAFailedEmail(t *testing.T) {
	const email = "person@thunderdome.dev"
	codes := &inviteCodeStub{}
	s := projectService(&projectStub{scope: thunderdome.ProjectScope{OrganizationID: testEntityID}})
	s.OrgAPI().InviteCodeDataSvc = codes
	s.UserDataSvc = projectUserStub{email: email}
	s.OrganizationDataSvc = projectOrgStub{}
	s.Email = failingProjectEmailStub{}

	rec := serveProject(s.handleProjectInviteUser(), http.MethodPost,
		`{"email":"`+email+`","role":"MEMBER"}`, "REGISTERED", "ADMIN", map[string]string{"projectId": testProjectID})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"email_queued":true`)
	assert.Len(t, codes.queued, 1)
}

type projectResendStub struct{ *projectStub }

func (projectResendStub) ProjectGetUserInvites(context.Context, string) ([]thunderdome.ProjectUserInvite, error) {
	return nil, nil
}

func (projectResendStub) ProjectRenewUserInvite(
	_ context.Context, _ string, id string,
) (thunderdome.ProjectUserInvite, error) {
	return thunderdome.ProjectUserInvite{InviteID: id, Email: "person@thunderdome.dev"}, nil
}

func TestHandleResendProjectUserInviteQueuesAFailedEmail(t *testing.T) {
	codes := &inviteCodeStub{}
	s := projectService(&projectStub{})
	s.ProjectDataSvc = projectResendStub{&projectStub{}}
	s.OrgAPI().InviteCodeDataSvc = codes
	s.UserDataSvc = projectUserStub{email: "someone-else@thunderdome.dev"}
	s.Email = failingProjectEmailStub{}

	rec := serveProject(s.handleResendProjectUserInvite(), http.MethodPost, "", "REGISTERED", "ADMIN",
		map[string]string{"projectId": testProjectID, "inviteId": testEntityID})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"email_queued":true`)
	assert.Equal(t, []string{"PROJECT:" + testEntityID + ":refused"}, codes.queued)
}
