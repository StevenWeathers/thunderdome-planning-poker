package http

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	pokerBoardID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	pokerStoryID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	pokerGameID  = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	pokerNewID   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

type storyboardPokerBoardStub struct {
	StoryboardDataSvc
	projectID   string
	facilitator bool
	scaleID     string
	addErr      error
	addedTo     string
	addedIDs    []string
	addedLink   string
}

func (s *storyboardPokerBoardStub) CanUserAccessStoryboard(context.Context, string, string) (bool, error) {
	return true, nil
}

func (s *storyboardPokerBoardStub) ConfirmStoryboardFacilitator(string, string) error {
	if s.facilitator {
		return nil
	}

	return errors.New("not a facilitator")
}

func (s *storyboardPokerBoardStub) GetStoryboardByID(string, string) (*thunderdome.Storyboard, error) {
	return &thunderdome.Storyboard{ID: pokerBoardID, EstimationScaleID: s.scaleID, ProjectID: s.projectID}, nil
}

func (s *storyboardPokerBoardStub) GetStoryboardGoals(string) []*thunderdome.StoryboardGoal {
	return []*thunderdome.StoryboardGoal{}
}

func (s *storyboardPokerBoardStub) GetStoryboardWorkshop(context.Context, string, string) (*thunderdome.StoryboardWorkshop, error) {
	return thunderdome.NewStoryboardWorkshop(), nil
}

func (s *storyboardPokerBoardStub) AddStoriesToGame(_ context.Context, _ string, pokerID string, storyIDs []string,
	link string,
) (int, error) {
	s.addedTo, s.addedIDs, s.addedLink = pokerID, storyIDs, link

	return len(storyIDs), s.addErr
}

type storyboardPokerGameStub struct {
	routePokerStub
	facilitators []string
	created      *thunderdome.Poker
	createdName  string
	createdScale string
	createdPts   []string
	deleted      string
}

func (s *storyboardPokerGameStub) GetGameByID(string, string) (*thunderdome.Poker, error) {
	return &thunderdome.Poker{ID: pokerGameID, Name: "Refinement", Facilitators: s.facilitators}, nil
}

func (s *storyboardPokerGameStub) GetEstimationScale(_ context.Context, id string) (*thunderdome.EstimationScale, error) {
	return &thunderdome.EstimationScale{ID: id, Values: []string{"1", "2", "3"}}, nil
}

func (s *storyboardPokerGameStub) GetDefaultPublicEstimationScale(context.Context) (*thunderdome.EstimationScale, error) {
	return &thunderdome.EstimationScale{ID: "default-scale", Values: []string{"1", "2", "3", "5"}}, nil
}

func (s *storyboardPokerGameStub) CreateGame(_ context.Context, _ string, name string, scaleID string,
	points []string, _ []*thunderdome.Story, _ bool, _ string, _ string, _ string, _ bool, _ string,
	_ thunderdome.PokerVoteTimer,
) (*thunderdome.Poker, error) {
	s.createdName, s.createdScale, s.createdPts = name, scaleID, points
	s.created = &thunderdome.Poker{ID: pokerNewID, Name: name}

	return s.created, nil
}

func (s *storyboardPokerGameStub) DeleteGame(pokerID string) error {
	s.deleted = pokerID

	return nil
}

type storyboardPokerProjectStub struct {
	ProjectDataSvc
	err        error
	associated []string
}

func (s *storyboardPokerProjectStub) AssociatePoker(_ context.Context, projectID string, pokerID string) error {
	s.associated = []string{projectID, pokerID}

	return s.err
}

var pokerProjects = &storyboardPokerProjectStub{}

