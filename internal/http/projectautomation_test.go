package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type automationStub struct {
	WorkItemDataSvc
	err   error
	saved []thunderdome.ProjectAutomation
}

func (s *automationStub) GetProjectAutomation(context.Context, string) (thunderdome.ProjectAutomation, error) {
	return thunderdome.ProjectAutomation{CloseParentWhenDone: true}, s.err
}

func (s *automationStub) SetProjectAutomation(_ context.Context, _ string, automation thunderdome.ProjectAutomation,
) error {
	s.saved = append(s.saved, automation)
	return s.err
}

func automationHandler(role string, stub *automationStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  codeLinkProjectStub{role: role},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestProjectAutomationRoutes(t *testing.T) {
	path := "/api/projects/" + scopeProjectID + "/automation"
	body := `{"archiveDoneAfterDays":30,"closeParentWhenDone":true,"defaultAssigneeId":"` + scopeLookupID + `"}`

	tests := []struct {
		name   string
		method string
		body   string
		role   string
		err    error
		status int
		saved  int
	}{
		{"a member reads", http.MethodGet, "", "MEMBER", nil, http.StatusOK, 0},
		{"a viewer reads", http.MethodGet, "", "VIEWER", nil, http.StatusOK, 0},
		{"an outsider doesn't", http.MethodGet, "", "", nil, http.StatusForbidden, 0},
		{"an admin sets", http.MethodPut, body, "ADMIN", nil, http.StatusOK, 1},
		{"a member can't set", http.MethodPut, body, "MEMBER", nil, http.StatusForbidden, 0},
		{"everything off", http.MethodPut, `{"archiveDoneAfterDays":null}`, "ADMIN", nil, http.StatusOK, 1},
		{"too many days", http.MethodPut, `{"archiveDoneAfterDays":366}`, "ADMIN", nil, http.StatusBadRequest, 0},
		{"no days", http.MethodPut, `{"archiveDoneAfterDays":0}`, "ADMIN", nil, http.StatusBadRequest, 0},
		{"an assignee that isn't an ID", http.MethodPut, `{"defaultAssigneeId":"x"}`, "ADMIN", nil,
			http.StatusBadRequest, 0},
		{"an assignee who can't be assigned", http.MethodPut, body, "ADMIN", thunderdome.ErrAutomationInvalid,
			http.StatusBadRequest, 1},
		{"bad JSON", http.MethodPut, "{", "ADMIN", nil, http.StatusBadRequest, 0},
		{"no such project", http.MethodGet, "", "ADMIN", thunderdome.ErrProjectNotFound, http.StatusNotFound, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &automationStub{err: tt.err}
			req := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			automationHandler(tt.role, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Len(t, stub.saved, tt.saved)
		})
	}
}
