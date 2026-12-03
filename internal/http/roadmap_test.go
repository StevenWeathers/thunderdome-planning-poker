package http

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

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type roadmapStub struct {
	RoadmapDataSvc
	err    error
	scope  thunderdome.RoadmapScope
	input  thunderdome.RoadmapInput
	item   thunderdome.RoadmapItemInput
	viewer thunderdome.ItemViewer
}

func (s *roadmapStub) ListRoadmaps(_ context.Context, scope thunderdome.RoadmapScope) ([]*thunderdome.Roadmap, error) {
	s.scope = scope
	return []*thunderdome.Roadmap{}, s.err
}

func (s *roadmapStub) GetRoadmap(_ context.Context, scope thunderdome.RoadmapScope, _ string) (*thunderdome.Roadmap, error) {
	s.scope = scope
	return &thunderdome.Roadmap{}, s.err
}

func (s *roadmapStub) CreateRoadmap(_ context.Context, scope thunderdome.RoadmapScope, _ string,
	input thunderdome.RoadmapInput,
) (*thunderdome.Roadmap, error) {
	s.scope, s.input = scope, input
	return &thunderdome.Roadmap{}, s.err
}

func (s *roadmapStub) UpdateRoadmap(_ context.Context, scope thunderdome.RoadmapScope, _ string,
	input thunderdome.RoadmapInput,
) (*thunderdome.Roadmap, error) {
	s.scope, s.input = scope, input
	return &thunderdome.Roadmap{}, s.err
}

func (s *roadmapStub) DeleteRoadmap(_ context.Context, scope thunderdome.RoadmapScope, _ string) error {
	s.scope = scope
	return s.err
}

func (s *roadmapStub) ListRoadmapItems(_ context.Context, scope thunderdome.RoadmapScope, _ string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.RoadmapItem, error) {
	s.scope, s.viewer = scope, viewer
	return []*thunderdome.RoadmapItem{}, s.err
}

func (s *roadmapStub) AddRoadmapItem(_ context.Context, scope thunderdome.RoadmapScope, _ string, _ string,
	viewer thunderdome.ItemViewer, input thunderdome.RoadmapItemInput,
) (*thunderdome.RoadmapItem, error) {
	s.scope, s.viewer, s.item = scope, viewer, input
	return &thunderdome.RoadmapItem{}, s.err
}

func (s *roadmapStub) RemoveRoadmapItem(_ context.Context, scope thunderdome.RoadmapScope, _ string, _ string) error {
	s.scope = scope
	return s.err
}

func TestRoadmapHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name     string
		handler  func(*Service, string) http.HandlerFunc
		pathName string
		body     string
		userType string
		noOwner  bool
		err      error
		status   int
		check    func(*testing.T, *roadmapStub)
	}{
		{name: "lists a project's roadmaps", handler: (*Service).handleGetRoadmaps, pathName: "projectId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapScope{ProjectID: scopeProjectID}, s.scope)
			}},
		{name: "lists a team's roadmaps", handler: (*Service).handleGetRoadmaps, pathName: "teamId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapScope{TeamID: scopeProjectID}, s.scope)
			}},
		{name: "lists a department's roadmaps", handler: (*Service).handleGetRoadmaps, pathName: "departmentId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapScope{DepartmentID: scopeProjectID}, s.scope)
			}},
		{name: "lists an organization's roadmaps", handler: (*Service).handleGetRoadmaps, pathName: "orgId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapScope{OrganizationID: scopeProjectID}, s.scope)
			}},
		{name: "owner must be an ID", handler: (*Service).handleGetRoadmaps, pathName: "projectId", noOwner: true,
			status: http.StatusBadRequest},
		{name: "creates with tidied values", handler: (*Service).handleRoadmapCreate, pathName: "teamId",
			body: `{"name":"  2027   H1 "}`, status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) { assert.Equal(t, "2027 H1", s.input.Name) }},
		{name: "needs a name", handler: (*Service).handleRoadmapCreate, pathName: "teamId", body: `{"name":" "}`,
			status: http.StatusBadRequest},
		{name: "name taken", handler: (*Service).handleRoadmapUpdate, pathName: "teamId", body: `{"name":"a"}`,
			err: thunderdome.ErrRoadmapExists, status: http.StatusConflict},
		{name: "missing roadmap", handler: (*Service).handleGetRoadmap, pathName: "teamId",
			err: thunderdome.ErrRoadmapNotFound, status: http.StatusNotFound},
		{name: "deletes", handler: (*Service).handleRoadmapDelete, pathName: "projectId", status: http.StatusOK},
		{name: "lists items for the viewer", handler: (*Service).handleGetRoadmapItems, pathName: "orgId",
			status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "global admins view every project", handler: (*Service).handleGetRoadmapItems, pathName: "orgId",
			userType: thunderdome.AdminUserType, status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) { assert.True(t, s.viewer.IsAdmin) }},
		{name: "adds a work item", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapItemInput{ItemID: scopeLookupID}, s.item)
			}},
		{name: "adds a release", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"releaseId":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *roadmapStub) {
				assert.Equal(t, thunderdome.RoadmapItemInput{ReleaseID: scopeLookupID}, s.item)
			}},
		{name: "item must be an ID", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"nope"}`, status: http.StatusBadRequest},
		{name: "item not allowed", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"` + scopeLookupID + `"}`, err: thunderdome.ErrRoadmapItemInvalid,
			status: http.StatusBadRequest},
		{name: "item already on it", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"` + scopeLookupID + `"}`, err: thunderdome.ErrRoadmapItemExists,
			status: http.StatusConflict},
		{name: "roadmap full", handler: (*Service).handleRoadmapItemAdd, pathName: "orgId",
			body: `{"itemId":"` + scopeLookupID + `"}`, err: thunderdome.ErrRoadmapFull, status: http.StatusConflict},
		{name: "removes an item", handler: (*Service).handleRoadmapItemRemove, pathName: "orgId",
			status: http.StatusOK},
		{name: "missing item", handler: (*Service).handleRoadmapItemRemove, pathName: "orgId",
			err: thunderdome.ErrRoadmapItemNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &roadmapStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), RoadmapDataSvc: stub}
			userType := tt.userType
			if userType == "" {
				userType = thunderdome.RegisteredUserType
			}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, contextKeyUserType, userType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			if !tt.noOwner {
				req.SetPathValue(tt.pathName, scopeProjectID)
			}
			req.SetPathValue("roadmapId", scopeLookupID)
			req.SetPathValue("roadmapItemId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s, tt.pathName)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}