func storyboardPokerRouter(board *storyboardPokerBoardStub, game *storyboardPokerGameStub, poker bool) http.Handler {
	return New(Service{
		Config: &Config{FeatureStoryboard: true, FeaturePoker: poker},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{TeamDataSvc: attachmentTeamStub{}},
		SessionServices: SessionServices{
			PokerDataSvc:      game,
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: board,
		},
		ProjectServices: ProjectServices{ProjectDataSvc: pokerProjects},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func sendToPoker(handler http.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/storyboards/"+pokerBoardID+"/poker", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestStoryboardPokerSend(t *testing.T) {
	storyIDs := `"storyIds":["` + pokerStoryID + `"]`

	t.Run("a new game gets the scale of the storyboard and its stories", func(t *testing.T) {
		board := &storyboardPokerBoardStub{facilitator: true, scaleID: "board-scale"}
		game := &storyboardPokerGameStub{}

		rec := sendToPoker(storyboardPokerRouter(board, game, true), `{`+storyIDs+`,"name":" Sprint 12 "}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), pokerNewID)
		assert.Equal(t, "Sprint 12", game.createdName)
		assert.Equal(t, "board-scale", game.createdScale)
		assert.Equal(t, []string{"1", "2", "3"}, game.createdPts)
		assert.Equal(t, pokerNewID, board.addedTo)
		assert.Equal(t, []string{pokerStoryID}, board.addedIDs)
		assert.Contains(t, board.addedLink, "/storyboard/"+pokerBoardID)
	})

	t.Run("a storyboard of a project makes a game of the project", func(t *testing.T) {
		pokerProjects = &storyboardPokerProjectStub{}
		board := &storyboardPokerBoardStub{facilitator: true, projectID: "project-1"}

		rec := sendToPoker(storyboardPokerRouter(board, &storyboardPokerGameStub{}, true), `{`+storyIDs+`,"name":"Sprint"}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, []string{"project-1", pokerNewID}, pokerProjects.associated)
	})

	t.Run("a storyboard of no project makes a game of none", func(t *testing.T) {
		pokerProjects = &storyboardPokerProjectStub{}

		rec := sendToPoker(storyboardPokerRouter(&storyboardPokerBoardStub{facilitator: true}, &storyboardPokerGameStub{}, true),
			`{`+storyIDs+`,"name":"Sprint"}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Empty(t, pokerProjects.associated)
	})

	t.Run("a game that can not join the project is not left behind", func(t *testing.T) {
		pokerProjects = &storyboardPokerProjectStub{err: errors.New("no")}
		game := &storyboardPokerGameStub{}

		rec := sendToPoker(storyboardPokerRouter(&storyboardPokerBoardStub{facilitator: true, projectID: "project-1"}, game, true),
			`{`+storyIDs+`,"name":"Sprint"}`)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.Equal(t, pokerNewID, game.deleted)
		pokerProjects = &storyboardPokerProjectStub{}
	})

	t.Run("a storyboard without a scale uses the default one", func(t *testing.T) {
		game := &storyboardPokerGameStub{}

		rec := sendToPoker(storyboardPokerRouter(&storyboardPokerBoardStub{facilitator: true}, game, true),
			`{`+storyIDs+`,"name":"Sprint"}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "default-scale", game.createdScale)
	})

	t.Run("stories are added to a game the person facilitates", func(t *testing.T) {
		board := &storyboardPokerBoardStub{facilitator: true}
		game := &storyboardPokerGameStub{facilitators: []string{ownerUserID}}

		rec := sendToPoker(storyboardPokerRouter(board, game, true), `{`+storyIDs+`,"gameId":"`+pokerGameID+`"}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Nil(t, game.created)
		assert.Equal(t, pokerGameID, board.addedTo)
		assert.Contains(t, rec.Body.String(), "Refinement")
	})

	tests := []struct {
		name   string
		board  *storyboardPokerBoardStub
		game   *storyboardPokerGameStub
		body   string
		poker  bool
		status int
	}{
		{"a game of another facilitator", &storyboardPokerBoardStub{facilitator: true},
			&storyboardPokerGameStub{facilitators: []string{"someone-else"}},
			`{"storyIds":["` + pokerStoryID + `"],"gameId":"` + pokerGameID + `"}`, true, http.StatusForbidden},
		{"someone who isn't a facilitator of the storyboard", &storyboardPokerBoardStub{},
			&storyboardPokerGameStub{}, `{"storyIds":["` + pokerStoryID + `"],"name":"Sprint"}`, true, http.StatusForbidden},
		{"neither a game nor a name", &storyboardPokerBoardStub{facilitator: true}, &storyboardPokerGameStub{},
			`{"storyIds":["` + pokerStoryID + `"]}`, true, http.StatusBadRequest},
		{"no stories", &storyboardPokerBoardStub{facilitator: true}, &storyboardPokerGameStub{},
			`{"storyIds":[],"name":"Sprint"}`, true, http.StatusBadRequest},
		{"not story ids", &storyboardPokerBoardStub{facilitator: true}, &storyboardPokerGameStub{},
			`{"storyIds":["one"],"name":"Sprint"}`, true, http.StatusBadRequest},
		{"a game id that isn't one", &storyboardPokerBoardStub{facilitator: true}, &storyboardPokerGameStub{},
			`{"storyIds":["` + pokerStoryID + `"],"gameId":"nope"}`, true, http.StatusBadRequest},
		{"not json", &storyboardPokerBoardStub{facilitator: true}, &storyboardPokerGameStub{}, `stories`, true,
			http.StatusBadRequest},
		{"without poker", &storyboardPokerBoardStub{facilitator: true}, &storyboardPokerGameStub{},
			`{"storyIds":["` + pokerStoryID + `"],"name":"Sprint"}`, false, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := sendToPoker(storyboardPokerRouter(tt.board, tt.game, tt.poker), tt.body)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Nil(t, tt.game.created)
			assert.Empty(t, tt.board.addedTo)
		})
	}

	t.Run("stories that can't be sent leave no empty game behind", func(t *testing.T) {
		board := &storyboardPokerBoardStub{facilitator: true, addErr: thunderdome.ErrStoryboardPokerStoriesInvalid}
		game := &storyboardPokerGameStub{}

		rec := sendToPoker(storyboardPokerRouter(board, game, true), `{`+storyIDs+`,"name":"Sprint"}`)

		assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		assert.Equal(t, pokerNewID, game.deleted)
	})

	t.Run("stories that can't be sent leave a game that was there as it was", func(t *testing.T) {
		board := &storyboardPokerBoardStub{facilitator: true, addErr: thunderdome.ErrStoryboardPokerStoriesInvalid}
		game := &storyboardPokerGameStub{facilitators: []string{ownerUserID}}

		rec := sendToPoker(storyboardPokerRouter(board, game, true), `{`+storyIDs+`,"gameId":"`+pokerGameID+`"}`)

		assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		assert.Empty(t, game.deleted)
	})
}

func (s *storyboardPokerGameStub) GetStories(string, string) []*thunderdome.Story {
	return []*thunderdome.Story{}
}

// disabledGameStub is a user disabled where the game belongs, and not where the storyboard does
type disabledGameStub struct{ TeamDataSvc }

func (disabledGameStub) ViewerSessionScope(_ context.Context, sessionType thunderdome.SessionType, _ string,
	_ string) (*thunderdome.SessionScope, error) {
	if sessionType == thunderdome.SessionTypePoker {
		return &thunderdome.SessionScope{Disabled: true}, nil
	}

	return nil, nil
}

func TestStoryboardPokerSendToDisabledGame(t *testing.T) {
	board := &storyboardPokerBoardStub{facilitator: true}
	handler := New(Service{
		Config: &Config{FeatureStoryboard: true, FeaturePoker: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{TeamDataSvc: disabledGameStub{}},
		SessionServices: SessionServices{
			PokerDataSvc:      &storyboardPokerGameStub{facilitators: []string{ownerUserID}},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: board,
		},
		ProjectServices: ProjectServices{ProjectDataSvc: &storyboardPokerProjectStub{}},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

	rec := sendToPoker(handler, `{"storyIds":["`+pokerStoryID+`"],"gameId":"`+pokerGameID+`"}`)

	assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	assert.Empty(t, board.addedTo)
}
