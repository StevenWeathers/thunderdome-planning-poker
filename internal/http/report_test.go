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

func TestReportRoutes(t *testing.T) {
	validate = validator.New()
	base := "/api/projects/" + scopeProjectID

	for name, member := range map[string]bool{"member": true, "outsider": false} {
		handler := New(Service{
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
				ProjectDataSvc:  routeProjectStub{member: member},
				WorkItemDataSvc: &reportStub{},
			},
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
