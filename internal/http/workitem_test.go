package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

const scopeItemID = "66666666-6666-4666-8666-666666666666"

type routeProjectStub struct {
	ProjectDataSvc
	member bool
}

func (s routeProjectStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return s.member, "MEMBER", nil
}

func (s routeProjectStub) IsProjectArchived(context.Context, string) (bool, error) { return false, nil }

func TestWorkItemRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID
	item := base + "/items/" + scopeItemID
	body := `{"title":"a","typeId":"` + scopeLookupID + `","afterId":"` + scopeLookupID + `","relation":"blocks","itemId":"` +
		scopeItemID + `","itemIds":["` + scopeItemID + `"],"archive":true}`
	routes := []struct{ method, path string }{
		{http.MethodGet, base + "/item-options"},
		{http.MethodGet, base + "/work-summary"},
		{http.MethodGet, base + "/epic-timeline"},
		{http.MethodGet, base + "/assignable-users"},
		{http.MethodGet, base + "/item-labels"},
		{http.MethodGet, base + "/reporter-candidates"},
		{http.MethodPut, base + "/item-bulk"},
		{http.MethodGet, base + "/items"},
		{http.MethodPost, base + "/items"},
		{http.MethodGet, item},
		{http.MethodPut, item},
		{http.MethodDelete, item},
		{http.MethodPut, item + "/rank"},
		{http.MethodPut, item + "/move"},
		{http.MethodGet, item + "/history"},
		{http.MethodGet, item + "/links"},
		{http.MethodPost, item + "/links"},
		{http.MethodDelete, item + "/links/" + scopeLookupID},
		{http.MethodGet, item + "/link-candidates"},
		{http.MethodGet, base + "/blocked-items"},
		{http.MethodGet, base + "/traceability"},
		{http.MethodGet, base + "/traceability/export"},
		{http.MethodGet, base + "/item-blockers"},
		{http.MethodGet, base + "/dependency-graph"},
		{http.MethodGet, item + "/watch"},
		{http.MethodPut, item + "/watch"},
		{http.MethodDelete, item + "/watch"},
		{http.MethodPut, item + "/archive"},
		{http.MethodPut, item + "/restore"},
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
				WorkItemDataSvc: &workItemStub{},
			},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

		want := http.StatusOK
		if !member {
			want = http.StatusForbidden
		}
		for _, route := range routes {
			t.Run(name+" "+route.method+" "+route.path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(route.method, route.path, strings.NewReader(body)))
				assert.Equal(t, want, rec.Code, rec.Body.String())
			})
		}
	}
}

type workItemStub struct {
	WorkItemDataSvc
	err      error
	input    thunderdome.ItemInput
	filter   thunderdome.ItemFilter
	limit    int
	isAdmin  bool
	actorID  string
	viewer   thunderdome.ItemViewer
	watching bool
	release  string
}

func (s *workItemStub) ListItemRelations(_ context.Context, _ string, _ string, viewer thunderdome.ItemViewer,
) ([]*thunderdome.ItemRelation, error) {
	s.viewer = viewer
	return []*thunderdome.ItemRelation{}, s.err
}

func (s *workItemStub) SearchItemRelationCandidates(_ context.Context, _ string, _ string,
	viewer thunderdome.ItemViewer, search string,
) ([]*thunderdome.LinkedItem, error) {
	s.viewer, s.filter.Search = viewer, search
	return []*thunderdome.LinkedItem{}, s.err
}

func (s *workItemStub) AddItemRelation(_ context.Context, _ string, _ string, viewer thunderdome.ItemViewer,
	_ string, _ string,
) error {
	s.viewer = viewer
	return s.err
}

func (s *workItemStub) RemoveItemRelation(_ context.Context, _ string, _ string, viewer thunderdome.ItemViewer,
	_ string,
) error {
	s.viewer = viewer
	return s.err
}

func (s *workItemStub) IsItemWatched(_ context.Context, _ string, _ string, userID string) (bool, error) {
	s.actorID = userID
	return true, s.err
}

func (s *workItemStub) SetItemWatch(_ context.Context, _ string, _ string, userID string, watching bool) error {
	s.actorID, s.watching = userID, watching
	return s.err
}

