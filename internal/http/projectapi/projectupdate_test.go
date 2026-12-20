package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectUpdateStub struct {
	ProjectDataSvc
	before   []*thunderdome.ProjectUpdate
	err      error
	input    thunderdome.ProjectUpdateInput
	admins   bool
	deleted  string
	watching bool
	watch    bool
}

func (p *projectUpdateStub) ListProjectUpdates(context.Context, string) ([]*thunderdome.ProjectUpdate, error) {
	return p.before, p.err
}

func (p *projectUpdateStub) CreateProjectUpdate(_ context.Context, _ string, _ string, input thunderdome.ProjectUpdateInput,
) (*thunderdome.ProjectUpdate, error) {
	p.input = input
	return &thunderdome.ProjectUpdate{ID: "u1", Health: input.Health, Body: input.Body}, p.err
}

func (p *projectUpdateStub) DeleteProjectUpdate(_ context.Context, _ string, updateID string) error {
	p.deleted = updateID
	return p.err
}

func (p *projectUpdateStub) ProjectUpdateAudience(_ context.Context, _ string, admins bool) ([]string, error) {
	p.admins = admins
	return []string{"u2"}, nil
}

func (p *projectUpdateStub) IsProjectWatched(context.Context, string, string) (bool, error) {
	return p.watching, nil
}

func (p *projectUpdateStub) SetProjectWatch(_ context.Context, _ string, _ string, watching bool) error {
	p.watch = watching
	return nil
}

type projectNoticeStub struct {
	NotificationDataSvc
	health string
	users  []string
}

func (n *projectNoticeStub) NotifyProjectUpdate(_ context.Context, _ string, _ string, health string, users []string) error {
	n.health, n.users = health, users
	return nil
}

func updateService(stub *projectUpdateStub, notices *projectNoticeStub) *Service {
	return &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), ProjectDataSvc: stub, NotificationDataSvc: notices}
}

func TestProjectUpdatePost(t *testing.T) {
	path := map[string]string{"projectId": testProjectID}
	post := func(svc *Service, body string) *httptest.ResponseRecorder {
		return serveProject(svc.handleProjectUpdatePost(), http.MethodPost, body, "REGISTERED", "ADMIN", path)
	}

	t.Run("tidies the note and tells those who follow it", func(t *testing.T) {
		stub, notices := &projectUpdateStub{before: []*thunderdome.ProjectUpdate{{Health: "on_track"}}}, &projectNoticeStub{}
		rec := post(updateService(stub, notices), `{"health":" at_risk ","body":"  late  "}`)

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, thunderdome.ProjectUpdateInput{Health: "at_risk", Body: "late"}, stub.input)
		assert.True(t, stub.admins, "the health changed")
		assert.Equal(t, "at_risk", notices.health)
		assert.Equal(t, []string{"u2"}, notices.users)
	})

	for name, tt := range map[string]struct {
		before []*thunderdome.ProjectUpdate
		health string
		admins bool
	}{
		"a first update saying all is well is no news to admins": {nil, "on_track", false},
		"a first update that isn't is":                           {nil, "on_hold", true},
		"the same health again is no news to admins":             {[]*thunderdome.ProjectUpdate{{Health: "completed"}}, "completed", false},
		"back on track is":                                       {[]*thunderdome.ProjectUpdate{{Health: "cancelled"}}, "on_track", true},
	} {
		t.Run(name, func(t *testing.T) {
			stub := &projectUpdateStub{before: tt.before}
			post(updateService(stub, &projectNoticeStub{}), `{"health":"`+tt.health+`"}`)
			assert.Equal(t, tt.admins, stub.admins)
		})
	}

	for name, body := range map[string]string{
		"an unknown health":       `{"health":"great"}`,
		"no health":               `{"body":"hi"}`,
		"a note that is too long": `{"health":"on_track","body":"` + strings.Repeat("a", thunderdome.ProjectUpdateMaxLength+1) + `"}`,
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			stub, notices := &projectUpdateStub{}, &projectNoticeStub{}
			rec := post(updateService(stub, notices), body)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.Empty(t, stub.input.Health)
			assert.Empty(t, notices.health)
		})
	}

	t.Run("a missing project is not found", func(t *testing.T) {
		rec := post(updateService(&projectUpdateStub{err: thunderdome.ErrProjectNotFound}, &projectNoticeStub{}), `{"health":"on_track"}`)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestProjectUpdateDeleteAndWatch(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "updateId": testEntityID}

	t.Run("deletes an update", func(t *testing.T) {
		stub := &projectUpdateStub{}
		rec := serveProject(updateService(stub, nil).handleProjectUpdateDelete(), http.MethodDelete, "", "REGISTERED", "ADMIN", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, testEntityID, stub.deleted)
	})

	t.Run("an update that isn't there is not found", func(t *testing.T) {
		stub := &projectUpdateStub{err: thunderdome.ErrProjectUpdateNotFound}
		rec := serveProject(updateService(stub, nil).handleProjectUpdateDelete(), http.MethodDelete, "", "REGISTERED", "ADMIN", path)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("watches and stops", func(t *testing.T) {
		stub := &projectUpdateStub{watching: true}
		svc := updateService(stub, nil)

		rec := serveProject(svc.handleGetProjectWatch(), http.MethodGet, "", "REGISTERED", "VIEWER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"watching":true`)

		serveProject(svc.handleProjectWatch(true), http.MethodPut, "", "REGISTERED", "VIEWER", path)
		assert.True(t, stub.watch)
		serveProject(svc.handleProjectWatch(false), http.MethodDelete, "", "REGISTERED", "VIEWER", path)
		assert.False(t, stub.watch)
	})

	t.Run("lists the updates", func(t *testing.T) {
		stub := &projectUpdateStub{before: []*thunderdome.ProjectUpdate{{ID: "u9", Health: "on_hold"}}}
		rec := serveProject(updateService(stub, nil).handleGetProjectUpdates(), http.MethodGet, "", "REGISTERED", "VIEWER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"on_hold"`)
	})
}
