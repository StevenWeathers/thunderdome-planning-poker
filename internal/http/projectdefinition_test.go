package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type definitionStub struct {
	WorkItemDataSvc
	err error
}

func (s *definitionStub) GetProjectDefinition(context.Context, string) (*thunderdome.ProjectDefinition, error) {
	return &thunderdome.ProjectDefinition{}, s.err
}

func (s *definitionStub) MoveItem(context.Context, string, string, string, string, string, string) error {
	return s.err
}

func TestProjectDefinitionRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/definition"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		member bool
		err    error
		status int
	}{
		{"a member reads", http.MethodGet, base, "", true, nil, http.StatusOK},
		{"an outsider can't read", http.MethodGet, base, "", false, nil, http.StatusForbidden},
		{"a member isn't an administrator", http.MethodPost, base + "/criteria", `{"kind":"done","text":"x"}`, true, nil,
			http.StatusForbidden},
		{"a member can't set rules", http.MethodPut, base + "/rules", `{"rules":[]}`, true, nil, http.StatusForbidden},
		{"a member can't delete", http.MethodDelete, base + "/criteria/" + scopeItemID, "", true, nil, http.StatusForbidden},
		{"a move with criteria unticked is a conflict", http.MethodPut,
			"/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/move", `{"statusId":"` + scopeLookupID + `"}`, true,
			&thunderdome.DefinitionUnmetError{Kind: "done", Mode: "block", Unticked: 2}, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &definitionStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			definitionHandler(tt.member, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.err != nil {
				assert.Contains(t, rec.Body.String(), "ITEM_DEFINITION_UNMET:done:block:2")
			}
		})
	}
}

func TestDefinitionOverrideMiddleware(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		role     string
		userType string
		want     thunderdome.DefinitionOverride
	}{
		{"no header", "", thunderdome.AdminUserType, "", thunderdome.DefinitionOverride{}},
		{"a member acknowledges", "true", "MEMBER", "", thunderdome.DefinitionOverride{Acknowledged: true}},
		{"a project admin overrides", "true", thunderdome.AdminUserType, "", thunderdome.DefinitionOverride{Acknowledged: true, Admin: true}},
		{"an instance admin overrides", "true", "", thunderdome.AdminUserType, thunderdome.DefinitionOverride{Acknowledged: true, Admin: true}},
		{"another value is not asking", "yes", thunderdome.AdminUserType, "", thunderdome.DefinitionOverride{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got thunderdome.DefinitionOverride
			h := (&Service{}).definitionOverride(func(_ http.ResponseWriter, r *http.Request) {
				got = thunderdome.DefinitionOverrideFrom(r.Context())
			})
			req := httptest.NewRequest(http.MethodPut, "/", nil)
			if tt.header != "" {
				req.Header.Set("X-Definition-Override", tt.header)
			}
			ctx := context.WithValue(req.Context(), contextKeyUserProjectRole, tt.role)
			ctx = context.WithValue(ctx, contextKeyUserType, tt.userType)

			h(httptest.NewRecorder(), req.WithContext(ctx))

			assert.Equal(t, tt.want, got)
		})
	}
}

func definitionHandler(member bool, stub *definitionStub) http.Handler {
	return checklistHandler(member, &checklistStub{WorkItemDataSvc: stub})
}