func (s *workItemStub) GetTraceability(_ context.Context, _ string, releaseID string, viewer thunderdome.ItemViewer,
) (*thunderdome.Traceability, error) {
	s.release, s.viewer = releaseID, viewer
	return &thunderdome.Traceability{
		Requirements: []*thunderdome.TraceRequirement{{LinkedItem: thunderdome.LinkedItem{ItemKey: "REQ-1", Title: "=Sum"}}},
	}, s.err
}

func (s *workItemStub) ListBlockedItems(context.Context, string) ([]string, error) {
	return []string{}, s.err
}

func (s *workItemStub) GetProjectItemLookups(context.Context, string) (*thunderdome.ItemLookups, error) {
	return &thunderdome.ItemLookups{}, s.err
}

func (s *workItemStub) GetItemAssignableUsers(context.Context, string) ([]*thunderdome.ItemAssignee, error) {
	return []*thunderdome.ItemAssignee{}, s.err
}

func (s *workItemStub) ListItems(_ context.Context, _ string, filter thunderdome.ItemFilter, limit int, _ int,
) ([]*thunderdome.Item, int, error) {
	s.filter, s.limit = filter, limit
	return []*thunderdome.Item{}, 0, s.err
}

func (s *workItemStub) GetItem(context.Context, string, string) (*thunderdome.Item, error) {
	return &thunderdome.Item{}, s.err
}

func (s *workItemStub) CreateItem(_ context.Context, _ string, _ string, input thunderdome.ItemInput,
) (*thunderdome.Item, error) {
	s.input = input
	return &thunderdome.Item{}, s.err
}

func (s *workItemStub) UpdateItem(_ context.Context, _ string, _ string, input thunderdome.ItemInput,
) (*thunderdome.Item, error) {
	s.input = input
	return &thunderdome.Item{}, s.err
}

func (s *workItemStub) DeleteItem(_ context.Context, _ string, _ string, _ string, isAdmin bool) error {
	s.isAdmin = isAdmin
	return s.err
}

func (s *workItemStub) RankItem(context.Context, string, string, string, string) error {
	return s.err
}

func (s *workItemStub) MoveItem(_ context.Context, _ string, _ string, userID string, statusID string, _ string,
	_ string,
) error {
	s.actorID, s.input.StatusID = userID, statusID
	return s.err
}

func (s *workItemStub) ArchiveItem(_ context.Context, _ string, _ string, userID string) error {
	s.actorID = userID
	return s.err
}

func (s *workItemStub) RestoreItem(_ context.Context, _ string, _ string, userID string) error {
	s.actorID = userID
	return s.err
}

func (s *workItemStub) ListItemHistory(_ context.Context, _ string, _ string, limit int, _ int,
) ([]*thunderdome.ItemHistoryEntry, int, error) {
	s.limit = limit
	return []*thunderdome.ItemHistoryEntry{}, 0, s.err
}

func (s *workItemStub) ListItemLabels(context.Context, string) ([]string, error) {
	return []string{}, s.err
}

func (s *workItemStub) SearchItemReporters(_ context.Context, _ string, _ string, isAdmin bool, search string,
) ([]*thunderdome.ItemAssignee, error) {
	s.isAdmin, s.filter.Search = isAdmin, search
	return []*thunderdome.ItemAssignee{}, s.err
}

func (s *workItemStub) ChangeItems(_ context.Context, _ string, _ []string, _ thunderdome.ItemBulkChange) error {
	return s.err
}

func (s *workItemStub) GetWorkSummary(_ context.Context, _ string) (*thunderdome.ItemProgress, error) {
	return &thunderdome.ItemProgress{}, s.err
}

func (s *workItemStub) GetEpicTimeline(_ context.Context, _ string) (*thunderdome.EpicTimeline, error) {
	return &thunderdome.EpicTimeline{}, s.err
}

func (s *workItemStub) GetDependencyGraph(_ context.Context, _ string, scope thunderdome.DependencyScope,
	viewer thunderdome.ItemViewer,
) (*thunderdome.DependencyGraph, error) {
	s.viewer, s.filter.Search = viewer, scope.Kind+":"+scope.ID
	return &thunderdome.DependencyGraph{}, s.err
}

func (s *workItemStub) ListItemBlockers(_ context.Context, _ string, viewer thunderdome.ItemViewer,
) (map[string][]*thunderdome.LinkedItem, error) {
	s.viewer = viewer
	return map[string][]*thunderdome.LinkedItem{}, s.err
}
