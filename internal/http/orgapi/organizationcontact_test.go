package orgapi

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

type contactStub struct {
	OrganizationRoleDataSvc
	admin *bool
}

func (s *contactStub) OrganizationMemberContactsSave(_ context.Context, _, _, _ string, admin bool, _ thunderdome.MemberContactUpdate) error {
	s.admin = &admin
	return nil
}

func TestHandleSetMemberContacts(t *testing.T) {
	const self = "11111111-1111-1111-1111-111111111111"
	const other = "22222222-2222-2222-2222-222222222222"

	for _, tt := range []struct {
		name, orgRole, userType, subject string
		status                           int
		admin                            bool
	}{
		{"a member changes their own", "MEMBER", thunderdome.RegisteredUserType, self, http.StatusOK, false},
		{"a member can't change another's", "MEMBER", thunderdome.RegisteredUserType, other, http.StatusForbidden, false},
		{"an organization admin changes anyone's", "ADMIN", thunderdome.RegisteredUserType, other, http.StatusOK, true},
		{"a guest can't", "MEMBER", thunderdome.GuestUserType, self, http.StatusForbidden, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stub := &contactStub{}
			s := &Service{OrganizationRoleDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{"fields":[]}`))
			req.SetPathValue("orgId", "33333333-3333-3333-3333-333333333333")
			req.SetPathValue("userId", tt.subject)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, self)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, tt.userType)
			ctx = context.WithValue(ctx, web.ContextKeyOrgRole, tt.orgRole)
			w := httptest.NewRecorder()

			s.handleSetMemberContacts()(w, req.WithContext(ctx))

			assert.Equal(t, tt.status, w.Code)
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.admin, *stub.admin)
			} else {
				assert.Nil(t, stub.admin)
			}
		})
	}
}
