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

type stubOrganizationPlace struct {
	OrganizationDataSvc
	err         error
	askedOrg    string
	askedMember string
}

func (s *stubOrganizationPlace) OrganizationPlace(_ context.Context, orgID string, userID string) (*thunderdome.OrganizationPlace, error) {
	s.askedOrg, s.askedMember = orgID, userID

	return &thunderdome.OrganizationPlace{Teams: []thunderdome.OrganizationPlaceGroup{{ID: "t1", Name: "alpha"}}}, s.err
}

func TestHandleGetOrganizationPlace(t *testing.T) {
	const orgID, userID = "7e4b6f0a-2f3a-4d2e-9d0b-1a2b3c4d5e6f", "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"

	tests := []struct {
		name     string
		orgID    string
		enabled  bool
		err      error
		status   int
		contains string
	}{
		{"gives the person asking their own place", orgID, true, nil, http.StatusOK, `"name":"alpha"`},
		{"refuses a bad organization ID", "nope", true, nil, http.StatusBadRequest, ""},
		{"refuses when organizations are off", orgID, false, nil, http.StatusBadRequest, "ORGANIZATIONS_DISABLED"},
		{"hides what went wrong", orgID, true, errors.New("secret detail"), http.StatusInternalServerError, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stubOrganizationPlace{err: tt.err}
			s := &Service{
				Config:              &Config{OrganizationsEnabled: tt.enabled},
				Logger:              otelzap.New(zap.NewNop()),
				OrganizationDataSvc: data,
			}
			req := httptest.NewRequest(http.MethodGet, "/api/organizations/"+tt.orgID+"/your-place", nil)
			req.SetPathValue("orgId", tt.orgID)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, userID))
			w := httptest.NewRecorder()

			s.handleGetOrganizationPlace()(w, req)

			assert.Equal(t, tt.status, w.Code)
			assert.Contains(t, w.Body.String(), tt.contains)
			assert.NotContains(t, w.Body.String(), "secret detail")
			if tt.status == http.StatusOK {
				assert.Equal(t, []string{orgID, userID}, []string{data.askedOrg, data.askedMember})
			}
		})
	}
}
