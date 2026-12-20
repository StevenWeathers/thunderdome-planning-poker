package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type catalogStub struct {
	CatalogDataSvc
	err    error
	scope  thunderdome.CatalogScope
	filter thunderdome.CatalogFilter
	input  thunderdome.CatalogServiceInput
	viewer thunderdome.ItemViewer
	kind   string
	target string
	text   string
}

func (s *catalogStub) ListServices(_ context.Context, scope thunderdome.CatalogScope, filter thunderdome.CatalogFilter,
) ([]*thunderdome.CatalogService, error) {
	s.scope, s.filter = scope, filter
	return []*thunderdome.CatalogService{}, s.err
}

func (s *catalogStub) GetService(_ context.Context, scope thunderdome.CatalogScope, _ string,
	viewer thunderdome.ItemViewer,
) (*thunderdome.CatalogServiceDetail, error) {
	s.scope, s.viewer = scope, viewer
	return &thunderdome.CatalogServiceDetail{}, s.err
}

func (s *catalogStub) CreateService(_ context.Context, scope thunderdome.CatalogScope, _ string,
	input thunderdome.CatalogServiceInput,
) (*thunderdome.CatalogService, error) {
	s.scope, s.input = scope, input
	return &thunderdome.CatalogService{}, s.err
}

func (s *catalogStub) UpdateService(_ context.Context, scope thunderdome.CatalogScope, _ string,
	input thunderdome.CatalogServiceInput,
) (*thunderdome.CatalogService, error) {
	s.scope, s.input = scope, input
	return &thunderdome.CatalogService{}, s.err
}

func (s *catalogStub) DeleteService(_ context.Context, scope thunderdome.CatalogScope, _ string) error {
	s.scope = scope
	return s.err
}

func (s *catalogStub) ListCandidates(_ context.Context, scope thunderdome.CatalogScope, _ string,
	viewer thunderdome.ItemViewer, kind string, text string,
) ([]thunderdome.CatalogRelated, error) {
	s.scope, s.viewer, s.kind, s.text = scope, viewer, kind, text
	return []thunderdome.CatalogRelated{}, s.err
}

func (s *catalogStub) AddRelated(_ context.Context, scope thunderdome.CatalogScope, _ string, _ string,
	viewer thunderdome.ItemViewer, kind string, targetID string,
) error {
	s.scope, s.viewer, s.kind, s.target = scope, viewer, kind, targetID
	return s.err
}

func (s *catalogStub) RemoveRelated(_ context.Context, scope thunderdome.CatalogScope, _ string, kind string,
	targetID string,
) error {
	s.scope, s.kind, s.target = scope, kind, targetID
	return s.err
}

func (s *catalogStub) ListProjectServices(_ context.Context, _ string, viewer thunderdome.ItemViewer,
) ([]*thunderdome.CatalogService, error) {
	s.viewer = viewer
	return []*thunderdome.CatalogService{}, s.err
}

func TestCatalogHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name     string
		handler  func(*Service, string) http.HandlerFunc
		pathName string
		target   string
		kind     string
		url      string
		body     string
		userType string
		noOwner  bool
		err      error
		status   int
		check    func(*testing.T, *catalogStub)
	}{
		{name: "lists a team's services", handler: (*Service).handleGetCatalogServices, pathName: "teamId",
			status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, thunderdome.CatalogScope{TeamID: scopeProjectID}, s.scope)
			}},
		{name: "lists a department's services", handler: (*Service).handleGetCatalogServices, pathName: "departmentId",
			status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, thunderdome.CatalogScope{DepartmentID: scopeProjectID}, s.scope)
			}},
		{name: "lists an organization's services", handler: (*Service).handleGetCatalogServices, pathName: "orgId",
			status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, thunderdome.CatalogScope{OrganizationID: scopeProjectID}, s.scope)
			}},
		{name: "owner must be an ID", handler: (*Service).handleGetCatalogServices, pathName: "teamId", noOwner: true,
			status: http.StatusBadRequest},
		{name: "filters", handler: (*Service).handleGetCatalogServices, pathName: "teamId",
			url:    "/?q=%20api%20&ownerTeamId=" + scopeLookupID + "&tier=2&lifecycle=production&label=Edge&unowned=true",
			status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, thunderdome.CatalogFilter{Text: "api", OwnerTeamID: scopeLookupID, Tier: 2,
					Lifecycle: "production", Label: "edge", Unowned: true}, s.filter)
			}},
		{name: "a filter team must be an ID", handler: (*Service).handleGetCatalogServices, pathName: "teamId",
			url: "/?ownerTeamId=x", status: http.StatusBadRequest},
		{name: "a filter tier must be a number", handler: (*Service).handleGetCatalogServices, pathName: "teamId",
			url: "/?tier=high", status: http.StatusBadRequest},
		{name: "a filter tier is one of the tiers", handler: (*Service).handleGetCatalogServices, pathName: "teamId",
			url: "/?tier=9", status: http.StatusBadRequest},
		{name: "a filter lifecycle is one of them", handler: (*Service).handleGetCatalogServices, pathName: "teamId",
			url: "/?lifecycle=sleeping", status: http.StatusBadRequest},
		{name: "gets for the viewer", handler: (*Service).handleGetCatalogService, pathName: "orgId",
			status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "global admins open everything", handler: (*Service).handleGetCatalogService, pathName: "orgId",
			userType: thunderdome.AdminUserType, status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) { assert.True(t, s.viewer.IsAdmin) }},
		{name: "missing service", handler: (*Service).handleGetCatalogService, pathName: "teamId",
			err: thunderdome.ErrCatalogServiceNotFound, status: http.StatusNotFound},
		{name: "creates with tidied values", handler: (*Service).handleCatalogServiceCreate, pathName: "teamId",
			body: `{"name":"  Billing  ","tier":1,"labels":[" Payments ","payments"],` +
				`"links":[{"kind":"repository","name":"Code","url":"https://example.com/x"}],` +
				`"dependsOn":["` + scopeLookupID + `"]}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, thunderdome.CatalogServiceInput{Name: "Billing", Lifecycle: "experimental", Tier: 1,
					Labels:    []string{"payments"},
					Links:     []thunderdome.CatalogLink{{Kind: "repository", Name: "Code", URL: "https://example.com/x"}},
					DependsOn: []string{scopeLookupID}}, s.input)
			}},
		{name: "needs a name", handler: (*Service).handleCatalogServiceCreate, pathName: "teamId",
			body: `{"name":" "}`, status: http.StatusBadRequest},
		{name: "lifecycle is one of them", handler: (*Service).handleCatalogServiceCreate, pathName: "teamId",
			body: `{"name":"a","lifecycle":"sleeping"}`, status: http.StatusBadRequest},
		{name: "tier is one to four", handler: (*Service).handleCatalogServiceCreate, pathName: "teamId",
			body: `{"name":"a","tier":5}`, status: http.StatusBadRequest},
		{name: "the team must be an ID", handler: (*Service).handleCatalogServiceCreate, pathName: "teamId",
			body: `{"name":"a","ownerTeamId":"x"}`, status: http.StatusBadRequest},
		{name: "a link must be a web address", handler: (*Service).handleCatalogServiceCreate, pathName: "teamId",
			body: `{"name":"a","links":[{"name":"x","url":"javascript:alert(1)"}]}`, status: http.StatusBadRequest},
		{name: "a link needs a name", handler: (*Service).handleCatalogServiceCreate, pathName: "teamId",
			body: `{"name":"a","links":[{"name":" ","url":"https://example.com"}]}`, status: http.StatusBadRequest},
		{name: "a link kind is one of them", handler: (*Service).handleCatalogServiceCreate, pathName: "teamId",
			body:   `{"name":"a","links":[{"kind":"video","name":"x","url":"https://example.com"}]}`,
			status: http.StatusBadRequest},
		{name: "name taken", handler: (*Service).handleCatalogServiceUpdate, pathName: "teamId", body: `{"name":"a"}`,
			err: thunderdome.ErrCatalogServiceExists, status: http.StatusConflict},
		{name: "not of the owner", handler: (*Service).handleCatalogServiceUpdate, pathName: "teamId",
			body: `{"name":"a"}`, err: thunderdome.ErrCatalogServiceInvalid, status: http.StatusBadRequest},
		{name: "deletes", handler: (*Service).handleCatalogServiceDelete, pathName: "orgId", status: http.StatusOK},
		{name: "finds what to link", handler: (*Service).handleGetCatalogCandidates, pathName: "orgId",
			kind: "wiki-pages", url: "/?q=run", status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, "wiki-pages", s.kind)
				assert.Equal(t, "run", s.text)
			}},
		{name: "only the kinds there are", handler: (*Service).handleGetCatalogCandidates, pathName: "orgId",
			kind: "teams", status: http.StatusNotFound},
		{name: "links", handler: (*Service).handleCatalogRelatedAdd, pathName: "orgId", kind: "items",
			body: `{"id":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, "items", s.kind)
				assert.Equal(t, scopeLookupID, s.target)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "what is linked must be an ID", handler: (*Service).handleCatalogRelatedAdd, pathName: "orgId",
			kind: "items", body: `{"id":"nope"}`, status: http.StatusBadRequest},
		{name: "only the kinds there are to link", handler: (*Service).handleCatalogRelatedAdd, pathName: "orgId",
			kind: "users", body: `{"id":"` + scopeLookupID + `"}`, status: http.StatusNotFound},
		{name: "not one the person can open", handler: (*Service).handleCatalogRelatedAdd, pathName: "orgId",
			kind: "projects", body: `{"id":"` + scopeLookupID + `"}`, err: thunderdome.ErrCatalogRelatedInvalid,
			status: http.StatusBadRequest},
		{name: "linked to as many as may be", handler: (*Service).handleCatalogRelatedAdd, pathName: "orgId",
			kind: "releases", body: `{"id":"` + scopeLookupID + `"}`, err: thunderdome.ErrCatalogRelatedFull,
			status: http.StatusConflict},
		{name: "unlinks", handler: (*Service).handleCatalogRelatedRemove, pathName: "orgId", kind: "items",
			target: scopeLookupID, status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) { assert.Equal(t, scopeLookupID, s.target) }},
		{name: "not linked", handler: (*Service).handleCatalogRelatedRemove, pathName: "orgId", kind: "items",
			target: scopeLookupID, err: thunderdome.ErrCatalogServiceNotFound, status: http.StatusNotFound},
		{name: "lists a project's services for the viewer",
			handler:  func(s *Service, _ string) http.HandlerFunc { return s.handleGetProjectCatalogServices() },
			pathName: "projectId", status: http.StatusOK,
			check: func(t *testing.T, s *catalogStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &catalogStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), CatalogDataSvc: stub}
			userType := tt.userType
			if userType == "" {
				userType = thunderdome.RegisteredUserType
			}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
			url := tt.url
			if url == "" {
				url = "/"
			}
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(tt.body))
			if !tt.noOwner {
				req.SetPathValue(tt.pathName, scopeProjectID)
			}
			req.SetPathValue("serviceId", scopeLookupID)
			req.SetPathValue("kind", tt.kind)
			req.SetPathValue("targetId", tt.target)
			rec := httptest.NewRecorder()

			tt.handler(s, tt.pathName)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}
