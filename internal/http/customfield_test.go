package http

import (
	"context"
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

// TestCustomFieldRoutes sends requests from a plain organization member, who may read fields and not define them
func TestCustomFieldRoutes(t *testing.T) {
	handler := New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{OrganizationDataSvc: routeOrgStub{}},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{WorkItemDataSvc: &customFieldStub{}},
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
