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

type reportStub struct {
	WorkItemDataSvc
	err    error
	offset int
	filter thunderdome.ReportFilter
	input  thunderdome.ForecastInput
	debt   thunderdome.TechDebtReportFilter
}

func (s *reportStub) GetSprintBurndown(_ context.Context, _ string, _ string, offset int,
) (*thunderdome.SprintBurndown, error) {
	s.offset = offset
	return &thunderdome.SprintBurndown{}, s.err
}

func (s *reportStub) ListVelocity(context.Context, string, string) ([]*thunderdome.SprintVelocity, error) {
	return []*thunderdome.SprintVelocity{}, s.err
}

func (s *reportStub) ListCycleTimes(_ context.Context, _ string, filter thunderdome.ReportFilter,
) ([]*thunderdome.CycleTimeItem, error) {
	s.filter = filter
	return []*thunderdome.CycleTimeItem{}, s.err
}

func (s *reportStub) GetCumulativeFlow(_ context.Context, _ string, filter thunderdome.ReportFilter, offset int,
) (*thunderdome.CumulativeFlow, error) {
	s.filter, s.offset = filter, offset
	return &thunderdome.CumulativeFlow{}, s.err
}

func (s *reportStub) GetCreatedResolved(_ context.Context, _ string, filter thunderdome.ReportFilter, offset int,
) (*thunderdome.CreatedResolved, error) {
	s.filter, s.offset = filter, offset
	return &thunderdome.CreatedResolved{}, s.err
}

func (s *reportStub) GetForecast(_ context.Context, _ string, input thunderdome.ForecastInput,
) (*thunderdome.Forecast, error) {
	s.input = input
	return &thunderdome.Forecast{}, s.err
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
			check: func(t *testing.T, s *reportStub) { assert.Equal(t, 90, s.filter.Days) }},
		{name: "filters by type", handler: (*Service).handleGetProjectCycleTime,
			query: "days=30&typeId=" + scopeLookupID, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) {
				assert.Equal(t, 30, s.filter.Days)
				assert.Equal(t, scopeLookupID, s.filter.TypeID)
			}},
		{name: "flow looks back 90 days", handler: (*Service).handleGetProjectCumulativeFlow, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) { assert.Equal(t, 90, s.filter.Days) }},
		{name: "flow takes the type and offset", handler: (*Service).handleGetProjectCumulativeFlow,
			query: "days=180&offset=60&typeId=" + scopeLookupID, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) {
				assert.Equal(t, 180, s.filter.Days)
				assert.Equal(t, 60, s.offset)
				assert.Equal(t, scopeLookupID, s.filter.TypeID)
			}},
		{name: "flow only the periods offered", handler: (*Service).handleGetProjectCumulativeFlow, query: "days=7",
			status: http.StatusBadRequest},
		{name: "flow no such time zone", handler: (*Service).handleGetProjectCumulativeFlow, query: "offset=900",
			status: http.StatusBadRequest},
		{name: "created and resolved", handler: (*Service).handleGetProjectCreatedResolved, query: "days=30",
			status: http.StatusOK, check: func(t *testing.T, s *reportStub) { assert.Equal(t, 30, s.filter.Days) }},
		{name: "created and resolved type must be an id", handler: (*Service).handleGetProjectCreatedResolved,
			query: "typeId=bug", status: http.StatusBadRequest},
		{name: "tech debt looks back 6 months", handler: (*Service).handleGetProjectTechDebt, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) {
				assert.Equal(t, thunderdome.TechDebtReportFilter{Months: 6}, s.debt)
			}},
		{name: "tech debt takes the months and offset", handler: (*Service).handleGetProjectTechDebt,
			query: "months=12&offset=-300", status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) {
				assert.Equal(t, thunderdome.TechDebtReportFilter{Months: 12, OffsetMinutes: -300}, s.debt)
			}},
		{name: "tech debt only the periods offered", handler: (*Service).handleGetProjectTechDebt, query: "months=5",
			status: http.StatusBadRequest},
		{name: "release burnup", handler: (*Service).handleGetProjectReleaseBurnup, query: "offset=-300",
			status: http.StatusOK, check: func(t *testing.T, s *reportStub) { assert.Equal(t, -300, s.offset) }},
		{name: "release burnup no such release", handler: (*Service).handleGetProjectReleaseBurnup,
			err: thunderdome.ErrReleaseNotFound, status: http.StatusNotFound},
		{name: "filters by label", handler: (*Service).handleGetProjectCycleTime, query: "label=+API+",
			status: http.StatusOK, check: func(t *testing.T, s *reportStub) { assert.Equal(t, "API", s.filter.Label) }},
		{name: "a type is checked whatever the label", handler: (*Service).handleGetProjectCycleTime,
			query: "typeId=bug&label=bug", status: http.StatusBadRequest},
		{name: "label too long", handler: (*Service).handleGetProjectCycleTime,
			query: "label=" + strings.Repeat("a", 256), status: http.StatusBadRequest},
		{name: "forecast of the open items", handler: (*Service).handleGetProjectForecast,
			query: "days=30&label=API&offset=60&releaseId=" + scopeLookupID, status: http.StatusOK,
			check: func(t *testing.T, s *reportStub) {
				assert.Equal(t, thunderdome.ForecastInput{
					ReportFilter: thunderdome.ReportFilter{Days: 30, Label: "API"}, ReleaseID: scopeLookupID, OffsetMinutes: 60,
				}, s.input)
			}},
		{name: "forecast by a date", handler: (*Service).handleGetProjectForecast, query: "date=2027-03-01",
			status: http.StatusOK,
			check:  func(t *testing.T, s *reportStub) { assert.Equal(t, "2027-03-01", s.input.Date) }},
		{name: "forecast of a number of items", handler: (*Service).handleGetProjectForecast, query: "items=12",
			status: http.StatusOK, check: func(t *testing.T, s *reportStub) { assert.Equal(t, 12, s.input.Items) }},
		{name: "forecast no such day", handler: (*Service).handleGetProjectForecast, query: "date=2027-02-30",
			status: http.StatusBadRequest},
		{name: "forecast of nothing", handler: (*Service).handleGetProjectForecast, query: "items=0",
			status: http.StatusBadRequest},
		{name: "forecast of too much", handler: (*Service).handleGetProjectForecast, query: "items=10001",
			status: http.StatusBadRequest},
		{name: "forecast release must be an id", handler: (*Service).handleGetProjectForecast, query: "releaseId=1.0",
			status: http.StatusBadRequest},
		{name: "forecast of a day gone by", handler: (*Service).handleGetProjectForecast, query: "date=2020-01-01",
			err: thunderdome.ErrForecastInvalid, status: http.StatusBadRequest},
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
			"/cumulative-flow", "/created-resolved", "/tech-debt", "/forecast", "/releases/" + scopeLookupID + "/burnup"} {
			t.Run(name+" "+path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+path, nil))
				assert.Equal(t, want, rec.Code, rec.Body.String())
			})
		}
	}
}

func (s *reportStub) GetTechDebtReport(_ context.Context, _ string, filter thunderdome.TechDebtReportFilter,
) (*thunderdome.TechDebtReport, error) {
	s.debt = filter
	return &thunderdome.TechDebtReport{}, s.err
}
