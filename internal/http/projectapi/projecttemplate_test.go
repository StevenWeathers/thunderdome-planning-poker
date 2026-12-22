package projectapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const testTemplateID = "0b0b0b0b-0b0b-4b0b-8b0b-0b0b0b0b0b0b"

type projectTemplateStub struct {
	WorkItemDataSvc
	err      error
	scope    thunderdome.ItemScope
	input    thunderdome.ProjectTemplateInput
	renamed  string
	deleted  string
	project  *thunderdome.Project
	template string
	userID   string
	listed   bool
	saved    string
	waived   bool
	replaced string
}

func (s *projectTemplateStub) ListProjectTemplates(_ context.Context, scope thunderdome.ItemScope) ([]*thunderdome.ProjectTemplate, error) {
	s.scope, s.listed = scope, true
	return []*thunderdome.ProjectTemplate{}, s.err
}

func (s *projectTemplateStub) UpdateProjectTemplate(_ context.Context, scope thunderdome.ItemScope, _ string, name string) (*thunderdome.ProjectTemplate, error) {
	s.scope, s.renamed = scope, name
	return &thunderdome.ProjectTemplate{Name: name}, s.err
}

func (s *projectTemplateStub) DeleteProjectTemplate(_ context.Context, scope thunderdome.ItemScope, id string) error {
	s.scope, s.deleted = scope, id
	return s.err
}

func (s *projectTemplateStub) CreateProjectTemplate(_ context.Context, projectID string, userID string, input thunderdome.ProjectTemplateInput) (*thunderdome.ProjectTemplate, error) {
	s.saved, s.userID, s.input = projectID, userID, input
	return &thunderdome.ProjectTemplate{Name: input.Name}, s.err
}

func (s *projectTemplateStub) ReplaceProjectTemplate(_ context.Context, projectID string, templateID string, input thunderdome.ProjectTemplateInput) (*thunderdome.ProjectTemplate, error) {
	s.replaced, s.input = projectID+"/"+templateID, input
	return &thunderdome.ProjectTemplate{}, s.err
}

func (s *projectTemplateStub) CreateProjectFromTemplate(_ context.Context, p *thunderdome.Project, templateID string, userID string, waived bool) error {
	s.waived = waived
	s.project, s.template, s.userID = p, templateID, userID
	return s.err
}

type plainProjectStub struct {
	ProjectDataSvc
	created *thunderdome.Project
}

func (s *plainProjectStub) CreateProject(_ context.Context, p *thunderdome.Project) error {
	s.created = p
	return nil
}

