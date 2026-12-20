package http

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const snapshotID = "ffffffff-ffff-4fff-8fff-ffffffffffff"

type storyboardHistoryStub struct {
	StoryboardDataSvc
	facilitator  bool
	snapshotErr  error
	limit        int
	createdName  string
	restoredID   string
	deletedID    string
	gotEventsFor string
	importedRows int
	importDryRun bool
}

func (s *storyboardHistoryStub) CanUserAccessStoryboard(context.Context, string, string) (bool, error) {
	return true, nil
}

func (s *storyboardHistoryStub) ConfirmStoryboardFacilitator(string, string) error {
	if s.facilitator {
		return nil
	}

	return errors.New("not a facilitator")
}

func (s *storyboardHistoryStub) GetStoryboardEvents(_ context.Context, _ string, viewerID string, limit int, _ int) ([]*thunderdome.StoryboardEvent, error) {
	s.gotEventsFor, s.limit = viewerID, limit

	return []*thunderdome.StoryboardEvent{{Type: "add_goal", Subject: "Goal"}}, nil
}

func (s *storyboardHistoryStub) GetStoryboardArchive(context.Context, string, string) ([]*thunderdome.StoryboardArchivedStory, error) {
	return []*thunderdome.StoryboardArchivedStory{{ID: pokerStoryID, Name: "Archived one"}}, nil
}

func (s *storyboardHistoryStub) GetStoryboardSnapshots(context.Context, string) ([]*thunderdome.StoryboardSnapshot, error) {
	return []*thunderdome.StoryboardSnapshot{{ID: snapshotID, Name: "Before"}}, nil
}

func (s *storyboardHistoryStub) CreateStoryboardSnapshot(_ context.Context, _ string, _ string, name string) (*thunderdome.StoryboardSnapshot, error) {
	s.createdName = name
	if s.snapshotErr != nil {
		return nil, s.snapshotErr
	}

	return &thunderdome.StoryboardSnapshot{ID: snapshotID, Name: name}, nil
}

func (s *storyboardHistoryStub) DeleteStoryboardSnapshot(_ context.Context, _ string, id string) error {
	s.deletedID = id

	return s.snapshotErr
}

func (s *storyboardHistoryStub) RestoreStoryboardSnapshot(_ context.Context, _ string, id string) (string, error) {
	s.restoredID = id

	return "Before", s.snapshotErr
}

func (s *storyboardHistoryStub) GetStoryboardByID(string, string) (*thunderdome.Storyboard, error) {
	return &thunderdome.Storyboard{ID: pokerBoardID, Workshop: thunderdome.NewStoryboardWorkshop()}, nil
}

func (s *storyboardHistoryStub) GetStoryboardWorkshop(context.Context, string, string) (*thunderdome.StoryboardWorkshop, error) {
	return thunderdome.NewStoryboardWorkshop(), nil
}

func storyboardHistoryRouter(board StoryboardDataSvc) http.Handler {
	return New(Service{
		Config: &Config{FeatureStoryboard: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{TeamDataSvc: attachmentTeamStub{}},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: board,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func historyRequest(handler http.Handler, method string, path string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/storyboards/"+pokerBoardID+path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestStoryboardHistoryRoutes(t *testing.T) {
	t.Run("a participant reads the history, which is capped", func(t *testing.T) {
		board := &storyboardHistoryStub{}

		rec := historyRequest(storyboardHistoryRouter(board), http.MethodGet, "/history?limit=5000", "")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), "add_goal")
		assert.Equal(t, thunderdome.StoryboardHistoryMaxLimit, board.limit)
		assert.NotEmpty(t, board.gotEventsFor)
	})

	t.Run("a participant reads the archive", func(t *testing.T) {
		rec := historyRequest(storyboardHistoryRouter(&storyboardHistoryStub{}), http.MethodGet, "/archive", "")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), "Archived one")
	})

	t.Run("snapshots are for facilitators only", func(t *testing.T) {
		board := &storyboardHistoryStub{}
		router := storyboardHistoryRouter(board)

		for name, req := range map[string][3]string{
			"list":    {http.MethodGet, "/snapshots", ""},
			"create":  {http.MethodPost, "/snapshots", `{"name":"x"}`},
			"delete":  {http.MethodDelete, "/snapshots/" + snapshotID, ""},
			"restore": {http.MethodPost, "/snapshots/" + snapshotID + "/restore", ""},
		} {
			rec := historyRequest(router, req[0], req[1], req[2])
			assert.Equal(t, http.StatusForbidden, rec.Code, name)
		}
		assert.Empty(t, board.createdName)
		assert.Empty(t, board.deletedID)
		assert.Empty(t, board.restoredID)
	})

	t.Run("a facilitator saves a snapshot under a trimmed name", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true}

		rec := historyRequest(storyboardHistoryRouter(board), http.MethodPost, "/snapshots", `{"name":"  Before the review  "}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "Before the review", board.createdName)
	})

	t.Run("a snapshot needs a name that is not too long", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true}
		router := storyboardHistoryRouter(board)

		for name, body := range map[string]string{
			"missing": `{}`, "blank": `{"name":"   "}`, "too long": `{"name":"` + strings.Repeat("a", 256) + `"}`, "not json": `nope`,
		} {
			rec := historyRequest(router, http.MethodPost, "/snapshots", body)
			assert.Equal(t, http.StatusBadRequest, rec.Code, name)
		}
		assert.Empty(t, board.createdName)
	})

	t.Run("a storyboard with the most snapshots is a conflict", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true, snapshotErr: thunderdome.ErrStoryboardSnapshotLimit}

		rec := historyRequest(storyboardHistoryRouter(board), http.MethodPost, "/snapshots", `{"name":"x"}`)

		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("a facilitator restores and deletes a snapshot", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true}
		router := storyboardHistoryRouter(board)

		rec := historyRequest(router, http.MethodPost, "/snapshots/"+snapshotID+"/restore", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, snapshotID, board.restoredID)

		rec = historyRequest(router, http.MethodDelete, "/snapshots/"+snapshotID, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, snapshotID, board.deletedID)
	})

	t.Run("a snapshot that isn't there is not found and one that isn't an id is refused", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true, snapshotErr: thunderdome.ErrStoryboardSnapshotNotFound}
		router := storyboardHistoryRouter(board)

		assert.Equal(t, http.StatusNotFound, historyRequest(router, http.MethodPost, "/snapshots/"+snapshotID+"/restore", "").Code)
		assert.Equal(t, http.StatusNotFound, historyRequest(router, http.MethodDelete, "/snapshots/"+snapshotID, "").Code)
		assert.Equal(t, http.StatusBadRequest, historyRequest(router, http.MethodPost, "/snapshots/nope/restore", "").Code)
		assert.Equal(t, http.StatusBadRequest, historyRequest(router, http.MethodDelete, "/snapshots/nope", "").Code)
	})
}

func (s *storyboardHistoryStub) GetStoryboardMentionable(context.Context, string) ([]*thunderdome.StoryboardMentionable, error) {
	return []*thunderdome.StoryboardMentionable{{ID: pokerStoryID, Name: "Thor"}}, nil
}

func TestStoryboardMentionableRoute(t *testing.T) {
	rec := historyRequest(storyboardHistoryRouter(&storyboardHistoryStub{}), http.MethodGet, "/mentionable", "")

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), "Thor")
}
