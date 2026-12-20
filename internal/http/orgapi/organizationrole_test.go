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

type organizationRoleStub struct {
	OrganizationRoleDataSvc
	saved *thunderdome.OrganizationRole
	err   error
}

func (s *organizationRoleStub) OrganizationRoleCreate(_ context.Context, _ string, role *thunderdome.OrganizationRole) error {
	s.saved = role
	return s.err
}

func (s *organizationRoleStub) OrganizationRoleReorder(_ context.Context, _ string, _ string, _ []string) error {
	return s.err
}

func TestHandleOrganizationRoleCreate(t *testing.T) {
	const orgID = "4d1f9b0e-6f0f-4a57-8a43-0d0a3f7c2b11"
	body := func(name, kind, access string) string {
		return `{"name":"` + name + `","group":" Support ","kind":"` + kind + `","reviewAccess":"` + access + `"}`
	}

	tests := []struct {
		name   string
		body   string
		err    error
		status int
		saved  bool
	}{
		{"creates a role", body(" Coach ", "support", "direct"), nil, http.StatusOK, true},
		{"needs a name", body("   ", "reporting", "none"), nil, http.StatusBadRequest, false},
		{"refuses an unknown kind", body("Coach", "boss", "none"), nil, http.StatusBadRequest, false},
		{"refuses everyone below for support", body("Coach", "support", "all"), nil, http.StatusBadRequest, false},
		{"refuses a long name", body(strings.Repeat("a", 129), "reporting", "none"), nil, http.StatusBadRequest, false},
		{"refuses bad JSON", `{`, nil, http.StatusBadRequest, false},
		{"reports a duplicate", body("CTO", "reporting", "all"), thunderdome.ErrDuplicateOrganizationRole, http.StatusConflict, true},
		{"reports the limit", body("CTO", "reporting", "all"), thunderdome.ErrOrganizationRoleLimit, http.StatusConflict, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stub := &organizationRoleStub{err: test.err}
			s := &Service{OrganizationRoleDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			r.SetPathValue("orgId", orgID)
			w := httptest.NewRecorder()

			s.handleOrganizationRoleCreate()(w, r)

			assert.Equal(t, test.status, w.Code)
			assert.Equal(t, test.saved, stub.saved != nil)
			if test.status == http.StatusOK {
				assert.Equal(t, "Coach", stub.saved.Name)
				assert.Equal(t, "Support", stub.saved.Group)
				assert.Equal(t, orgID, stub.saved.OrganizationID)
			}
		})
	}
}

func TestHandleOrganizationRoleReorder(t *testing.T) {
	const orgID = "4d1f9b0e-6f0f-4a57-8a43-0d0a3f7c2b11"

	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"reorders", `{"roleIds":["` + orgID + `"]}`, http.StatusOK},
		{"needs roles", `{"roleIds":[]}`, http.StatusBadRequest},
		{"refuses repeats", `{"roleIds":["` + orgID + `","` + orgID + `"]}`, http.StatusBadRequest},
		{"refuses other values", `{"roleIds":["first"]}`, http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := &Service{OrganizationRoleDataSvc: &organizationRoleStub{}, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(test.body))
			r.SetPathValue("orgId", orgID)
			w := httptest.NewRecorder()

			s.handleOrganizationRoleReorder()(w, r)

			assert.Equal(t, test.status, w.Code)
		})
	}
}
