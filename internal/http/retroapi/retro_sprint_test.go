package retroapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	sprintID     = "0b7a9f0e-1c1d-4a53-8d55-0d2a1c3b4e5f"
	sprintRetro  = "1c7a9f0e-1c1d-4a53-8d55-0d2a1c3b4e5f"
	ownProject   = "2d7a9f0e-1c1d-4a53-8d55-0d2a1c3b4e5f"
	otherProject = "3e7a9f0e-1c1d-4a53-8d55-0d2a1c3b4e5f"
)

// sprintProjects is a user's standing: the roles they have in projects, and those archived
type sprintProjects struct {
	roles    map[string]string
	archived map[string]bool
}

func (p sprintProjects) IsProjectArchived(_ context.Context, projectID string) (bool, error) {
	return p.archived[projectID], nil
}

func (p sprintProjects) IsUserProjectMember(_ context.Context, _, projectID string) (bool, string, error) {
	role, ok := p.roles[projectID]

	return ok, role, nil
}

type sprintDataStub struct {
	ProjectDataSvc
	// sprint is the one asked for, nil when it can't be picked
	sprint  *thunderdome.SprintChoice
	current *thunderdome.SprintChoice
	shown   bool
	choices []*thunderdome.SprintChoice
	set     []string
}

func (s *sprintDataStub) GetSprintChoice(context.Context, string) (*thunderdome.SprintChoice, error) {
	if s.sprint == nil {
		return nil, thunderdome.ErrSprintInvalid
	}

	return s.sprint, nil
}

func (s *sprintDataStub) GetRetroSprint(context.Context, string) (*thunderdome.SprintChoice, bool, error) {
	return s.current, s.shown, nil
}

func (s *sprintDataStub) SetRetroSprint(_ context.Context, retroID, projectID, sprint string) error {
	s.set = []string{retroID, projectID, sprint}

	return nil
}

func (s *sprintDataStub) ListSprintChoices(context.Context, string, string, string) ([]*thunderdome.SprintChoice, error) {
	return s.choices, nil
}

type sprintRetroStub struct {
	RetroDataSvc
	notFacilitator bool
}

func (s sprintRetroStub) RetroConfirmFacilitator(string, string) error {
	if s.notFacilitator {
		return errors.New("not a facilitator")
	}

	return nil
}

func sprintRequest(method, body string) *http.Request {
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, "session-user")
	ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)

	return httptest.NewRequestWithContext(ctx, method, "/", strings.NewReader(body))
}

func sprintService(data *sprintDataStub, projects sprintProjects, retros sprintRetroStub) *Service {
	logger := otelzap.New(zap.NewNop())

	return &Service{
		Guard:           &access.Guard{Logger: logger, Teams: openSessionStub{}, Projects: projects},
		Logger:          logger,
		ProjectsEnabled: true,
		ProjectDataSvc:  data,
		RetroDataSvc:    retros,
	}
}

func TestHandleRetroSprintSet(t *testing.T) {
	own := &thunderdome.SprintChoice{ID: sprintID, ProjectID: ownProject}
	theirs := &thunderdome.SprintChoice{ID: "other-sprint", ProjectID: otherProject}
	member := map[string]string{ownProject: "MEMBER"}
	pick := `{"sprintId":"` + sprintID + `"}`

	tests := []struct {
		name       string
		body       string
		sprint     *thunderdome.SprintChoice
		current    *thunderdome.SprintChoice
		roles      map[string]string
		archived   map[string]bool
		outsider   bool
		wantStatus int
		wantSet    []string
	}{
		{name: "a facilitator sets it", body: pick, sprint: own, roles: member, wantStatus: 200,
			wantSet: []string{sprintRetro, ownProject, sprintID}},
		{name: "only a facilitator", body: pick, sprint: own, roles: member, outsider: true, wantStatus: 403},
		{name: "not by a project viewer", body: pick, sprint: own,
			roles: map[string]string{ownProject: "VIEWER"}, wantStatus: 403},
		{name: "not without the project", body: pick, sprint: own, wantStatus: 403},
		{name: "a sprint that can't be picked", body: pick, roles: member, wantStatus: 400},
		{name: "clears it", body: `{"sprintId":""}`, current: own, roles: member, wantStatus: 200,
			wantSet: []string{sprintRetro, "", ""}},
		{name: "not off a project the user can't change", body: `{"sprintId":""}`, current: theirs, roles: member,
			wantStatus: 403},
		{name: "not moved off a project the user can't change", body: pick, sprint: own, current: theirs, roles: member,
			wantStatus: 403},
		{name: "not off an archived project", body: `{"sprintId":""}`, current: own, roles: member,
			archived: map[string]bool{ownProject: true}, wantStatus: 409},
		{name: "not a sprint ID", body: `{"sprintId":"nope"}`, roles: member, wantStatus: 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &sprintDataStub{sprint: tt.sprint, current: tt.current}
			s := sprintService(data, sprintProjects{roles: tt.roles, archived: tt.archived},
				sprintRetroStub{notFacilitator: tt.outsider})
			notified := false
			r := sprintRequest(http.MethodPut, tt.body)
			r.SetPathValue("retroId", sprintRetro)
			w := httptest.NewRecorder()

			s.handleRetroSprintSet(func(context.Context, string, string) { notified = true })(w, r)

			assert.Equal(t, tt.wantStatus, w.Code, w.Body.String())
			assert.Equal(t, tt.wantSet, data.set)
			assert.Equal(t, tt.wantSet != nil, notified)
		})
	}
}

