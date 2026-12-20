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

type organizationStructureStub struct {
	OrganizationRoleDataSvc
	enabled bool
	err     error
	called  bool
}

func (s *organizationStructureStub) OrganizationStructureSettings(context.Context, string) (*thunderdome.OrganizationStructureSettings, error) {
	return &thunderdome.OrganizationStructureSettings{Enabled: s.enabled}, nil
}

func (s *organizationStructureStub) OrganizationReportingAdd(context.Context, string, string, []string, string, string, bool, ...string) error {
	s.called = true
	return s.err
}

func TestHandleOrganizationReportingAdd(t *testing.T) {
	const id = "4d1f9b0e-6f0f-4a57-8a43-0d0a3f7c2b11"
	valid := `{"userIds":["` + id + `"],"leadId":"` + id + `","roleId":"` + id + `"}`

	tests := []struct {
		name    string
		enabled bool
		body    string
		err     error
		status  int
		called  bool
	}{
		{"adds links", true, valid, nil, http.StatusOK, true},
		{"needs someone to link", true, `{"userIds":[],"leadId":"` + id + `","roleId":"` + id + `"}`, nil, http.StatusBadRequest, false},
		{"needs a role", true, `{"userIds":["` + id + `"],"leadId":"` + id + `"}`, nil, http.StatusBadRequest, false},
		{"reports a loop", true, valid, thunderdome.ErrOrganizationReportingLoop, http.StatusConflict, true},
		{"reports a self link", true, valid, thunderdome.ErrOrganizationReportingSelf, http.StatusBadRequest, true},
		{"reports a lead without the role", true, valid, thunderdome.ErrOrganizationLeadWithoutRole, http.StatusBadRequest, true},
		{"refuses while switched off", false, valid, nil, http.StatusForbidden, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stub := &organizationStructureStub{enabled: test.enabled, err: test.err}
			s := &Service{OrganizationRoleDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			r.SetPathValue("orgId", id)
			w := httptest.NewRecorder()

			s.OrgStructureEnabled(s.handleOrganizationReportingAdd())(w, r)

			assert.Equal(t, test.status, w.Code)
			assert.Equal(t, test.called, stub.called)
		})
	}
}
