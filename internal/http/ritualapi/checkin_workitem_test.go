package ritualapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type linkedItemsStub struct {
	WorkItemDataSvc
	err    error
	viewer thunderdome.ItemViewer
	asked  []string
}

func (s *linkedItemsStub) GetLinkedItems(_ context.Context, viewer thunderdome.ItemViewer, ids []string,
) (map[string]*thunderdome.LinkedItem, error) {
	s.viewer, s.asked = viewer, ids
	return map[string]*thunderdome.LinkedItem{
		"open":       {ID: "open", ItemKey: "APP-1", Title: "Fix it"},
		"restricted": {ItemKey: "SEC-9", Restricted: true},
	}, s.err
}

func checkinWorkItemService(stub *linkedItemsStub, projects bool) *Service {
	validate = validator.New()
	return &Service{
		Config: &Config{FeatureProject: projects}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub,
	}
}

func TestAddCheckinWorkItems(t *testing.T) {
	entries := func() []*thunderdome.TeamCheckin {
		return []*thunderdome.TeamCheckin{
			{ID: "c1", WorkItems: []*thunderdome.CheckinWorkItem{
				{Field: "today", ItemID: "open"}, {Field: "blockers", ItemID: "restricted"},
				{Field: "yesterday", ItemID: "gone"},
			}},
			{ID: "c2", WorkItems: []*thunderdome.CheckinWorkItem{}},
		}
	}

	t.Run("each work item is shown as the person asking may see it, and one that is gone is left out", func(t *testing.T) {
		stub := &linkedItemsStub{}
		checkins := entries()
		ctx := context.WithValue(context.Background(), web.ContextKeyUserType, "")

		require.NoError(t, checkinWorkItemService(stub, true).addCheckinWorkItems(ctx, checkins, "viewer"))

		assert.Equal(t, thunderdome.ItemViewer{UserID: "viewer"}, stub.viewer)
		assert.ElementsMatch(t, []string{"open", "restricted", "gone"}, stub.asked)
		require.Len(t, checkins[0].WorkItems, 2)
		assert.Equal(t, "Fix it", checkins[0].WorkItems[0].Item.Title)
		assert.Equal(t, "today", checkins[0].WorkItems[0].Field)
		assert.True(t, checkins[0].WorkItems[1].Item.Restricted)
		assert.Empty(t, checkins[0].WorkItems[1].Item.Title)
		assert.Empty(t, checkins[1].WorkItems)
	})

	t.Run("a global admin asks as one", func(t *testing.T) {
		stub := &linkedItemsStub{}
		ctx := context.WithValue(context.Background(), web.ContextKeyUserType, thunderdome.AdminUserType)

		require.NoError(t, checkinWorkItemService(stub, true).addCheckinWorkItems(ctx, entries(), "admin"))

		assert.True(t, stub.viewer.IsAdmin)
	})

	t.Run("nothing is read where Projects are off", func(t *testing.T) {
		stub := &linkedItemsStub{}
		checkins := entries()

		require.NoError(t, checkinWorkItemService(stub, false).addCheckinWorkItems(context.Background(), checkins, "viewer"))

		assert.Nil(t, stub.asked)
		assert.Empty(t, checkins[0].WorkItems)
		assert.NotNil(t, checkins[0].WorkItems)
	})

	t.Run("without any there is nothing to read", func(t *testing.T) {
		stub := &linkedItemsStub{}

		require.NoError(t, checkinWorkItemService(stub, true).addCheckinWorkItems(context.Background(),
			[]*thunderdome.TeamCheckin{{ID: "c1", WorkItems: []*thunderdome.CheckinWorkItem{}}}, "viewer"))

		assert.Nil(t, stub.asked)
	})

	t.Run("a failure is passed on", func(t *testing.T) {
		stub := &linkedItemsStub{err: assert.AnError}

		err := checkinWorkItemService(stub, true).addCheckinWorkItems(context.Background(), entries(), "viewer")

		assert.ErrorIs(t, err, assert.AnError)
	})
}

func TestCheckinWorkItemsRequest(t *testing.T) {
	id := "0f8fad5b-d9cb-469f-a165-70867728950e"
	tests := []struct {
		name     string
		refs     *thunderdome.CheckinWorkItemRefs
		projects bool
		want     *thunderdome.CheckinWorkItemRefs
		status   int
	}{
		{"none are none", nil, true, nil, http.StatusOK},
		{"a set is kept", &thunderdome.CheckinWorkItemRefs{Today: []string{id}}, true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{id}}, http.StatusOK},
		{"an empty set names none, which is kept", &thunderdome.CheckinWorkItemRefs{}, true,
			&thunderdome.CheckinWorkItemRefs{}, http.StatusOK},
		{"left out where Projects are off", &thunderdome.CheckinWorkItemRefs{Today: []string{id}}, false, nil,
			http.StatusOK},
		{"not an ID", &thunderdome.CheckinWorkItemRefs{Blockers: []string{"nope"}}, true, nil, http.StatusBadRequest},
		{"too many", &thunderdome.CheckinWorkItemRefs{Today: []string{
			"a1111111-1111-1111-1111-111111111111", "a2111111-1111-1111-1111-111111111111",
			"a3111111-1111-1111-1111-111111111111", "a4111111-1111-1111-1111-111111111111",
			"a5111111-1111-1111-1111-111111111111", "a6111111-1111-1111-1111-111111111111",
			"a7111111-1111-1111-1111-111111111111", "a8111111-1111-1111-1111-111111111111",
			"a9111111-1111-1111-1111-111111111111", "b1111111-1111-1111-1111-111111111111",
			"b2111111-1111-1111-1111-111111111111",
		}}, true, nil, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))

			got, ok := checkinWorkItemService(&linkedItemsStub{}, tt.projects).checkinWorkItems(rec, req, tt.refs)

			assert.Equal(t, tt.status == http.StatusOK, ok)
			assert.Equal(t, tt.want, got)
			if !ok {
				assert.Equal(t, tt.status, rec.Code)
			}
		})
	}
}

type lastCheckinStub struct {
	CheckinDataSvc
}

func (s lastCheckinStub) CheckinLastByUser(context.Context, string, string, string) (*thunderdome.TeamCheckin, error) {
	return &thunderdome.TeamCheckin{ID: "c1", WorkItems: []*thunderdome.CheckinWorkItem{
		{Field: "today", ItemID: "open"}, {Field: "today", ItemID: "restricted"},
	}}, nil
}

func TestHandleCheckinLastByUserWorkItems(t *testing.T) {
	const id = "4bb5a6b4-6a1a-4a1a-9a0a-0a8b1f6f7a10"
	s := checkinWorkItemService(&linkedItemsStub{}, true)
	s.CheckinDataSvc = lastCheckinStub{}
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, "viewer")
	ctx = context.WithValue(ctx, web.ContextKeyUserType, "")
	req := httptest.NewRequest(http.MethodGet, "/?date=2026-03-02&tz=UTC", nil).WithContext(ctx)
	req.SetPathValue("teamId", id)
	req.SetPathValue("userId", id)
	w := httptest.NewRecorder()

	s.handleCheckinLastByUser()(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), "Fix it")
	assert.Contains(t, w.Body.String(), "SEC-9")
}
