package orgapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type credentialImportStub struct {
	CredentialDataSvc
	rows    []thunderdome.CredentialImportRow
	preview bool
}

func (s *credentialImportStub) OrganizationCredentialImport(_ context.Context, _, _ string, rows []thunderdome.CredentialImportRow, preview bool) (*thunderdome.ProfileImportResult, error) {
	s.rows, s.preview = rows, preview
	return &thunderdome.ProfileImportResult{Rows: len(rows), Errors: []thunderdome.OrganizationImportError{}}, nil
}

func TestHandleImportCredentialRecords(t *testing.T) {
	stub := &credentialImportStub{}
	s := &Service{CredentialDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
	file := "Email,Certification,Earned,Link\n" +
		"a@example.com,CKA,2024-01-02,\n" +
		"a@example.com,,2024-01-02,\n" +
		"a@example.com,CKA,02/01/2024,\n" +
		"a@example.com,CKA,,javascript:alert(1)\n"
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(file))
	req.SetPathValue("orgId", profileTestOrgID)
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, directoryTestUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
	w := httptest.NewRecorder()

	s.handleImportCredentialRecords()(w, req.WithContext(ctx))

	require.Equal(t, http.StatusOK, w.Code)
	var response struct {
		Data thunderdome.ProfileImportResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, 4, response.Data.Rows)
	assert.Equal(t, []thunderdome.OrganizationImportError{
		{Row: 3, Code: thunderdome.ImportInvalidValue, Value: "Certification"},
		{Row: 4, Code: thunderdome.ImportInvalidValue, Value: "Earned"},
		{Row: 5, Code: thunderdome.ImportInvalidValue, Value: "Link"},
	}, response.Data.Errors)
	assert.Len(t, stub.rows, 1)
	assert.True(t, stub.preview, "a file with errors must not be saved")
}

func TestIsProfileImport(t *testing.T) {
	tests := []struct {
		method, path string
		want         bool
	}{
		{http.MethodPost, "/td/api/organizations/o1/skills/import", true},
		{http.MethodPost, "/td/api/organizations/o1/certification-records/import", true},
		{http.MethodPost, "/td/api/organizations/o1/skills", false},
		{http.MethodPut, "/td/api/organizations/o1/skills/import", false},
		{http.MethodPost, "/td/api/organizations/o1/teams/skills/import", false},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, IsProfileImport(httptest.NewRequest(tt.method, tt.path, nil), "/td"), tt.path)
	}
}
