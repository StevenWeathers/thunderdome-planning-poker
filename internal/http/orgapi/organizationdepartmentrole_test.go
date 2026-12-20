package orgapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type departmentRoleStub struct {
	OrganizationRoleDataSvc
	role thunderdome.OrganizationRole
}

func (s *departmentRoleStub) OrganizationRoleCreate(_ context.Context, _ string, role *thunderdome.OrganizationRole) error {
	s.role = *role
	return nil
}

func TestHandleDepartmentRoleCreate(t *testing.T) {
	body := `{"name":"Chapter Lead","kind":"reporting","canWriteReviews":true,"reviewAccess":"direct"}`
	for _, tt := range []struct {
		name    string
		orgRole string
		keep    bool
	}{
		{"a department admin can't grant review permissions", "MEMBER", true},
		{"an organization admin can", thunderdome.AdminUserType, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stub := &departmentRoleStub{}
			s := &Service{OrganizationRoleDataSvc: stub}
			r := httptest.NewRequest(http.MethodPost, "/roles", strings.NewReader(body))
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyOrgRole, tt.orgRole))
			r.SetPathValue("orgId", "5f0c2a52-9a53-4d5b-9c43-3b0d3b1b1c11")
			r.SetPathValue("departmentId", "6f0c2a52-9a53-4d5b-9c43-3b0d3b1b1c11")
			w := httptest.NewRecorder()

			s.handleDepartmentRoleCreate()(w, r)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "6f0c2a52-9a53-4d5b-9c43-3b0d3b1b1c11", stub.role.DepartmentID)
			assert.Equal(t, tt.keep, stub.role.KeepReviewSettings)
		})
	}
}
