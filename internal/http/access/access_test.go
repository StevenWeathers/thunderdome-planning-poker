package access

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// A feature builds a guard with only what its checks read
func TestGuardWithoutServices(t *testing.T) {
	tests := []struct {
		name     string
		userType string
		code     int
	}{
		{"admin", thunderdome.AdminUserType, http.StatusOK},
		{"registered user", thunderdome.RegisteredUserType, http.StatusForbidden},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserType, tc.userType))
			rr := httptest.NewRecorder()

			(&Guard{}).AdminOnly(func(w http.ResponseWriter, r *http.Request) {})(rr, r)

			assert.Equal(t, tc.code, rr.Code)
		})
	}
}

func TestIsProjectAdmin(t *testing.T) {
	tests := []struct {
		name, userType, projectRole string
		want                        bool
	}{
		{"project admin", thunderdome.RegisteredUserType, thunderdome.AdminUserType, true},
		{"application admin", thunderdome.AdminUserType, "", true},
		{"project member", thunderdome.RegisteredUserType, thunderdome.EntityMemberUserType, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), web.ContextKeyUserType, tc.userType)
			ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, tc.projectRole)

			assert.Equal(t, tc.want, IsProjectAdmin(httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)))
		})
	}
}
