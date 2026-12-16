package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type reportStub struct {
	WorkItemDataSvc
	err    error
	offset int
	days   int
	typeID string
}

func (s *reportStub) GetSprintBurndown(_ context.Context, _ string, _ string, offset int,
) (*thunderdome.SprintBurndown, error) {
	s.offset = offset
	return &thunderdome.SprintBurndown{}, s.err
}

func (s *reportStub) ListVelocity(context.Context, string, string) ([]*thunderdome.SprintVelocity, error) {
	return []*thunderdome.SprintVelocity{}, s.err
}

func (s *reportStub) ListCycleTimes(_ context.Context, _ string, days int, typeID string,
) ([]*thunderdome.CycleTimeItem, error) {
	s.days, s.typeID = days, typeID
	return []*thunderdome.CycleTimeItem{}, s.err
}

func (s *reportStub) GetCumulativeFlow(_ context.Context, _ string, days int, typeID string, offset int,
) (*thunderdome.CumulativeFlow, error) {
	s.days, s.typeID, s.offset = days, typeID, offset
	return &thunderdome.CumulativeFlow{}, s.err
}

func (s *reportStub) GetCreatedResolved(_ context.Context, _ string, days int, typeID string, offset int,
) (*thunderdome.CreatedResolved, error) {
	s.days, s.typeID, s.offset = days, typeID, offset
	return &thunderdome.CreatedResolved{}, s.err
}

func (s *reportStub) GetReleaseBurnup(_ context.Context, _ string, _ string, offset int,
) (*thunderdome.ReleaseBurnup, error) {
	s.offset = offset
	return &thunderdome.ReleaseBurnup{}, s.err
}

func (s *reportStub) GetCardAges(context.Context, string) (*thunderdome.CardAges, error) {
	return &thunderdome.CardAges{}, s.err
}

func TestReportHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		query   string
		err     error
		status  int
		check   func(*testing.T, *reportStub)
	}{
		{name: "takes the viewer's offset", handler: (*Service).handleGetProjectSprintBurndown, query: "offset=-420",
			status: http.StatusOK,
			check:  func(t *testing.T, s *reportStub) { assert.Equal(t, -420, s.offset) }},
		{name: "no such time zone", handler: (*Service).handleGetProjectSprintBurndown, query: "offset=900",
			status: http.StatusBadRequest},
		{name: "not started yet", handler: (*Service).handleGetProjectSprintBurndown,
			err: thunderdome.ErrSprintNotActive, status: http.StatusConflict},
		{name: "velocity", handler: (*Service).handleGetProjectVelocity, status: http.StatusOK},
		{name: "card ages", handler: (*Service).handleGetProjectCardAges, status: http.StatusOK},
		{name: "looks back 90 days", handler: (*Service).handleGetProjectCycleTime, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) { assert.Equal(t, 90, s.days) }},
		{name: "filters by type", handler: (*Service).handleGetProjectCycleTime,
			query: "days=30&typeId=" + scopeLookupID, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) {
				assert.Equal(t, 30, s.days)
				assert.Equal(t, scopeLookupID, s.typeID)
			}},
		{name: "flow looks back 90 days", handler: (*Service).handleGetProjectCumulativeFlow, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) { assert.Equal(t, 90, s.days) }},
		{name: "flow takes the type and offset", handler: (*Service).handleGetProjectCumulativeFlow,
			query: "days=180&offset=60&typeId=" + scopeLookupID, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) {
				assert.Equal(t, 180, s.days)
				assert.Equal(t, 60, s.offset)
				assert.Equal(t, scopeLookupID, s.typeID)
			}},
		{name: "flow only the periods offered", handler: (*Service).handleGetProjectCumulativeFlow, query: "days=7",
			status: http.StatusBadRequest},
		{name: "flow no such time zone", handler: (*Service).handleGetProjectCumulativeFlow, query: "offset=900",
			status: http.StatusBadRequest},
		{name: "created and resolved", handler: (*Service).handleGetProjectCreatedResolved, query: "days=30",
			status: http.StatusOK, check: func(t *testing.T, s *reportStub) { assert.Equal(t, 30, s.days) }},
		{name: "created and resolved type must be an id", handler: (*Service).handleGetProjectCreatedResolved,
			query: "typeId=bug", status: http.StatusBadRequest},
		{name: "release burnup", handler: (*Service).handleGetProjectReleaseBurnup, query: "offset=-300",
			status: http.StatusOK, check: func(t *testing.T, s *reportStub) { assert.Equal(t, -300, s.offset) }},
		{name: "release burnup no such release", handler: (*Service).handleGetProjectReleaseBurnup,
			err: thunderdome.ErrReleaseNotFound, status: http.StatusNotFound},
		{name: "only the periods offered", handler: (*Service).handleGetProjectCycleTime, query: "days=7",
			status: http.StatusBadRequest},
		{name: "type must be an id", handler: (*Service).handleGetProjectCycleTime, query: "typeId=bug",
			status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &reportStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/?"+tt.query, nil)
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("sprintId", scopeLookupID)
			req.SetPathValue("releaseId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

func TestReportRoutes(t *testing.T) {
	validate = validator.New()
	base := "/api/projects/" + scopeProjectID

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
			WorkItemDataSvc:   &reportStub{},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		want := http.StatusOK
		if !member {
			want = http.StatusForbidden
		}
		for _, path := range []string{"/sprints/" + scopeLookupID + "/burndown", "/velocity", "/cycle-time", "/card-ages",
			"/cumulative-flow", "/created-resolved", "/releases/" + scopeLookupID + "/burnup"} {
			t.Run(name+" "+path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+path, nil))
				assert.Equal(t, want, rec.Code, rec.Body.String())
			})
		}
	}
}
