package ritualapi

import (
	"context"
	"encoding/json"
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

const parkingLotTeamID = "0f8fad5b-d9cb-469f-a165-70867728950e"

type parkingLotStub struct {
	CheckinDataSvc
	history       bool
	limit, offset int
	items         []*thunderdome.ParkingLotItem
	listErr       error
	summary       *thunderdome.ParkingLotSummary
}

func (s *parkingLotStub) ParkingLotList(_ context.Context, _ string, history bool, limit int, offset int,
) ([]*thunderdome.ParkingLotItem, int, error) {
	s.history, s.limit, s.offset = history, limit, offset

	return s.items, 42, s.listErr
}

func (s *parkingLotStub) ParkingLotSummary(context.Context, string) (*thunderdome.ParkingLotSummary, error) {
	return s.summary, nil
}

func parkingLotService(stub *parkingLotStub, linked *linkedItemsStub, projects bool) *Service {
	validate = validator.New()

	return &Service{
		Config: &Config{FeatureProject: projects}, Logger: otelzap.New(zap.NewNop()), CheckinDataSvc: stub,
		WorkItemDataSvc: linked,
	}
}

func parkingLotRequest(method string, target string, body string) *http.Request {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.SetPathValue("teamId", parkingLotTeamID)
	ctx := context.WithValue(r.Context(), web.ContextKeyUserID, "viewer")
	ctx = context.WithValue(ctx, web.ContextKeyUserType, "")

	return r.WithContext(ctx)
}

func TestHandleParkingLotList(t *testing.T) {
	t.Run("the open items are all given, as a page the size of the most", func(t *testing.T) {
		stub := &parkingLotStub{items: []*thunderdome.ParkingLotItem{{ID: "a"}}}
		w := httptest.NewRecorder()

		parkingLotService(stub, &linkedItemsStub{}, false).handleParkingLotList()(w,
			parkingLotRequest(http.MethodGet, "/?limit=1&offset=5", ""))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.False(t, stub.history)
		assert.Equal(t, thunderdome.ParkingLotHistoryMaxPage, stub.limit)
		assert.Equal(t, 0, stub.offset)
	})

	t.Run("the history is paged, up to the most", func(t *testing.T) {
		stub := &parkingLotStub{}
		w := httptest.NewRecorder()

		parkingLotService(stub, &linkedItemsStub{}, false).handleParkingLotList()(w,
			parkingLotRequest(http.MethodGet, "/?status=history&limit=500&offset=20", ""))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, stub.history)
		assert.Equal(t, thunderdome.ParkingLotHistoryMaxPage, stub.limit)
		assert.Equal(t, 20, stub.offset)
		var response struct {
			Data []any          `json:"data"`
			Meta map[string]int `json:"meta"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, 42, response.Meta["count"])
	})

	t.Run("an unknown status is refused", func(t *testing.T) {
		w := httptest.NewRecorder()

		parkingLotService(&parkingLotStub{}, &linkedItemsStub{}, false).handleParkingLotList()(w,
			parkingLotRequest(http.MethodGet, "/?status=closed", ""))

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("linked work items are shown as the person may see them where Projects are on", func(t *testing.T) {
		open, restricted := "open", "restricted"
		stub := &parkingLotStub{items: []*thunderdome.ParkingLotItem{{ID: "a", WorkItemID: &open},
			{ID: "b", WorkItemID: &restricted}, {ID: "c"}}}
		linked := &linkedItemsStub{}
		w := httptest.NewRecorder()

		parkingLotService(stub, linked, true).handleParkingLotList()(w, parkingLotRequest(http.MethodGet, "/", ""))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.ElementsMatch(t, []string{"open", "restricted"}, linked.asked)
		assert.Equal(t, "Fix it", stub.items[0].WorkItem.Title)
		assert.True(t, stub.items[1].WorkItem.Restricted)
		assert.Nil(t, stub.items[2].WorkItem)
	})

	t.Run("none are read where Projects are off", func(t *testing.T) {
		open := "open"
		stub := &parkingLotStub{items: []*thunderdome.ParkingLotItem{{ID: "a", WorkItemID: &open}}}
		linked := &linkedItemsStub{}

		parkingLotService(stub, linked, false).handleParkingLotList()(httptest.NewRecorder(),
			parkingLotRequest(http.MethodGet, "/", ""))

		assert.Nil(t, linked.asked)
		assert.Nil(t, stub.items[0].WorkItem)
	})
}

func TestParkingLotItemBody(t *testing.T) {
	id := "0f8fad5b-d9cb-469f-a165-70867728950e"
	tests := []struct {
		name     string
		body     string
		projects bool
		ok       bool
		workItem *string
	}{
		{"a title is enough", `{"title":"  Deploys  "}`, true, true, nil},
		{"a title is needed", `{"title":"   "}`, true, false, nil},
		{"a long title is refused", `{"title":"` + strings.Repeat("x", 201) + `"}`, true, false, nil},
		{"a severity is one of the four", `{"title":"x","severity":"urgent"}`, true, false, nil},
		{"an owner is an ID", `{"title":"x","ownerId":"someone"}`, true, false, nil},
		{"a work item is an ID", `{"title":"x","workItemId":"x"}`, true, false, nil},
		{"a work item is kept", `{"title":"x","workItemId":"` + id + `"}`, true, true, &id},
		{"an empty work item clears it", `{"title":"x","workItemId":""}`, true, true, new(string)},
		{"a work item is left out where Projects are off", `{"title":"x","workItemId":"` + id + `"}`, false, true, nil},
		{"not JSON", `title`, true, false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			body, ok := parkingLotService(&parkingLotStub{}, &linkedItemsStub{}, tt.projects).readParkingLotItemBody(w,
				parkingLotRequest(http.MethodPost, "/", tt.body))

			assert.Equal(t, tt.ok, ok)
			if !tt.ok {
				assert.Equal(t, http.StatusBadRequest, w.Code)
				return
			}
			assert.Equal(t, tt.workItem, body.WorkItemID)
			assert.NotEqual(t, "  Deploys  ", body.Title)
		})
	}
}

func TestParkingLotFailure(t *testing.T) {
	tests := []struct {
		err    error
		status int
	}{
		{thunderdome.ErrParkingLotItemInvalid, http.StatusBadRequest},
		{assert.AnError, 0},
		{thunderdome.ErrParkingLotItemNotAllowed, http.StatusForbidden},
		{thunderdome.ErrParkingLotItemNotFound, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			w := httptest.NewRecorder()

			handled := parkingLotService(&parkingLotStub{}, nil, false).parkingLotFailure(w,
				httptest.NewRequest(http.MethodGet, "/", nil), tt.err)

			assert.Equal(t, tt.status != 0, handled)
			if handled {
				assert.Equal(t, tt.status, w.Code)
			}
		})
	}
}
