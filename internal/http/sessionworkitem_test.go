package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-playground/validator/v10"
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

type sessionNotifierStub struct{ told []string }

func (n *sessionNotifierStub) IssueLinksChanged(string) {}

func (n *sessionNotifierStub) SessionWorkItemsChanged(id string) { n.told = append(n.told, id) }

func sessionRequest(method string, body string, userType string) *http.Request {
	ctx := context.WithValue(context.Background(), contextKeyUserID, sessionTestUser)
	ctx = context.WithValue(ctx, contextKeyUserType, userType)
	req := httptest.NewRequestWithContext(ctx, method, "/", strings.NewReader(body))
	req.SetPathValue("retroId", sessionTestRetroID)
	req.SetPathValue("actionId", sessionTestActionID)

	return req
}

func TestSessionWorkItemHandlers(t *testing.T) {
	validate = validator.New()
	session := func(notifier issueNotifier) issueSession {
		return issueSession{
			kind: thunderdome.IssueTargetRetroAction, sessionID: "retroId", recordID: "actionId", notifier: notifier,
			routeTitle: "retro",
		}
	}
	service := func(stub *sessionWorkItemStub, member bool) *Service {
		return &Service{
			Config: &Config{PathPrefix: "/base"}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub,
			ProjectDataSvc: routeProjectStub{member: member},
		}
	}

	t.Run("work items are read as the person asking may see them", func(t *testing.T) {
		stub := &sessionWorkItemStub{}
		rec := httptest.NewRecorder()

		service(stub, true).handleGetSessionWorkItems(session(&sessionNotifierStub{}))(rec, sessionRequest(http.MethodGet, "", ""))

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, thunderdome.ItemViewer{UserID: sessionTestUser}, stub.viewer)
		assert.Contains(t, rec.Body.String(), `"restricted":true`)
	})

	t.Run("a global admin reads as one", func(t *testing.T) {
		stub := &sessionWorkItemStub{}
		rec := httptest.NewRecorder()

		service(stub, true).handleGetSessionWorkItems(session(&sessionNotifierStub{}))(
			rec, sessionRequest(http.MethodGet, "", thunderdome.AdminUserType))

		assert.Equal(t, thunderdome.ItemViewer{UserID: sessionTestUser, IsAdmin: true}, stub.viewer)
	})

	t.Run("a work item is made in a project the person belongs to, and everyone is told", func(t *testing.T) {
		stub := &sessionWorkItemStub{}
		notifier := &sessionNotifierStub{}
		rec := httptest.NewRecorder()

		service(stub, true).handleCreateSessionWorkItem(session(notifier))(
			rec, sessionRequest(http.MethodPost, `{"projectId":"`+sessionTestProject+`"}`, ""))

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, sessionTestProject, stub.project)
		assert.Equal(t, "/base", stub.prefix)
		assert.Equal(t, thunderdome.IssueTarget{
			Kind: thunderdome.IssueTargetRetroAction, SessionID: sessionTestRetroID, RecordID: sessionTestActionID,
		}, stub.created)
		assert.Equal(t, []string{sessionTestRetroID}, notifier.told)
	})

	t.Run("a project the person doesn't belong to is refused before anything is made", func(t *testing.T) {
		stub := &sessionWorkItemStub{}
		notifier := &sessionNotifierStub{}
		rec := httptest.NewRecorder()

		service(stub, false).handleCreateSessionWorkItem(session(notifier))(
			rec, sessionRequest(http.MethodPost, `{"projectId":"`+sessionTestProject+`"}`, ""))

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Empty(t, stub.project)
		assert.Empty(t, notifier.told)
	})

	t.Run("bad requests are refused", func(t *testing.T) {
		for name, body := range map[string]string{
			"not json":       `project`,
			"no project":     `{}`,
			"not an ID":      `{"projectId":"nope"}`,
			"an empty ID":    `{"projectId":""}`,
			"an ID of other": `{"projectId":42}`,
		} {
			t.Run(name, func(t *testing.T) {
				stub := &sessionWorkItemStub{}
				rec := httptest.NewRecorder()

				service(stub, true).handleCreateSessionWorkItem(session(&sessionNotifierStub{}))(
					rec, sessionRequest(http.MethodPost, body, ""))

				assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
				assert.Empty(t, stub.project)
			})
		}
	})

	t.Run("failures say what went wrong, and no one is told", func(t *testing.T) {
		for err, status := range map[error]int{
			thunderdome.ErrSessionWorkItemExists: http.StatusConflict,
			thunderdome.ErrSessionRecordNotFound: http.StatusNotFound,
			thunderdome.ErrItemInvalid:           http.StatusBadRequest,
		} {
			stub := &sessionWorkItemStub{err: err}
			notifier := &sessionNotifierStub{}
			rec := httptest.NewRecorder()

			service(stub, true).handleCreateSessionWorkItem(session(notifier))(
				rec, sessionRequest(http.MethodPost, `{"projectId":"`+sessionTestProject+`"}`, ""))

			assert.Equal(t, status, rec.Code, err.Error())
			assert.Empty(t, notifier.told)
		}
	})

	t.Run("a link is taken away, and everyone is told", func(t *testing.T) {
		stub := &sessionWorkItemStub{}
		notifier := &sessionNotifierStub{}
		rec := httptest.NewRecorder()

		service(stub, true).handleUnlinkSessionWorkItem(session(notifier))(rec, sessionRequest(http.MethodDelete, "", ""))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, sessionTestActionID, stub.unlinked.RecordID)
		assert.Equal(t, []string{sessionTestRetroID}, notifier.told)

		stub = &sessionWorkItemStub{err: thunderdome.ErrSessionWorkItemNotFound}
		notifier = &sessionNotifierStub{}
		rec = httptest.NewRecorder()
		service(stub, true).handleUnlinkSessionWorkItem(session(notifier))(rec, sessionRequest(http.MethodDelete, "", ""))
		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Empty(t, notifier.told)
	})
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
			Config:            &Config{FeatureProject: project, FeatureRetro: retro},
			Logger:            otelzap.New(zap.NewNop()),
			Cookie:            routeCookieStub{},
			AuthDataSvc:       routeAuthStub{},
			AlertDataSvc:      routeAlertStub{},
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      sessionRetroStub{},
			TeamDataSvc:       &viewerTeamStub{},
			StoryboardDataSvc: routeStoryboardStub{},
			ProjectDataSvc:    routeProjectStub{member: true},
			WorkItemDataSvc:   &sessionWorkItemStub{},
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
