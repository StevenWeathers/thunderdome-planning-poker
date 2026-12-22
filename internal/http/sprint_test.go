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
	target string, _ ...thunderdome.SprintExtension,
) ([]*thunderdome.SprintDropItem, error) {
	s.unfinished, s.sprintID = unfinished, target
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
				WorkItemDataSvc: &sprintStub{},
			},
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