func TestProjectTemplateHandlers(t *testing.T) {
	validate = validator.New()
	path := map[string]string{
		"orgId": testEntityID, "departmentId": testEntityID, "teamId": testEntityID, "projectId": testProjectID,
		"templateId": testTemplateID,
	}
	tooMany := make([]string, thunderdome.ProjectTemplateMaxItems+1)
	for i := range tooMany {
		tooMany[i] = testProjectID
	}

	tests := []struct {
		name          string
		handler       func(*Service) http.HandlerFunc
		body          string
		err           error
		subscriptions bool
		status        int
		check         func(*testing.T, *projectTemplateStub)
	}{
		{name: "lists for an organization", handler: (*Service).handleGetOrganizationProjectTemplates, status: 200,
			check: func(t *testing.T, s *projectTemplateStub) {
				assert.Equal(t, thunderdome.ItemScope{OrganizationID: testEntityID}, s.scope)
			}},
		{name: "lists for a department", handler: (*Service).handleGetDepartmentProjectTemplates, status: 200,
			check: func(t *testing.T, s *projectTemplateStub) {
				assert.Equal(t, thunderdome.ItemScope{DepartmentID: testEntityID}, s.scope)
			}},
		{name: "lists for a team", handler: (*Service).handleGetTeamProjectTemplates, status: 200,
			check: func(t *testing.T, s *projectTemplateStub) {
				assert.Equal(t, thunderdome.ItemScope{TeamID: testEntityID}, s.scope)
			}},
		{name: "renames with a tidy name", handler: (*Service).handleTeamProjectTemplateUpdate,
			body: `{"name":"  Sprint   kit "}`, status: 200,
			check: func(t *testing.T, s *projectTemplateStub) { assert.Equal(t, "Sprint kit", s.renamed) }},
		{name: "rename needs a name", handler: (*Service).handleOrganizationProjectTemplateUpdate,
			body: `{"name":" "}`, status: 400},
		{name: "rename of a name in use", handler: (*Service).handleDepartmentProjectTemplateUpdate,
			body: `{"name":"A"}`, err: thunderdome.ErrProjectTemplateExists, status: 409},
		{name: "deletes", handler: (*Service).handleOrganizationProjectTemplateDelete, status: 200,
			check: func(t *testing.T, s *projectTemplateStub) { assert.Equal(t, testTemplateID, s.deleted) }},
		{name: "delete of one the scope doesn't own", handler: (*Service).handleTeamProjectTemplateDelete,
			err: thunderdome.ErrProjectTemplateNotFound, status: 404},
		{name: "saves a project", handler: (*Service).handleProjectTemplateCreate, body: `{"name":"Kit"}`, status: 200,
			check: func(t *testing.T, s *projectTemplateStub) {
				assert.Equal(t, testProjectID, s.saved)
				assert.Equal(t, testUserID, s.userID)
			}},
		{name: "saving needs a subscription", handler: (*Service).handleProjectTemplateCreate, body: `{"name":"Kit"}`,
			subscriptions: true, status: 403, check: func(t *testing.T, s *projectTemplateStub) { assert.Empty(t, s.saved) }},
		{name: "replacing needs a subscription", handler: (*Service).handleProjectTemplateReplace, body: `{}`,
			subscriptions: true, status: 403},
		{name: "replacing keeps the name", handler: (*Service).handleProjectTemplateReplace, body: `{}`, status: 200,
			check: func(t *testing.T, s *projectTemplateStub) {
				assert.Equal(t, testProjectID+"/"+testTemplateID, s.replaced)
			}},
		{name: "a project with too many items", handler: (*Service).handleProjectTemplateCreate, body: `{"name":"Kit"}`,
			err: thunderdome.ErrProjectTemplateTooManyItems, status: 409},
		{name: "keeps only the items asked for", handler: (*Service).handleProjectTemplateCreate,
			body: `{"name":"Kit","itemIds":["` + testProjectID + `"]}`, status: 200,
			check: func(t *testing.T, s *projectTemplateStub) { assert.Equal(t, []string{testProjectID}, s.input.ItemIDs) }},
		{name: "item IDs must be IDs", handler: (*Service).handleProjectTemplateCreate,
			body: `{"name":"Kit","itemIds":["nope"]}`, status: 400},
		{name: "more items than a template holds", handler: (*Service).handleProjectTemplateCreate,
			body: `{"name":"Kit","itemIds":["` + strings.Join(tooMany, `","`) + `"]}`, status: 409},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &projectTemplateStub{err: tt.err}
			s := &Service{
				Config: &Config{SubscriptionsEnabled: tt.subscriptions}, Logger: otelzap.New(zap.NewNop()),
				WorkItemDataSvc: stub,
				Guard:           &access.Guard{Subscriptions: projectLookupSubscriptionStub{}, Options: access.Options{SubscriptionsEnabled: tt.subscriptions}},
				WorkItems:       func() *workitems.Service { return &workitems.Service{} },
			}

			rec := serveProject(tt.handler(s), http.MethodPost, tt.body, "REGISTERED", "ADMIN", path)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

func TestProjectCreateFromTemplate(t *testing.T) {
	validate = validator.New()
	path := map[string]string{"teamId": testEntityID}

	tests := []struct {
		name         string
		body         string
		err          error
		status       int
		fromTemplate bool
		features     []string
	}{
		{name: "starts from the template", body: `{"projectKey":"ABC","name":"n","templateId":"` + testTemplateID + `"}`,
			status: 200, fromTemplate: true},
		{name: "no template makes a plain project", body: `{"projectKey":"ABC","name":"n"}`, status: 200},
		{name: "features left out use the template's", status: 200, fromTemplate: true,
			body: `{"projectKey":"ABC","name":"n","templateId":"` + testTemplateID + `"}`},
		{name: "an empty feature list is a choice", status: 200, fromTemplate: true, features: []string{},
			body: `{"projectKey":"ABC","name":"n","templateId":"` + testTemplateID + `","disabledFeatures":[]}`},
		{name: "chosen features win", status: 200, fromTemplate: true, features: []string{"sprints", "cycles", "cooldown", "pitches", "hillCharts"},
			body: `{"projectKey":"ABC","name":"n","templateId":"` + testTemplateID + `","disabledFeatures":["sprints"]}`},
		{name: "template must be an ID", body: `{"projectKey":"ABC","name":"n","templateId":"nope"}`, status: 400},
		{name: "template the owner can't use", status: 404, fromTemplate: true, err: thunderdome.ErrProjectTemplateNotFound,
			body: `{"projectKey":"ABC","name":"n","templateId":"` + testTemplateID + `"}`},
		{name: "used key stays a conflict", status: 409, fromTemplate: true, err: thunderdome.ErrProjectKeyExists,
			body: `{"projectKey":"ABC","name":"n","templateId":"` + testTemplateID + `"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templates := &projectTemplateStub{err: tt.err}
			projects := &plainProjectStub{}
			s := &Service{Guard: &access.Guard{},
				Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: templates, ProjectDataSvc: projects,
			}

			rec := serveProject(s.handleTeamProjectCreate(), http.MethodPost, tt.body, "REGISTERED", "ADMIN", path)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.fromTemplate {
				assert.Nil(t, projects.created)
				if tt.status == http.StatusBadRequest {
					return
				}
				assert.Equal(t, testTemplateID, templates.template)
				assert.Equal(t, testUserID, templates.userID)
				assert.Equal(t, tt.features, templates.project.DisabledFeatures)
				assert.Equal(t, testEntityID, *templates.project.TeamID)
			} else if tt.status == http.StatusOK {
				assert.NotNil(t, projects.created)
				assert.Nil(t, templates.project)
			}
		})
	}
}

func TestProjectCreateFromTemplateSubscription(t *testing.T) {
	validate = validator.New()
	path := map[string]string{"teamId": testEntityID}
	body := `{"projectKey":"ABC","name":"n","templateId":"` + testTemplateID + `"}`

	tests := []struct {
		name     string
		userType string
		err      error
		status   int
		waived   bool
	}{
		{name: "an unsubscribed owner is turned away", userType: "REGISTERED", status: http.StatusForbidden,
			err: thunderdome.ErrProjectTemplateSubscriptionRequired},
		{name: "a registered user doesn't waive it", userType: "REGISTERED", status: http.StatusOK},
		{name: "a global admin does", userType: thunderdome.AdminUserType, status: http.StatusOK, waived: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templates := &projectTemplateStub{err: tt.err}
			s := &Service{Guard: &access.Guard{},
				Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: templates,
				ProjectDataSvc: &plainProjectStub{},
			}

			rec := serveProject(s.handleTeamProjectCreate(), http.MethodPost, body, tt.userType, "ADMIN", path)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.waived, templates.waived)
			if tt.err != nil {
				assert.Contains(t, rec.Body.String(), "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED")
			}
		})
	}
}

type projectLookupSubscriptionStub struct {
	access.Subscriptions
}

func (projectLookupSubscriptionStub) ProjectIsSubscribed(context.Context, string) (bool, error) {
	return false, nil
}