func TestHandleRetroSprintGet(t *testing.T) {
	current := &thunderdome.SprintChoice{ID: sprintID, Name: "Sprint 4", ProjectID: ownProject}

	tests := []struct {
		name  string
		roles map[string]string
		shown bool
		want  bool
	}{
		{name: "told to those who can open the project", roles: map[string]string{ownProject: "VIEWER"}, shown: true,
			want: true},
		{name: "not to those who can't", shown: true},
		{name: "not while the project hides sprints", roles: map[string]string{ownProject: "MEMBER"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := sprintService(&sprintDataStub{current: current, shown: tt.shown}, sprintProjects{roles: tt.roles},
				sprintRetroStub{})
			r := sprintRequest(http.MethodGet, "")
			r.SetPathValue("retroId", sprintRetro)
			w := httptest.NewRecorder()

			s.handleRetroSprintGet()(w, r)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, tt.want, strings.Contains(w.Body.String(), "Sprint 4"), w.Body.String())
		})
	}
}

func TestHandleSprintChoices(t *testing.T) {
	data := &sprintDataStub{choices: []*thunderdome.SprintChoice{
		{ID: "1", Name: "writable", ProjectID: ownProject},
		{ID: "2", Name: "watched", ProjectID: otherProject},
	}}
	s := sprintService(data, sprintProjects{roles: map[string]string{ownProject: "MEMBER", otherProject: "VIEWER"}},
		sprintRetroStub{})
	r := sprintRequest(http.MethodGet, "")
	r.SetPathValue("userId", sprintRetro)
	w := httptest.NewRecorder()

	s.handleSprintChoices()(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "writable")
	assert.NotContains(t, w.Body.String(), "watched")
}

func TestHandleRetroNextWithSprint(t *testing.T) {
	own := &thunderdome.SprintChoice{ID: sprintID, ProjectID: ownProject}

	for role, want := range map[string]int{"MEMBER": http.StatusOK, "VIEWER": http.StatusForbidden} {
		t.Run(role, func(t *testing.T) {
			data := &sprintDataStub{sprint: own}
			retros := &retroNextStub{source: &thunderdome.Retro{Phase: "completed", Facilitators: []string{"session-user"}}}
			s := sprintService(data, sprintProjects{roles: map[string]string{ownProject: role}}, sprintRetroStub{})
			s.RetroDataSvc = retros
			r := sprintRequest(http.MethodPost, `{"retroName":"Next","sprintId":"`+sprintID+`"}`)
			r.SetPathValue("retroId", nextRetroID)
			w := httptest.NewRecorder()

			s.handleRetroNext()(w, r)

			assert.Equal(t, want, w.Code, w.Body.String())
			if want == http.StatusOK {
				assert.Equal(t, []string{"new-retro", ownProject, sprintID}, data.set)
			} else {
				assert.Nil(t, retros.created, "no retro is left behind")
			}
		})
	}
}
