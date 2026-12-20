package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	sessionTestRetroID  = "0f8fad5b-d9cb-469f-a165-70867728950e"
	sessionTestActionID = "1f8fad5b-d9cb-469f-a165-70867728950e"
	sessionTestProject  = "2f8fad5b-d9cb-469f-a165-70867728950e"
	sessionTestUser     = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
)

type sessionWorkItemStub struct {
	WorkItemDataSvc
	err      error
	created  thunderdome.IssueTarget
	project  string
	prefix   string
	unlinked thunderdome.IssueTarget
	viewer   thunderdome.ItemViewer
}

func (s *sessionWorkItemStub) CreateSessionWorkItem(_ context.Context, projectID string, _ string,
	target thunderdome.IssueTarget, pathPrefix string,
) (*thunderdome.SessionWorkItem, error) {
	s.created, s.project, s.prefix = target, projectID, pathPrefix
	return &thunderdome.SessionWorkItem{RecordID: target.RecordID, Item: thunderdome.LinkedItem{ItemKey: "APP-1"}}, s.err
}

func (s *sessionWorkItemStub) SessionWorkItems(_ context.Context, _ string, _ string, viewer thunderdome.ItemViewer,
) ([]*thunderdome.SessionWorkItem, error) {
	s.viewer = viewer
	return []*thunderdome.SessionWorkItem{
		{RecordID: sessionTestActionID, Item: thunderdome.LinkedItem{ItemKey: "APP-1", Restricted: true}},
	}, s.err
}

func (s *sessionWorkItemStub) UnlinkSessionWorkItem(_ context.Context, target thunderdome.IssueTarget) error {
	s.unlinked = target
	return s.err
}

type sessionRetroStub struct {
	RetroDataSvc
}

func (sessionRetroStub) CanUserAccessRetro(context.Context, string, string) (bool, error) {
	return true, nil
}

func TestSessionWorkItemRoutes(t *testing.T) {
	handler := func(retro, project bool) http.Handler {
		return New(Service{
			Config: &Config{FeatureProject: project, FeatureRetro: retro},
			Logger: otelzap.New(zap.NewNop()),
			Cookie: routeCookieStub{},
			AccountServices: AccountServices{
				AuthDataSvc:  routeAuthStub{},
				AlertDataSvc: routeAlertStub{},
			},
			TeamServices: TeamServices{TeamDataSvc: &viewerTeamStub{}},
			SessionServices: SessionServices{
				PokerDataSvc:      routePokerStub{},
				RetroDataSvc:      sessionRetroStub{},
				StoryboardDataSvc: routeStoryboardStub{},
			},
			ProjectServices: ProjectServices{
				ProjectDataSvc:  routeProjectStub{member: true},
				WorkItemDataSvc: &sessionWorkItemStub{},
			},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
	}
	path := "/api/retros/" + sessionTestRetroID + "/work-items"

	tests := []struct {
		name    string
		retro   bool
		project bool
		status  int
	}{
		{"read where retros and projects are on", true, true, http.StatusOK},
		{"not without projects", true, false, http.StatusNotFound},
		{"not without retros", false, true, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			handler(tt.retro, tt.project).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}
}
