package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type sprintStub struct {
	extend []thunderdome.SprintExtension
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
	target string, extend ...thunderdome.SprintExtension,
) ([]*thunderdome.SprintDropItem, error) {
	s.unfinished, s.sprintID, s.extend = unfinished, target, extend
	return nil, s.err
}

func (s *sprintStub) DropSprint(_ context.Context, _ string, _ string, _ string, statusID string,
	_ ...thunderdome.SprintExtension,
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
		{name: "extends a bet", handler: (*Service).handleProjectSprintComplete,
			body: `{"unfinished":"backlog","extend":[{"itemId":"` + scopeLookupID + `","targetSprintId":"` +
				scopeLookupID + `"}]}`, status: http.StatusOK,
			check: func(t *testing.T, s *sprintStub) { assert.Len(t, s.extend, 1) }},
		{name: "extending needs somewhere to go", handler: (*Service).handleProjectSprintComplete,
			body:   `{"unfinished":"backlog","extend":[{"itemId":"` + scopeLookupID + `"}]}`,
			status: http.StatusBadRequest},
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
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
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
