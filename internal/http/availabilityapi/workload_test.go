package availabilityapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type workloadStub struct {
	WorkItemDataSvc
	owner  thunderdome.ProjectOwnerFilter
	viewer string
	unit   string
	called bool
}

func (w *workloadStub) GetWorkload(_ context.Context, owner thunderdome.ProjectOwnerFilter, viewerID string,
	r *thunderdome.WorkloadRange,
) (*thunderdome.Workload, error) {
	w.called, w.owner, w.viewer, w.unit = true, owner, viewerID, r.Unit
	return &thunderdome.Workload{Unit: r.Unit, Periods: r.Periods}, nil
}

func TestWorkloadHandlers(t *testing.T) {
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		path    map[string]string
		owner   thunderdome.ProjectOwnerFilter
	}{
		{"an organization", (*Service).handleGetOrganizationWorkload, map[string]string{"orgId": testEntityID}, thunderdome.ProjectOwnerFilter{OrganizationID: testEntityID}},
		{"a department", (*Service).handleGetDepartmentWorkload, map[string]string{"departmentId": testEntityID}, thunderdome.ProjectOwnerFilter{DepartmentID: testEntityID}},
		{"a team", (*Service).handleGetTeamWorkload, map[string]string{"teamId": testEntityID}, thunderdome.ProjectOwnerFilter{TeamID: testEntityID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &workloadStub{}
			svc := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			req := httptest.NewRequest(http.MethodGet, "/?unit=points&from=2027-03-01&to=2027-03-14", nil)
			for name, value := range tt.path {
				req.SetPathValue(name, value)
			}
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			rec := httptest.NewRecorder()
			tt.handler(svc).ServeHTTP(rec, req.WithContext(ctx))

			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, tt.owner, stub.owner)
			assert.Equal(t, testUserID, stub.viewer)
			assert.Equal(t, thunderdome.WorkloadUnitPoints, stub.unit)
		})
	}

	t.Run("a global admin is limited to nothing", func(t *testing.T) {
		stub := &workloadStub{}
		svc := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("teamId", testEntityID)
		ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
		ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.AdminUserType)
		svc.handleGetTeamWorkload().ServeHTTP(httptest.NewRecorder(), req.WithContext(ctx))

		assert.True(t, stub.called)
		assert.Empty(t, stub.viewer)
		assert.Equal(t, thunderdome.WorkloadUnitHours, stub.unit)
	})

	for name, query := range map[string]string{
		"an unknown unit": "?unit=days", "a bad date": "?from=tomorrow", "an end before the start": "?from=2027-03-10&to=2027-03-01",
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			stub := &workloadStub{}
			svc := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			req := httptest.NewRequest(http.MethodGet, "/"+query, nil)
			req.SetPathValue("teamId", testEntityID)
			rec := httptest.NewRecorder()
			svc.handleGetTeamWorkload().ServeHTTP(rec, req)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.False(t, stub.called)
		})
	}

	t.Run("rejects a bad ID", func(t *testing.T) {
		svc := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: &workloadStub{}}
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("orgId", "nope")
		rec := httptest.NewRecorder()
		svc.handleGetOrganizationWorkload().ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
