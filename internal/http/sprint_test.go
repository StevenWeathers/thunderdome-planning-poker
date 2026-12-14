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

type sprintStub struct {
	WorkItemDataSvc
	err        error
	input      thunderdome.SprintInput
	unfinished string
	sprintID   string
	itemIDs    []string
	afterID    string
	statusID   string
}

func (s *sprintStub) ListSprints(context.Context, string, string) ([]*thunderdome.Sprint, error) {
	return []*thunderdome.Sprint{}, s.err
}

func (s *sprintStub) GetSprint(context.Context, string, string) (*thunderdome.Sprint, error) {
	return &thunderdome.Sprint{}, s.err
}

func (s *sprintStub) CreateSprint(_ context.Context, _ string, _ string, input thunderdome.SprintInput,
) (*thunderdome.Sprint, error) {
	s.input = input
	return &thunderdome.Sprint{}, s.err
}

func (s *sprintStub) UpdateSprint(_ context.Context, _ string, _ string, input thunderdome.SprintInput,
) (*thunderdome.Sprint, error) {
	s.input = input
	return &thunderdome.Sprint{}, s.err
}

func (s *sprintStub) DeleteSprint(context.Context, string, string, string) error { return s.err }

func (s *sprintStub) StartSprint(context.Context, string, string, string, string) error { return s.err }

func (s *sprintStub) CompleteSprint(_ context.Context, _ string, _ string, _ string, unfinished string,
	target string,
) error {
	s.unfinished, s.sprintID = unfinished, target
	return s.err
}

func (s *sprintStub) DropSprint(_ context.Context, _ string, _ string, _ string, statusID string,
) ([]*thunderdome.SprintDropItem, error) {
	s.unfinished, s.statusID = "drop", statusID
	return []*thunderdome.SprintDropItem{{ItemKey: "APP-1"}}, s.err
}

func (s *sprintStub) GetSprintDropPreview(context.Context, string, string) (*thunderdome.SprintDropPreview, error) {
	return &thunderdome.SprintDropPreview{}, s.err
}

func (s *sprintStub) ListSprintReport(context.Context, string, string) ([]*thunderdome.SprintReportItem, error) {
	return []*thunderdome.SprintReportItem{}, s.err
}

func (s *sprintStub) ReopenSprint(context.Context, string, string, string) error { return s.err }

func (s *sprintStub) SetItemsSprint(_ context.Context, _ string, _ string, itemIDs []string, sprintID string, _ bool,
	afterID string, _ string,
) error {
	s.itemIDs, s.sprintID, s.afterID = itemIDs, sprintID, afterID
	return s.err
}

