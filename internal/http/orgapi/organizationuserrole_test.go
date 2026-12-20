package orgapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type organizationUserRoleStub struct {
	OrganizationRoleDataSvc
	called  bool
	primary string
	err     error
}

func (s *organizationUserRoleStub) OrganizationUserRoleSet(_ context.Context, _ string, _ string, _ string, _ []string, primaryRoleID string, _ bool) error {
	s.called = true
	s.primary = primaryRoleID
	return s.err
}

func TestHandleOrganizationUserRolesSet(t *testing.T) {
	const (
		orgID = "4d1f9b0e-6f0f-4a57-8a43-0d0a3f7c2b11"
		one   = "0b8f1f3a-1111-4a57-8a43-0d0a3f7c2b11"
		two   = "0b8f1f3a-2222-4a57-8a43-0d0a3f7c2b11"
	)

	tests := []struct {
		name    string
		body    string
		err     error
		status  int
		primary string
		called  bool
	}{
		{"sets roles with the chosen primary", `{"roleIds":["` + one + `","` + two + `"],"primaryRoleId":"` + two + `"}`, nil, http.StatusOK, two, true},
		{"makes the first role primary", `{"roleIds":["` + one + `","` + two + `"]}`, nil, http.StatusOK, one, true},
		{"clears roles", `{"roleIds":[]}`, nil, http.StatusOK, "", true},
		{"refuses a primary that isn't held", `{"roleIds":["` + one + `"],"primaryRoleId":"` + two + `"}`, nil, http.StatusBadRequest, "", false},
		{"refuses repeats", `{"roleIds":["` + one + `","` + one + `"]}`, nil, http.StatusBadRequest, "", false},
		{"refuses other values", `{"roleIds":["cto"]}`, nil, http.StatusBadRequest, "", false},
		{"reports a stranger", `{"roleIds":["` + one + `"]}`, thunderdome.ErrOrganizationMemberNotFound, http.StatusNotFound, one, true},
		{"reports another organization's role", `{"roleIds":["` + one + `"]}`, thunderdome.ErrOrganizationRoleNotFound, http.StatusNotFound, one, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stub := &organizationUserRoleStub{err: test.err}
			s := &Service{OrganizationRoleDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(test.body))
			r.SetPathValue("orgId", orgID)
			r.SetPathValue("userId", orgID)
			w := httptest.NewRecorder()

			s.handleOrganizationUserRolesSet()(w, r)

			assert.Equal(t, test.status, w.Code)
			assert.Equal(t, test.called, stub.called)
			assert.Equal(t, test.primary, stub.primary)
		})
	}
}
