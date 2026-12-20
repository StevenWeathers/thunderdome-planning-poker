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

type capacityStub struct {
	WorkItemDataSvc
	err     error
	userID  string
	input   thunderdome.SprintCapacityInput
	cleared bool
}

func (c *capacityStub) GetSprintCapacity(context.Context, string, string) (*thunderdome.SprintCapacity, error) {
	return &thunderdome.SprintCapacity{Members: []*thunderdome.SprintCapacityMember{}}, c.err
}

func (c *capacityStub) SetSprintCapacity(_ context.Context, _ string, _ string, userID string,
	input thunderdome.SprintCapacityInput,
) error {
	c.userID, c.input = userID, input
	return c.err
}

func (c *capacityStub) ClearSprintCapacity(_ context.Context, _ string, _ string, userID string) error {
	c.userID, c.cleared = userID, true
	return c.err
}

func TestSprintCapacityHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		// target is the member changed and role the requester's project role, by default themselves
		target, role string
		err          error
		status       int
		check        func(*testing.T, *capacityStub)
	}{
		{name: "gets capacity", handler: (*Service).handleGetProjectSprintCapacity, status: http.StatusOK},
		{name: "missing sprint", handler: (*Service).handleGetProjectSprintCapacity,
			err: thunderdome.ErrSprintNotFound, status: http.StatusNotFound},
		{name: "sets capacity", handler: (*Service).handleProjectSprintCapacitySet,
			body: `{"points":12.345,"hours":60,"daysOff":1.2,"allocationPercent":80}`, status: http.StatusOK,
			check: func(t *testing.T, c *capacityStub) {
				assert.Equal(t, scopeLookupID, c.userID)
				assert.InDelta(t, 12.35, c.input.Points, 0.001)
				assert.InDelta(t, 1.0, c.input.DaysOff, 0.001)
				assert.Equal(t, 80, c.input.AllocationPercent)
			}},
		{name: "rejects negative", handler: (*Service).handleProjectSprintCapacitySet,
			body: `{"points":-1,"allocationPercent":100}`, status: http.StatusBadRequest},
		{name: "rejects over allocation", handler: (*Service).handleProjectSprintCapacitySet,
			body: `{"allocationPercent":150}`, status: http.StatusBadRequest},
		{name: "completed sprint", handler: (*Service).handleProjectSprintCapacitySet,
			body: `{"allocationPercent":100}`, err: thunderdome.ErrSprintCompleted, status: http.StatusConflict},
		{name: "not a member", handler: (*Service).handleProjectSprintCapacitySet,
			body: `{"allocationPercent":100}`, err: thunderdome.ErrSprintCapacityMemberInvalid,
			status: http.StatusBadRequest},
		{name: "a member sets their own", handler: (*Service).handleProjectSprintCapacitySet,
			body: `{"allocationPercent":100}`, target: ownerUserID, role: "MEMBER", status: http.StatusOK},
		{name: "a member can't set another's", handler: (*Service).handleProjectSprintCapacitySet,
			body: `{"allocationPercent":100}`, role: "MEMBER", status: http.StatusForbidden},
		{name: "a member can't clear another's", handler: (*Service).handleProjectSprintCapacityClear,
			role: "MEMBER", status: http.StatusForbidden},
		{name: "a member clears their own", handler: (*Service).handleProjectSprintCapacityClear,
			target: ownerUserID, role: "MEMBER", status: http.StatusOK},
		{name: "clears", handler: (*Service).handleProjectSprintCapacityClear, status: http.StatusOK,
			check: func(t *testing.T, c *capacityStub) { assert.True(t, c.cleared) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &capacityStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			role := tt.role
			if role == "" {
				role = thunderdome.AdminUserType
			}
			ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, role)
			target := tt.target
			if target == "" {
				target = scopeLookupID
			}
			req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("sprintId", scopeLookupID)
			req.SetPathValue("userId", target)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

// the route tests use the sprint stub
func (s *sprintStub) GetSprintCapacity(context.Context, string, string) (*thunderdome.SprintCapacity, error) {
	return &thunderdome.SprintCapacity{}, s.err
}

func (s *sprintStub) SetSprintCapacity(context.Context, string, string, string, thunderdome.SprintCapacityInput) error {
	return s.err
}

func (s *sprintStub) ClearSprintCapacity(context.Context, string, string, string) error { return s.err }
