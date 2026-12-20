package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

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
			h := (&Service{Guard: &access.Guard{}}).DefinitionOverride(func(_ http.ResponseWriter, r *http.Request) {
				got = thunderdome.DefinitionOverrideFrom(r.Context())
			})
			req := httptest.NewRequest(http.MethodPut, "/", nil)
			if tt.header != "" {
				req.Header.Set("X-Definition-Override", tt.header)
			}
			ctx := context.WithValue(req.Context(), web.ContextKeyUserProjectRole, tt.role)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, tt.userType)

			h(httptest.NewRecorder(), req.WithContext(ctx))

			assert.Equal(t, tt.want, got)
		})
	}
}
