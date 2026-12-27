package riskapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	ownerID = "6f1f3d3e-0000-4000-8000-000000000001"
	riskID  = "6f1f3d3e-0000-4000-8000-000000000002"
)

type stubData struct {
	RiskDataSvc
	scope  thunderdome.RiskScope
	actor  thunderdome.RiskActor
	state  string
	input  thunderdome.RiskInput
	target thunderdome.RiskScope
	itemID string
	html   string
	err    error
}

func (s *stubData) ListRisks(_ context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	filter thunderdome.RiskFilter) (*thunderdome.RiskList, error) {
	s.scope, s.actor, s.state = scope, actor, filter.State

	return &thunderdome.RiskList{Risks: []*thunderdome.Risk{}}, s.err
}

func (s *stubData) CreateRisk(_ context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	input thunderdome.RiskInput) (*thunderdome.Risk, error) {
	s.scope, s.actor, s.input = scope, actor, input

	return &thunderdome.Risk{ID: riskID}, s.err
}

func serve(t *testing.T, h http.HandlerFunc, target string, body string, values map[any]any) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	for _, name := range []string{"orgId", "departmentId", "teamId", "projectId"} {
		r.SetPathValue(name, ownerID)
	}
	ctx := context.WithValue(r.Context(), web.ContextKeyUserID, "me")
	ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
	for key, value := range values {
		ctx = context.WithValue(ctx, key, value)
	}
	w := httptest.NewRecorder()
	h(w, r.WithContext(ctx))

	return w
}

func TestActorComesFromTheRoleInTheScope(t *testing.T) {
	admin, member, viewer := thunderdome.AdminUserType, "MEMBER", thunderdome.EntityViewerUserType
	roles := func(team, org *string) *thunderdome.UserTeamRoleInfo {
		return &thunderdome.UserTeamRoleInfo{TeamRole: team, OrganizationRole: org}
	}
	tests := []struct {
		name   string
		path   string
		values map[any]any
		want   thunderdome.RiskActor
	}{
		{"organization member", "orgId", map[any]any{web.ContextKeyOrgRole: member},
			thunderdome.RiskActor{Writer: true}},
		{"organization viewer", "orgId", map[any]any{web.ContextKeyOrgRole: viewer}, thunderdome.RiskActor{}},
		{"organization admin", "orgId", map[any]any{web.ContextKeyOrgRole: admin},
			thunderdome.RiskActor{Writer: true, Admin: true}},
		{"department admin", "departmentId",
			map[any]any{web.ContextKeyOrgRole: member, web.ContextKeyDepartmentRole: admin},
			thunderdome.RiskActor{Writer: true, Admin: true}},
		{"organization admin of a department", "departmentId",
			map[any]any{web.ContextKeyOrgRole: admin, web.ContextKeyDepartmentRole: ""},
			thunderdome.RiskActor{Writer: true, Admin: true}},
		{"department viewer", "departmentId",
			map[any]any{web.ContextKeyOrgRole: member, web.ContextKeyDepartmentRole: viewer}, thunderdome.RiskActor{}},
		{"team member", "teamId", map[any]any{web.ContextKeyUserTeamRoles: roles(&member, nil)},
			thunderdome.RiskActor{Writer: true}},
		{"admin above a team", "teamId", map[any]any{web.ContextKeyUserTeamRoles: roles(&viewer, &admin)},
			thunderdome.RiskActor{Writer: true, Admin: true}},
		{"team viewer", "teamId", map[any]any{web.ContextKeyUserTeamRoles: roles(&viewer, nil)},
			thunderdome.RiskActor{}},
		{"project member", "projectId", map[any]any{web.ContextKeyUserProjectRole: member},
			thunderdome.RiskActor{Writer: true}},
		{"project viewer", "projectId", map[any]any{web.ContextKeyUserProjectRole: viewer}, thunderdome.RiskActor{}},
		{"application admin", "orgId", map[any]any{web.ContextKeyUserType: admin},
			thunderdome.RiskActor{Writer: true, Admin: true, Global: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stubData{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), RiskDataSvc: data}

			w := serve(t, s.handleList(tt.path), "/risks", "", tt.values)

			assert.Equal(t, http.StatusOK, w.Code)
			tt.want.UserID = "me"
			assert.Equal(t, tt.want, data.actor)
			assert.Equal(t, thunderdome.RiskStateOpen, data.state)
		})
	}
}

