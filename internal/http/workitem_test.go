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

const scopeItemID = "66666666-6666-4666-8666-666666666666"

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

func TestWorkItemHandlers(t *testing.T) {
	validate = validator.New()

	valid := `{"title":" Item ","typeId":"` + scopeLookupID + `"}`
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		query   string
		body    string
		role    string
		err     error
		status  int
		check   func(*testing.T, *workItemStub)
	}{
		{name: "creates with trimmed values", handler: (*Service).handleProjectItemCreate, body: valid,
			status: http.StatusOK,
			check:  func(t *testing.T, s *workItemStub) { assert.Equal(t, "Item", s.input.Title) }},
		{name: "saves labels and reporter as the session user", handler: (*Service).handleProjectItemUpdate,
			body: `{"title":"a","typeId":"` + scopeLookupID + `","labels":[" api ","API"],"reporterId":"` +
				scopeItemID + `"}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, []string{"api"}, s.input.Labels)
				assert.Equal(t, scopeItemID, s.input.ReporterID)
				assert.Equal(t, ownerUserID, s.input.ActorID)
				assert.False(t, s.input.ActorIsAdmin)
			}},
		{name: "label too long", handler: (*Service).handleProjectItemCreate,
			body:   `{"title":"a","typeId":"` + scopeLookupID + `","labels":["` + strings.Repeat("a", 51) + `"]}`,
			status: http.StatusBadRequest},
		{name: "reporter must be an id", handler: (*Service).handleProjectItemCreate,
			body: `{"title":"a","typeId":"` + scopeLookupID + `","reporterId":"me"}`, status: http.StatusBadRequest},
		{name: "searches reporters as a member", handler: (*Service).handleGetProjectReporterCandidates,
			query: "search=%20sam%20", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, "sam", s.filter.Search)
				assert.False(t, s.isAdmin)
			}},
		{name: "needs a title", handler: (*Service).handleProjectItemCreate,
			body: `{"title":" ","typeId":"` + scopeLookupID + `"}`, status: http.StatusBadRequest},
		{name: "needs a type", handler: (*Service).handleProjectItemCreate, body: `{"title":"a"}`,
			status: http.StatusBadRequest},
		{name: "assignees must be ids", handler: (*Service).handleProjectItemUpdate,
			body:   `{"title":"a","typeId":"` + scopeLookupID + `","assigneeIds":["me"]}`,
			status: http.StatusBadRequest},
		{name: "refuses a script link", handler: (*Service).handleProjectItemUpdate,
			body:   `{"title":"a","typeId":"` + scopeLookupID + `","externalReferenceLink":"javascript:alert(1)"}`,
			status: http.StatusBadRequest},
		{name: "wrong parent", handler: (*Service).handleProjectItemCreate, body: valid,
			err: thunderdome.ErrItemParentInvalid, status: http.StatusBadRequest},
		{name: "missing item", handler: (*Service).handleGetProjectItem, err: thunderdome.ErrItemNotFound,
			status: http.StatusNotFound},
		{name: "lists open items, newest changes first", handler: (*Service).handleGetProjectItems,
			query: "open=true&sort=updated&level=1", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.True(t, s.filter.Open)
				assert.True(t, s.filter.RecentFirst)
				assert.Equal(t, "1", s.filter.Level)
			}},
		{name: "unknown sort", handler: (*Service).handleGetProjectItems, query: "sort=nope",
			status: http.StatusBadRequest},
		{name: "unknown level", handler: (*Service).handleGetProjectItems, query: "level=3",
			status: http.StatusBadRequest},
		{name: "sorts and groups", handler: (*Service).handleGetProjectItems,
			query: "sort=points&order=desc&groupBy=status", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, "points", s.filter.Sort)
				assert.True(t, s.filter.Descending)
				assert.Equal(t, "status", s.filter.GroupBy)
				assert.False(t, s.filter.RecentFirst)
			}},
		{name: "updated with an order is a plain sort", handler: (*Service).handleGetProjectItems,
			query: "sort=updated&order=asc", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, "updated", s.filter.Sort)
				assert.False(t, s.filter.RecentFirst)
			}},
		{name: "filters, sorts and groups by custom fields", handler: (*Service).handleGetProjectItems,
			query: "cf.0A1B2C3D-4E5F-4A6B-8C7D-9E0F1A2B3C4D=%20High%20&cf.nope=x&sort=cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d&groupBy=cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, map[string]string{"cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d": "High"}, s.filter.CustomFields)
				assert.Equal(t, "cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", s.filter.Sort)
				assert.Equal(t, "cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", s.filter.GroupBy)
			}},
		{name: "an empty custom field filter is left out", handler: (*Service).handleGetProjectItems,
			query: "cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d=%20", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) { assert.Empty(t, s.filter.CustomFields) }},
		{name: "a custom field the project lacks", handler: (*Service).handleGetProjectItems,
			query: "cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d=x", status: http.StatusBadRequest, err: thunderdome.ErrCustomFieldInvalid},
		{name: "a query and the zone its days are in", handler: (*Service).handleGetProjectItems,
			query: "query=%20type%20%3D%20Bug%20&tz=Europe%2FParis", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, "type = Bug", s.filter.Query)
				assert.Equal(t, "Europe/Paris", s.filter.QueryTimeZone)
			}},
		{name: "a query that went wrong", handler: (*Service).handleGetProjectItems, query: "query=type",
			status: http.StatusBadRequest, err: &thunderdome.ItemQueryError{Message: "Expected an operator", Position: 4}},
		{name: "unknown order", handler: (*Service).handleGetProjectItems, query: "sort=title&order=up",
			status: http.StatusBadRequest},
		{name: "unknown group", handler: (*Service).handleGetProjectItems, query: "groupBy=title",
			status: http.StatusBadRequest},
		{name: "sort is not SQL", handler: (*Service).handleGetProjectItems, query: "sort=title%3B+DROP",
			status: http.StatusBadRequest},
		{name: "caps the page size", handler: (*Service).handleGetProjectItems, query: "limit=5000&search=%20x%20",
			status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, itemPageMaxLimit, s.limit)
				assert.Equal(t, "x", s.filter.Search)
			}},
		{name: "filters must be ids", handler: (*Service).handleGetProjectItems, query: "statusId=done",
			status: http.StatusBadRequest},
		{name: "member deletes as themselves", handler: (*Service).handleProjectItemDelete, role: "MEMBER",
			err: thunderdome.ErrItemDeleteForbidden, status: http.StatusForbidden,
			check: func(t *testing.T, s *workItemStub) { assert.False(t, s.isAdmin) }},
		{name: "project admin deletes any", handler: (*Service).handleProjectItemDelete, role: "ADMIN",
			status: http.StatusOK,
			check:  func(t *testing.T, s *workItemStub) { assert.True(t, s.isAdmin) }},
		{name: "moves to a status", handler: (*Service).handleProjectItemMove,
			body: `{"statusId":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, scopeLookupID, s.input.StatusID)
				assert.Equal(t, ownerUserID, s.actorID)
			}},
		{name: "a member archives as themselves", handler: (*Service).handleProjectItemArchive, role: "MEMBER",
			status: http.StatusOK,
			check:  func(t *testing.T, s *workItemStub) { assert.Equal(t, ownerUserID, s.actorID) }},
		{name: "restoring under an archived parent", handler: (*Service).handleProjectItemRestore,
			err: thunderdome.ErrItemParentArchived, status: http.StatusConflict},
		{name: "changing an archived item", handler: (*Service).handleProjectItemMove,
			body: `{"statusId":"` + scopeLookupID + `"}`, err: thunderdome.ErrItemArchived, status: http.StatusConflict},
		{name: "lists archived items", handler: (*Service).handleGetProjectItems, query: "archived=true",
			status: http.StatusOK,
			check:  func(t *testing.T, s *workItemStub) { assert.True(t, s.filter.Archived) }},
		{name: "caps a page of history", handler: (*Service).handleGetProjectItemHistory, query: "limit=5000",
			status: http.StatusOK,
			check:  func(t *testing.T, s *workItemStub) { assert.Equal(t, itemHistoryMaxLimit, s.limit) }},
		{name: "history of a missing item", handler: (*Service).handleGetProjectItemHistory,
			err: thunderdome.ErrItemNotFound, status: http.StatusNotFound},
		{name: "links as the session user", handler: (*Service).handleProjectItemLinkCreate,
			body: `{"relation":"blockedBy","itemId":"` + scopeItemID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "links a requirement to work", handler: (*Service).handleProjectItemLinkCreate,
			body: `{"relation":"satisfiedBy","itemId":"` + scopeItemID + `"}`, status: http.StatusOK},
		{name: "a link that doesn't fit the items", handler: (*Service).handleProjectItemLinkCreate,
			body: `{"relation":"satisfies","itemId":"` + scopeItemID + `"}`, err: thunderdome.ErrItemRelationInvalid,
			status: http.StatusBadRequest},
		{name: "downloads the traceability report", handler: (*Service).handleProjectTraceabilityExport, status: http.StatusOK},
		{name: "traces requirements as the session user", handler: (*Service).handleGetProjectTraceability,
			query: "releaseId=none", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, thunderdome.TraceabilityNoRelease, s.release)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "traceability of an invalid release", handler: (*Service).handleGetProjectTraceability,
			query: "releaseId=nope", status: http.StatusBadRequest},
		{name: "traceability of a missing project", handler: (*Service).handleGetProjectTraceability,
			err: thunderdome.ErrProjectNotFound, status: http.StatusNotFound},
		{name: "unknown relation", handler: (*Service).handleProjectItemLinkCreate,
			body: `{"relation":"clones","itemId":"` + scopeItemID + `"}`, status: http.StatusBadRequest},
		{name: "a link needs an item", handler: (*Service).handleProjectItemLinkCreate, body: `{"relation":"blocks"}`,
			status: http.StatusBadRequest},
		{name: "already linked", handler: (*Service).handleProjectItemLinkCreate,
			body: `{"relation":"blocks","itemId":"` + scopeItemID + `"}`, err: thunderdome.ErrItemRelationExists,
			status: http.StatusConflict},
		{name: "linking to an item out of reach", handler: (*Service).handleProjectItemLinkCreate,
			body: `{"relation":"blocks","itemId":"` + scopeItemID + `"}`, err: thunderdome.ErrItemRelationInvalid,
			status: http.StatusBadRequest},
		{name: "removes a link", handler: (*Service).handleProjectItemLinkDelete, status: http.StatusOK},
		{name: "removing a missing link", handler: (*Service).handleProjectItemLinkDelete,
			err: thunderdome.ErrItemRelationNotFound, status: http.StatusNotFound},
		{name: "searches for items to link", handler: (*Service).handleGetProjectItemLinkCandidates,
			query: "search=%20arc%20", status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) { assert.Equal(t, "arc", s.filter.Search) }},
		{name: "lists blocked items", handler: (*Service).handleGetProjectBlockedItems, status: http.StatusOK},
		{name: "names the blockers as the session user", handler: (*Service).handleGetProjectItemBlockers,
			status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "draws the project by default", handler: (*Service).handleGetProjectDependencyGraph,
			status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, "project:", s.filter.Search)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "draws a release", handler: (*Service).handleGetProjectDependencyGraph,
			query: "scope=release&releaseId=" + scopeLookupID, status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) { assert.Equal(t, "release:"+scopeLookupID, s.filter.Search) }},
		{name: "draws an item", handler: (*Service).handleGetProjectDependencyGraph,
			query: "scope=item&itemId=" + scopeItemID, status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) { assert.Equal(t, "item:"+scopeItemID, s.filter.Search) }},
		{name: "a sprint graph needs the sprint", handler: (*Service).handleGetProjectDependencyGraph,
			query: "scope=sprint", status: http.StatusBadRequest},
		{name: "the sprint must be an id", handler: (*Service).handleGetProjectDependencyGraph,
			query: "scope=sprint&sprintId=nope", status: http.StatusBadRequest},
		{name: "unknown graph scope", handler: (*Service).handleGetProjectDependencyGraph,
			query: "scope=team", status: http.StatusBadRequest},
		{name: "a release the project lacks", handler: (*Service).handleGetProjectDependencyGraph,
			query: "scope=release&releaseId=" + scopeLookupID, err: thunderdome.ErrDependencyScopeInvalid,
			status: http.StatusBadRequest},
		{name: "watches as the session user",
			handler: func(s *Service) http.HandlerFunc { return s.handleProjectItemWatch(true) }, status: http.StatusOK,
			check: func(t *testing.T, s *workItemStub) {
				assert.Equal(t, ownerUserID, s.actorID)
				assert.True(t, s.watching)
			}},
		{name: "stops watching a missing item",
			handler: func(s *Service) http.HandlerFunc { return s.handleProjectItemWatch(false) },
			err:     thunderdome.ErrItemNotFound, status: http.StatusNotFound},
		{name: "asks whether the session user watches", handler: (*Service).handleGetProjectItemWatch,
			status: http.StatusOK,
			check:  func(t *testing.T, s *workItemStub) { assert.Equal(t, ownerUserID, s.actorID) }},
		{name: "moves between items", handler: (*Service).handleProjectItemMove,
			body: `{"beforeId":"` + scopeLookupID + `"}`, status: http.StatusOK},
		{name: "a move needs somewhere to go", handler: (*Service).handleProjectItemMove, body: `{}`,
			status: http.StatusBadRequest},
		{name: "status not offered", handler: (*Service).handleProjectItemMove,
			body: `{"statusId":"` + scopeLookupID + `"}`, err: thunderdome.ErrItemStatusUnavailable,
			status: http.StatusBadRequest},
		{name: "rank needs a neighbor", handler: (*Service).handleProjectItemRank, body: `{}`,
			status: http.StatusBadRequest},
		{name: "ranks before an item", handler: (*Service).handleProjectItemRank,
			body: `{"beforeId":"` + scopeLookupID + `"}`, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &workItemStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), contextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, contextKeyUserType, thunderdome.RegisteredUserType)
			ctx = context.WithValue(ctx, contextKeyUserProjectRole, tt.role)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/?"+tt.query, strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("itemId", scopeItemID)
			req.SetPathValue("linkId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}

type routeProjectStub struct {
	ProjectDataSvc
	member bool
}

func (s routeProjectStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return s.member, "MEMBER", nil
}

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
			Config:            &Config{FeatureProject: true},
			Logger:            otelzap.New(zap.NewNop()),
			Cookie:            routeCookieStub{},
			AuthDataSvc:       routeAuthStub{},
			AlertDataSvc:      routeAlertStub{},
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
			ProjectDataSvc:    routeProjectStub{member: member},
			WorkItemDataSvc:   &workItemStub{},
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

func (s routeProjectStub) IsProjectArchived(context.Context, string) (bool, error) { return false, nil }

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
