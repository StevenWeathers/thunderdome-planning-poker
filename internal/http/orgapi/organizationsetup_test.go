package orgapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type stubOrganizationSetup struct {
	OrganizationDataSvc
	err       error
	dismissed string
}

func (s *stubOrganizationSetup) OrganizationSetup(context.Context, string) (*thunderdome.OrganizationSetup, error) {
	return &thunderdome.OrganizationSetup{Teams: true}, s.err
}

func (s *stubOrganizationSetup) OrganizationSetupDismiss(_ context.Context, orgID string) error {
	s.dismissed = orgID

	return s.err
}

func TestHandleOrganizationSetup(t *testing.T) {
	const orgID = "7e4b6f0a-2f3a-4d2e-9d0b-1a2b3c4d5e6f"

	tests := []struct {
		name     string
		method   string
		orgID    string
		enabled  bool
		err      error
		status   int
		contains string
	}{
		{"gives the steps done", http.MethodGet, orgID, true, nil, http.StatusOK, `"teams":true`},
		{"dismisses", http.MethodDelete, orgID, true, nil, http.StatusOK, ""},
		{"refuses a bad organization ID", http.MethodGet, "nope", true, nil, http.StatusBadRequest, ""},
		{"refuses when organizations are off", http.MethodDelete, orgID, false, nil, http.StatusBadRequest, "ORGANIZATIONS_DISABLED"},
		{"hides what went wrong reading", http.MethodGet, orgID, true, errors.New("secret detail"), http.StatusInternalServerError, ""},
		{"hides what went wrong dismissing", http.MethodDelete, orgID, true, errors.New("secret detail"), http.StatusInternalServerError, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stubOrganizationSetup{err: tt.err}
			s := &Service{
				Config:              &Config{OrganizationsEnabled: tt.enabled},
				Logger:              otelzap.New(zap.NewNop()),
				OrganizationDataSvc: data,
			}
			req := httptest.NewRequest(tt.method, "/api/organizations/"+tt.orgID+"/setup-checklist", nil)
			req.SetPathValue("orgId", tt.orgID)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "u1"))
			w := httptest.NewRecorder()

			handler := s.handleGetOrganizationSetup()
			if tt.method == http.MethodDelete {
				handler = s.handleDismissOrganizationSetup()
			}
			handler(w, req)

			assert.Equal(t, tt.status, w.Code)
			assert.Contains(t, w.Body.String(), tt.contains)
			assert.NotContains(t, w.Body.String(), "secret detail")
			if tt.method == http.MethodDelete && tt.status == http.StatusOK {
				assert.Equal(t, orgID, data.dismissed)
			}
		})
	}
}
