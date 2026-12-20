package projectapi

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type troubleStub struct {
	projectStub
	orgID  string
	viewer string
	failed error
}

func (s *troubleStub) GetOrganizationProjectsInTrouble(_ context.Context, orgID string, viewerID string) ([]*thunderdome.TroubledProject, error) {
	s.orgID, s.viewer = orgID, viewerID

	return []*thunderdome.TroubledProject{{ID: testProjectID, Health: thunderdome.RoadmapHealthOffTrack}}, s.failed
}

func TestHandleGetOrganizationProjectsInTrouble(t *testing.T) {
	tests := []struct {
		name     string
		userType string
		orgID    string
		failed   error
		status   int
		viewer   string
	}{
		{"lists those the member can open", "REGISTERED", testEntityID, nil, http.StatusOK, testUserID},
		{"a global admin can open them all", thunderdome.AdminUserType, testEntityID, nil, http.StatusOK, ""},
		{"an invalid organization", "REGISTERED", "nope", nil, http.StatusBadRequest, ""},
		{"a failure", "REGISTERED", testEntityID, errors.New("boom"), http.StatusInternalServerError, testUserID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &troubleStub{failed: tt.failed}
			svc := projectService(nil)
			svc.ProjectDataSvc = stub
			rec := serveProject(svc.handleGetOrganizationProjectsInTrouble(), http.MethodGet, "", tt.userType, "MEMBER",
				map[string]string{"orgId": tt.orgID})

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.viewer, stub.viewer)
			if tt.status == http.StatusOK {
				assert.Equal(t, testEntityID, stub.orgID)
				assert.Contains(t, rec.Body.String(), `"health":"off_track"`)
			}
		})
	}
}