func TestSprintHandlers(t *testing.T) {
	validate = validator.New()
	ids := `"itemIds":["` + scopeLookupID + `"]`

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		err     error
		status  int
		check   func(*testing.T, *sprintStub)
	}{
		{name: "creates with tidied values", handler: (*Service).handleProjectSprintCreate,
			body: `{"name":"  Sprint   2 ","goal":" ship "}`, status: http.StatusOK,
			check: func(t *testing.T, s *sprintStub) {
				assert.Equal(t, "Sprint 2", s.input.Name)
				assert.Equal(t, "ship", s.input.Goal)
			}},
		{name: "needs a name", handler: (*Service).handleProjectSprintCreate, body: `{"name":" "}`,
			status: http.StatusBadRequest},
		{name: "dates in order", handler: (*Service).handleProjectSprintUpdate,
			body: `{"name":"a","startDate":"2027-02-01","endDate":"2027-01-01"}`, status: http.StatusBadRequest},
		{name: "starting needs dates", handler: (*Service).handleProjectSprintStart, body: `{"startDate":"2027-01-01"}`,
			status: http.StatusBadRequest},
		{name: "another is running", handler: (*Service).handleProjectSprintStart,
			body: `{"startDate":"2027-01-01","endDate":"2027-01-14"}`, err: thunderdome.ErrSprintActive,
			status: http.StatusConflict},
		{name: "completes to the backlog", handler: (*Service).handleProjectSprintComplete,
			body: `{"unfinished":"backlog"}`, status: http.StatusOK,
			check: func(t *testing.T, s *sprintStub) { assert.Equal(t, "backlog", s.unfinished) }},
		{name: "unfinished items can't stay", handler: (*Service).handleProjectSprintComplete,
			body: `{"unfinished":"keep"}`, status: http.StatusBadRequest},
		{name: "moving needs somewhere to go", handler: (*Service).handleProjectSprintComplete,
			body: `{"unfinished":"move"}`, status: http.StatusBadRequest},
		{name: "drops with a status", handler: (*Service).handleProjectSprintComplete,
			body: `{"unfinished":"drop","statusId":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *sprintStub) { assert.Equal(t, scopeLookupID, s.statusID) }},
		{name: "dropping needs a status", handler: (*Service).handleProjectSprintComplete,
			body: `{"unfinished":"drop"}`, status: http.StatusBadRequest},
		{name: "previews a drop", handler: (*Service).handleGetProjectSprintDropPreview, status: http.StatusOK},
		{name: "only the active sprint can be dropped", handler: (*Service).handleGetProjectSprintDropPreview,
			err: thunderdome.ErrSprintNotActive, status: http.StatusConflict},
		{name: "missing sprint", handler: (*Service).handleGetProjectSprint, err: thunderdome.ErrSprintNotFound,
			status: http.StatusNotFound},
		{name: "reopens", handler: (*Service).handleProjectSprintReopen, status: http.StatusOK},
		{name: "only a completed sprint reopens", handler: (*Service).handleProjectSprintReopen,
			err: thunderdome.ErrSprintNotCompleted, status: http.StatusConflict},
		{name: "reports a completed sprint", handler: (*Service).handleGetProjectSprintReport, status: http.StatusOK},
		{name: "nothing to report until completed", handler: (*Service).handleGetProjectSprintReport,
			err: thunderdome.ErrSprintNotCompleted, status: http.StatusConflict},
		{name: "places an item in a sprint", handler: (*Service).handleProjectItemSprint,
			body:   `{` + ids + `,"sprintId":"` + scopeLookupID + `","afterId":"` + scopeLookupID + `"}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *sprintStub) {
				assert.Equal(t, scopeLookupID, s.sprintID)
				assert.Equal(t, scopeLookupID, s.afterID)
			}},
		{name: "completed sprint takes nothing", handler: (*Service).handleProjectItemSprint, body: `{` + ids + `}`,
			err: thunderdome.ErrSprintCompleted, status: http.StatusConflict},
		{name: "needs items", handler: (*Service).handleProjectItemSprint, body: `{"itemIds":[]}`,
			status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &sprintStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, contextKeyUserType, thunderdome.RegisteredUserType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("sprintId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

// members run sprints, only deleting one is for admins
func TestSprintRoutes(t *testing.T) {
	validate = validator.New()
	base := "/api/projects/" + scopeProjectID
	sprint := base + "/sprints/" + scopeLookupID
	body := `{"name":"a","startDate":"2027-01-01","endDate":"2027-01-14","unfinished":"backlog","itemIds":["` +
		scopeLookupID + `"]}`
	routes := []struct {
		method, path string
		admin        bool
	}{
		{http.MethodGet, base + "/sprints", false},
		{http.MethodPost, base + "/sprints", false},
		{http.MethodGet, sprint, false},
		{http.MethodPut, sprint, false},
		{http.MethodPost, sprint + "/start", false},
		{http.MethodPost, sprint + "/complete", false},
		{http.MethodPost, sprint + "/reopen", false},
		{http.MethodGet, sprint + "/report", false},
		{http.MethodGet, sprint + "/drop-preview", false},
		{http.MethodGet, sprint + "/capacity", false},
		{http.MethodPut, sprint + "/capacity/" + ownerUserID, false},
		{http.MethodDelete, sprint + "/capacity/" + ownerUserID, false},
		{http.MethodPut, base + "/item-sprint", false},
		{http.MethodDelete, sprint, true},
	}

	for name, member := range map[string]bool{"member": true, "outsider": false} {
		handler := New(Service{
			Config:            &Config{FeatureProject: true},
			Logger:            otelzap.New(zap.NewNop()),
			Cookie:            routeCookieStub{},
			AuthDataSvc:       routeAuthStub{},
			AlertDataSvc:      routeAlertStub{},
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
			ProjectDataSvc:    routeProjectStub{member: member},
			WorkItemDataSvc:   &sprintStub{},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		for _, route := range routes {
			t.Run(name+" "+route.method+" "+route.path, func(t *testing.T) {
				want := http.StatusOK
				if !member || route.admin {
					want = http.StatusForbidden
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(route.method, route.path, strings.NewReader(body)))
				assert.Equal(t, want, rec.Code, rec.Body.String())
			})
		}
	}
}
