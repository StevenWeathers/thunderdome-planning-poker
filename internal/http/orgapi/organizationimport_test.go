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

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type organizationImportStub struct {
	OrganizationRoleDataSvc
	rows    int
	preview bool
}

func (s *organizationImportStub) OrganizationReportingImport(_ context.Context, _ string, _ string, rows []thunderdome.OrganizationReportingRow, preview bool) (*thunderdome.OrganizationImportResult, error) {
	s.rows, s.preview = len(rows), preview
	return &thunderdome.OrganizationImportResult{}, nil
}

func TestHandleOrganizationReportingImport(t *testing.T) {
	for _, tt := range []struct {
		name string
		body string
		want int
		rows int
	}{
		{"reads the file", "Email,Roles\na@x.io,CTO\n", http.StatusOK, 1},
		{"refuses a file without emails", "Name\nAda\n", http.StatusBadRequest, 0},
		{"refuses a file that is too large", strings.Repeat("x", thunderdome.OrganizationReportingImportMaxBytes+1), http.StatusRequestEntityTooLarge, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stub := &organizationImportStub{}
			s := &Service{OrganizationRoleDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodPost, "/import?preview=true", strings.NewReader(tt.body))
			r.SetPathValue("orgId", "5f0c2a52-9a53-4d5b-9c43-3b0d3b1b1c11")
			w := httptest.NewRecorder()

			s.handleOrganizationReportingImport()(w, r)

			assert.Equal(t, tt.want, w.Code)
			assert.Equal(t, tt.rows, stub.rows)
			assert.Equal(t, tt.rows > 0, stub.preview)
		})
	}
}

func TestReportingImportPath(t *testing.T) {
	assert.True(t, reportingImportPath("/p/api/organizations/abc/reporting-links/import", "/p"))
	assert.False(t, reportingImportPath("/p/api/organizations/abc/x/reporting-links/import", "/p"))
	assert.False(t, reportingImportPath("/p/api/organizations/abc/reporting-links", "/p"))
}