func TestHandleList(t *testing.T) {
	for query, want := range map[string]int{"": 200, "?state=closed": 200, "?state=all": 200, "?state=gone": 400} {
		s := &Service{Logger: otelzap.New(zap.NewNop()), RiskDataSvc: &stubData{}}
		w := serve(t, s.handleList("teamId"), "/risks"+query, "", map[any]any{
			web.ContextKeyUserTeamRoles: &thunderdome.UserTeamRoleInfo{},
		})
		assert.Equal(t, want, w.Code, query)
	}
}

func TestHandleCreate(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
	}{
		{"saved", `{"title":" Outage ","likelihood":2,"impact":3}`, nil, http.StatusOK},
		{"no rating", `{"title":"Outage","likelihood":2}`, nil, http.StatusBadRequest},
		{"not JSON", `{`, nil, http.StatusBadRequest},
		{"not allowed", `{"title":"a","likelihood":1,"impact":1}`, thunderdome.ErrRiskForbidden, http.StatusForbidden},
		{"owner can't", `{"title":"a","likelihood":1,"impact":1}`, thunderdome.ErrRiskOwnerInvalid, http.StatusBadRequest},
		{"full", `{"title":"a","likelihood":1,"impact":1}`, thunderdome.ErrRiskLimitReached, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stubData{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), RiskDataSvc: data}

			w := serve(t, s.handleCreate("teamId"), "/risks", tt.body, map[any]any{
				web.ContextKeyUserTeamRoles: &thunderdome.UserTeamRoleInfo{},
			})

			assert.Equal(t, tt.status, w.Code)
			if tt.status == http.StatusOK {
				assert.Equal(t, "Outage", data.input.Title)
				assert.Equal(t, thunderdome.RiskScope{TeamID: ownerID}, data.scope)
			}
		})
	}
}

func (s *stubData) MoveRisk(_ context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	_ string, target thunderdome.RiskScope) error {
	s.scope, s.actor, s.target = scope, actor, target

	return s.err
}

func TestHandleMove(t *testing.T) {
	const to = "6f1f3d3e-0000-4000-8000-000000000003"
	body := func(kind string) string { return `{"kind":"` + kind + `","id":"` + to + `"}` }
	tests := []struct {
		name     string
		projects bool
		body     string
		err      error
		status   int
		want     thunderdome.RiskScope
	}{
		{"to a department", true, body("department"), nil, http.StatusOK, thunderdome.RiskScope{DepartmentID: to}},
		{"to a project", true, body("project"), nil, http.StatusOK, thunderdome.RiskScope{ProjectID: to}},
		{"to a project without Projects", false, body("project"), nil, http.StatusBadRequest, thunderdome.RiskScope{}},
		{"to nothing known", true, body("galaxy"), nil, http.StatusBadRequest, thunderdome.RiskScope{}},
		{"out of the organization", true, body("team"), thunderdome.ErrRiskMoveInvalid, http.StatusBadRequest,
			thunderdome.RiskScope{TeamID: to}},
		{"without rights there", true, body("organization"), thunderdome.ErrRiskForbidden, http.StatusForbidden,
			thunderdome.RiskScope{OrganizationID: to}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stubData{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), RiskDataSvc: data, projects: tt.projects}
			h := s.handleMove("teamId")

			w := serve(t, func(w http.ResponseWriter, r *http.Request) {
				r.SetPathValue("riskId", riskID)
				h(w, r)
			}, "/risks/x/move", tt.body, map[any]any{web.ContextKeyUserTeamRoles: &thunderdome.UserTeamRoleInfo{}})

			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.want, data.target)
		})
	}
}

func (s *stubData) LinkRiskItem(_ context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	_ string, itemID string) error {
	s.scope, s.actor, s.itemID = scope, actor, itemID

	return s.err
}

func TestHandleItemLink(t *testing.T) {
	const item = "6f1f3d3e-0000-4000-8000-000000000004"
	body := `{"itemId":"` + item + `"}`
	tests := []struct {
		name   string
		body   string
		err    error
		status int
		want   string
	}{
		{"linked", body, nil, http.StatusOK, item},
		{"no item", `{}`, nil, http.StatusBadRequest, ""},
		{"not linkable", body, thunderdome.ErrRiskItemInvalid, http.StatusBadRequest, item},
		{"not allowed", body, thunderdome.ErrRiskForbidden, http.StatusForbidden, item},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stubData{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), RiskDataSvc: data}
			h := s.handleItemLink("teamId")

			w := serve(t, func(w http.ResponseWriter, r *http.Request) {
				r.SetPathValue("riskId", riskID)
				h(w, r)
			}, "/risks/x/items", tt.body, map[any]any{web.ContextKeyUserTeamRoles: &thunderdome.UserTeamRoleInfo{}})

			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.want, data.itemID)
		})
	}
}
