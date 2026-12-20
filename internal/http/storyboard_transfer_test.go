package http

import (
	"context"
	"database/sql"
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type transferStub struct {
	*storyboardHistoryStub
	duplicatedName string
	duplicatedTeam string
	transferred    bool
	moved          bool
	targetID       string
	err            error
}

func (s *transferStub) GetStoryboardByID(string, string) (*thunderdome.Storyboard, error) {
	return &thunderdome.Storyboard{ID: pokerBoardID, Name: "Roadmap", TeamID: "ab8e4a3c-7a1d-4d36-8d6e-0f0a54a3b8c1"}, nil
}

func (s *transferStub) DuplicateStoryboard(_ context.Context, _ string, _ string, name string, teamID string) (*thunderdome.Storyboard, error) {
	s.duplicatedName, s.duplicatedTeam = name, teamID

	return &thunderdome.Storyboard{ID: "new", Name: name}, nil
}

func (s *transferStub) TransferStoryboardStories(_ context.Context, _ string, targetID string, _ string, _ string, ids []string, move bool, _ string) (*thunderdome.StoryboardTransferResult, error) {
	s.transferred, s.moved, s.targetID = true, move, targetID
	if s.err != nil {
		return nil, s.err
	}

	return &thunderdome.StoryboardTransferResult{Stories: len(ids)}, nil
}

// teamMember says whether the person is on the storyboard's team
type teamMemberStub struct {
	attachmentTeamStub
	member bool
}

func (s teamMemberStub) TeamUserRoleByUserID(context.Context, string, string) (string, error) {
	if s.member {
		return "MEMBER", nil
	}

	return "", sql.ErrNoRows
}

func transferRouter(stub *transferStub) http.Handler {
	return transferRouterFor(stub, false)
}

func transferRouterFor(stub *transferStub, member bool) http.Handler {
	return New(Service{
		Config: &Config{FeatureStoryboard: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{TeamDataSvc: teamMemberStub{member: member}},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

const (
	transferStoryID  = "11111111-1111-4111-8111-111111111111"
	transferTargetID = "22222222-2222-4222-8222-222222222222"
	transferGoalID   = "33333333-3333-4333-8333-333333333333"
	transferColumnID = "44444444-4444-4444-8444-444444444444"
)

func transferBody(move bool) string {
	moveText := "false"
	if move {
		moveText = "true"
	}

	return `{"targetStoryboardId":"` + transferTargetID + `","goalId":"` + transferGoalID + `","columnId":"` + transferColumnID +
		`","storyIds":["` + transferStoryID + `"],"move":` + moveText + `}`
}

func TestStoryboardDuplicateRoute(t *testing.T) {
	t.Run("a facilitator copies the board under a name of their own", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{facilitator: true}}

		rec := historyRequest(transferRouter(stub), http.MethodPost, "/duplicate", `{"name":"  Next quarter "}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "Next quarter", stub.duplicatedName)
		assert.Empty(t, stub.duplicatedTeam, "a person who is not on the team gets a copy of their own")
	})

	t.Run("a copy stays on the team of a person who is on it", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{facilitator: true}}

		rec := historyRequest(transferRouterFor(stub, true), http.MethodPost, "/duplicate", "{}")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "ab8e4a3c-7a1d-4d36-8d6e-0f0a54a3b8c1", stub.duplicatedTeam)
	})

	t.Run("the copy is named after the board when no name is given", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{facilitator: true}}

		rec := historyRequest(transferRouter(stub), http.MethodPost, "/duplicate", "")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "Roadmap (copy)", stub.duplicatedName)
	})

	t.Run("a person who is not a facilitator can't", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{}}

		rec := historyRequest(transferRouter(stub), http.MethodPost, "/duplicate", "{}")

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Empty(t, stub.duplicatedName)
	})
}

func TestStoryboardTransferRoute(t *testing.T) {
	t.Run("a facilitator copies stories", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{facilitator: true}}

		rec := historyRequest(transferRouter(stub), http.MethodPost, "/stories/transfer", transferBody(false))

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"stories":1`)
		assert.True(t, stub.transferred)
		assert.False(t, stub.moved)
		assert.Equal(t, transferTargetID, stub.targetID)
	})

	t.Run("a facilitator moves stories", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{facilitator: true}}

		rec := historyRequest(transferRouter(stub), http.MethodPost, "/stories/transfer", transferBody(true))

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.True(t, stub.moved)
	})

	t.Run("nothing is done for a person who doesn't facilitate", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{}}

		rec := historyRequest(transferRouter(stub), http.MethodPost, "/stories/transfer", transferBody(false))

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.False(t, stub.transferred)
	})

	t.Run("a request that is not valid is turned down", func(t *testing.T) {
		for name, body := range map[string]string{
			"no stories":      `{"targetStoryboardId":"` + transferTargetID + `","goalId":"` + transferGoalID + `","columnId":"` + transferColumnID + `","storyIds":[]}`,
			"a bad column id": `{"targetStoryboardId":"` + transferTargetID + `","goalId":"` + transferGoalID + `","columnId":"x","storyIds":["` + transferStoryID + `"]}`,
			"not json":        `nope`,
		} {
			t.Run(name, func(t *testing.T) {
				stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{facilitator: true}}

				rec := historyRequest(transferRouter(stub), http.MethodPost, "/stories/transfer", body)

				assert.Equal(t, http.StatusBadRequest, rec.Code)
				assert.False(t, stub.transferred)
			})
		}
	})

	t.Run("a transfer the data service refuses is a bad request", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{facilitator: true}, err: thunderdome.ErrStoryboardTransferInvalid}

		rec := historyRequest(transferRouter(stub), http.MethodPost, "/stories/transfer", transferBody(false))

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func (s *transferStub) GetStoryboardTransferTargets(context.Context, string) ([]*thunderdome.StoryboardTransferTarget, error) {
	return []*thunderdome.StoryboardTransferTarget{{ID: transferTargetID, Name: "Other board"}}, nil
}

func TestStoryboardTransferTargetsRoute(t *testing.T) {
	t.Run("a facilitator is offered their storyboards", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{facilitator: true}}

		rec := historyRequest(transferRouter(stub), http.MethodGet, "/transfer-targets", "")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), "Other board")
	})

	t.Run("a person who is not a facilitator is not", func(t *testing.T) {
		stub := &transferStub{storyboardHistoryStub: &storyboardHistoryStub{}}

		rec := historyRequest(transferRouter(stub), http.MethodGet, "/transfer-targets", "")

		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}
