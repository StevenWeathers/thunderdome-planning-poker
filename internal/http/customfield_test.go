package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type customFieldStub struct {
	WorkItemDataSvc
	err    error
	input  thunderdome.CustomFieldInput
	values map[string]any
	org    string
	team   string
	proj   string
}

func (s *customFieldStub) CreateOrganizationCustomField(_ context.Context, org string, input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	s.org, s.input = org, input
	return &thunderdome.CustomField{Name: input.Name}, s.err
}

func (s *customFieldStub) UpdateOrganizationCustomField(_ context.Context, org string, _ string,
	input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	s.org, s.input = org, input
	return &thunderdome.CustomField{Name: input.Name}, s.err
}

func (s *customFieldStub) DeleteOrganizationCustomField(context.Context, string, string) error {
	return s.err
}

func (s *customFieldStub) ListOrganizationCustomFields(context.Context, string) ([]*thunderdome.CustomField, error) {
	return []*thunderdome.CustomField{}, s.err
}

func (s *customFieldStub) CreateTeamCustomField(_ context.Context, team string, input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	s.team, s.input = team, input
	return &thunderdome.CustomField{Name: input.Name}, s.err
}

func (s *customFieldStub) UpdateTeamCustomField(_ context.Context, team string, _ string,
	input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	s.team, s.input = team, input
	return &thunderdome.CustomField{Name: input.Name}, s.err
}

func (s *customFieldStub) DeleteTeamCustomField(_ context.Context, team string, _ string) error {
	s.team = team
	return s.err
}

func (s *customFieldStub) ListTeamCustomFields(_ context.Context, team string) ([]*thunderdome.CustomField, error) {
	s.team = team
	return []*thunderdome.CustomField{}, s.err
}

func (s *customFieldStub) CreateProjectCustomField(_ context.Context, project string, input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	s.proj, s.input = project, input
	return &thunderdome.CustomField{Name: input.Name}, s.err
}

func (s *customFieldStub) UpdateProjectCustomField(_ context.Context, project string, _ string,
	input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	s.proj, s.input = project, input
	return &thunderdome.CustomField{Name: input.Name}, s.err
}

func (s *customFieldStub) DeleteProjectCustomField(_ context.Context, project string, _ string) error {
	s.proj = project
	return s.err
}

func (s *customFieldStub) GetProjectCustomFields(context.Context, string) ([]*thunderdome.CustomField, error) {
	return []*thunderdome.CustomField{}, s.err
}

func (s *customFieldStub) SetItemCustomFields(_ context.Context, _ string, _ string, _ string, values map[string]any,
) (map[string]any, error) {
	s.values = values
	return values, s.err
}

func TestCustomFieldHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		err     error
		status  int
		check   func(*testing.T, *customFieldStub)
	}{
		{
			name: "creates a field", status: http.StatusCreated, handler: (*Service).handleOrganizationCustomFieldCreate,
			body: `{"name":"Customer","type":"text"}`,
			check: func(t *testing.T, s *customFieldStub) {
				assert.Equal(t, scopeOrgID, s.org)
				assert.Equal(t, "Customer", s.input.Name)
			},
		},
		{name: "not json", status: http.StatusBadRequest, handler: (*Service).handleOrganizationCustomFieldCreate, body: `name`},
		{name: "a refused field", status: http.StatusBadRequest, err: thunderdome.ErrCustomFieldInvalid,
			handler: (*Service).handleOrganizationCustomFieldCreate, body: `{"name":" ","type":"text"}`},
		{name: "a name taken", status: http.StatusConflict, err: thunderdome.ErrCustomFieldExists,
			handler: (*Service).handleOrganizationCustomFieldCreate, body: `{"name":"a","type":"text"}`},
		{name: "at the limit", status: http.StatusConflict, err: thunderdome.ErrCustomFieldLimitReached,
			handler: (*Service).handleOrganizationCustomFieldCreate, body: `{"name":"a","type":"text"}`},
		{name: "updates a field", status: http.StatusOK, handler: (*Service).handleOrganizationCustomFieldUpdate,
			body: `{"name":"Client","type":"text"}`},
		{name: "updating one that is gone", status: http.StatusNotFound, err: thunderdome.ErrCustomFieldNotFound,
			handler: (*Service).handleOrganizationCustomFieldUpdate, body: `{"name":"a","type":"text"}`},
		{name: "deletes a field", status: http.StatusOK, handler: (*Service).handleOrganizationCustomFieldDelete},
		{name: "deleting one that is gone", status: http.StatusNotFound, err: thunderdome.ErrCustomFieldNotFound,
			handler: (*Service).handleOrganizationCustomFieldDelete},
		{name: "lists the fields of an organization", status: http.StatusOK, handler: (*Service).handleGetOrganizationCustomFields},
		{
			name: "creates a team's field", status: http.StatusCreated, handler: (*Service).handleTeamCustomFieldCreate,
			body: `{"name":"Customer","type":"text"}`,
			check: func(t *testing.T, s *customFieldStub) {
				assert.Equal(t, scopeOrgID, s.team)
				assert.Equal(t, "Customer", s.input.Name)
			},
		},
		{name: "a team of an organization", status: http.StatusConflict, err: thunderdome.ErrCustomFieldTeamInOrganization,
			handler: (*Service).handleTeamCustomFieldCreate, body: `{"name":"a","type":"text"}`},
		{name: "a team's name taken", status: http.StatusConflict, err: thunderdome.ErrCustomFieldExists,
			handler: (*Service).handleTeamCustomFieldCreate, body: `{"name":"a","type":"text"}`},
		{name: "updates a team's field", status: http.StatusOK, handler: (*Service).handleTeamCustomFieldUpdate,
			body:  `{"name":"Client","type":"text"}`,
			check: func(t *testing.T, s *customFieldStub) { assert.Equal(t, scopeOrgID, s.team) }},
		{name: "deleting a team's field that is gone", status: http.StatusNotFound, err: thunderdome.ErrCustomFieldNotFound,
			handler: (*Service).handleTeamCustomFieldDelete},
		{name: "deletes a team's field", status: http.StatusOK, handler: (*Service).handleTeamCustomFieldDelete},
		{name: "lists the fields of a team", status: http.StatusOK, handler: (*Service).handleGetTeamCustomFields,
			check: func(t *testing.T, s *customFieldStub) { assert.Equal(t, scopeOrgID, s.team) }},
		{name: "lists the fields of a project", status: http.StatusOK, handler: (*Service).handleGetProjectCustomFields},
		{
			name: "creates a project's field limited to types", status: http.StatusCreated,
			handler: (*Service).handleProjectCustomFieldCreate, body: `{"name":"Severity","type":"text","typeIds":["` + scopeLookupID + `"]}`,
			check: func(t *testing.T, s *customFieldStub) {
				assert.Equal(t, scopeProjectID, s.proj)
				assert.Equal(t, []string{scopeLookupID}, s.input.TypeIDs)
			},
		},
		{name: "a project's name taken", status: http.StatusConflict, err: thunderdome.ErrCustomFieldExists,
			handler: (*Service).handleProjectCustomFieldCreate, body: `{"name":"a","type":"text"}`},
		{name: "updates a project's field", status: http.StatusOK, handler: (*Service).handleProjectCustomFieldUpdate,
			body:  `{"name":"Client","type":"text"}`,
			check: func(t *testing.T, s *customFieldStub) { assert.Equal(t, scopeProjectID, s.proj) }},
		{name: "deleting a project's field that is gone", status: http.StatusNotFound, err: thunderdome.ErrCustomFieldNotFound,
			handler: (*Service).handleProjectCustomFieldDelete},
		{name: "deletes a project's field", status: http.StatusOK, handler: (*Service).handleProjectCustomFieldDelete},
		{
			name: "sets values", status: http.StatusOK, handler: (*Service).handleItemCustomFieldsSet,
			body: `{"values":{"` + scopeLookupID + `":"Acme","other":null}}`,
			check: func(t *testing.T, s *customFieldStub) {
				assert.Equal(t, map[string]any{scopeLookupID: "Acme", "other": nil}, s.values)
			},
		},
		{name: "a value that doesn't suit its field", status: http.StatusBadRequest, err: thunderdome.ErrCustomFieldValueInvalid,
			handler: (*Service).handleItemCustomFieldsSet, body: `{"values":{"a":1}}`},
		{name: "an archived item", status: http.StatusConflict, err: thunderdome.ErrItemArchived,
			handler: (*Service).handleItemCustomFieldsSet, body: `{"values":{}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &customFieldStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("orgId", scopeOrgID)
			req.SetPathValue("teamId", scopeOrgID)
			req.SetPathValue("fieldId", scopeLookupID)
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("itemId", scopeItemID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

// TestCustomFieldRoutes sends requests from a plain organization member, who may read fields and not define them
func TestCustomFieldRoutes(t *testing.T) {
	handler := New(Service{
		Config:              &Config{FeatureProject: true},
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         routeAuthStub{},
		AlertDataSvc:        routeAlertStub{},
		OrganizationDataSvc: routeOrgStub{},
		PokerDataSvc:        routePokerStub{},
		RetroDataSvc:        routeRetroStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
		WorkItemDataSvc:     &customFieldStub{},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

	do := func(method string, path string) int {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(`{"name":"a","type":"text"}`)))
		return rec.Code
	}

	path := "/api/organizations/" + scopeOrgID + "/custom-fields"
	assert.Equal(t, http.StatusOK, do(http.MethodGet, path))
	assert.Equal(t, http.StatusForbidden, do(http.MethodPost, path))
	assert.Equal(t, http.StatusForbidden, do(http.MethodPut, path+"/"+scopeLookupID))
	assert.Equal(t, http.StatusForbidden, do(http.MethodDelete, path+"/"+scopeLookupID))
}
