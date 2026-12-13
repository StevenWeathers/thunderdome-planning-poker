package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/apikey"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDisabledUsersLoseAccess(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	keys := &apikey.Service{DB: d.DB, Logger: d.Logger}

	guestID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
		VALUES ('integration', 'disabled@example.com', 'GUEST') RETURNING id`)
	key, err := keys.GenerateAPIKey(ctx, guestID, "integration", "")
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.api_key SET active = TRUE WHERE user_id = $1`, guestID)
	require.NoError(t, err)

	_, err = keys.GetAPIKeyUser(ctx, key.Key)
	require.NoError(t, err)
	_, err = users.GetGuestUserByID(ctx, guestID)
	require.NoError(t, err)

	_, err = d.DB.Exec(`UPDATE thunderdome.users SET disabled = TRUE WHERE id = $1`, guestID)
	require.NoError(t, err)

	_, err = keys.GetAPIKeyUser(ctx, key.Key)
	assert.Error(t, err, "disabled user's API key")
	_, err = users.GetGuestUserByID(ctx, guestID)
	assert.Error(t, err, "disabled guest")
}

func TestRetroReferencesStayInTheRetro(t *testing.T) {
	d := testDB(t)
	ownerID, strangerID := insertUser(t, d), insertUser(t, d)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	newRetro := func() string {
		return insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('integration', $1) RETURNING id`,
			ownerID)
	}
	retroID, otherRetroID := newRetro(), newRetro()
	newGroup := func(retro string) string {
		return insertID(t, d, `INSERT INTO thunderdome.retro_group (retro_id) VALUES ($1) RETURNING id`, retro)
	}
	groupID, otherGroupID := newGroup(retroID), newGroup(otherRetroID)
	itemID := insertID(t, d, `INSERT INTO thunderdome.retro_item (retro_id, group_id, type, content, user_id)
		VALUES ($1, $2, 'worked', 'mine', $3) RETURNING id`, retroID, newGroup(retroID), ownerID)

	t.Run("items only move to groups of their retro", func(t *testing.T) {
		_, err := retros.GroupRetroItem(retroID, itemID, otherGroupID)
		assert.Error(t, err)
		_, err = retros.GroupRetroItem(retroID, itemID, groupID)
		assert.NoError(t, err)
	})

	t.Run("only participants and team members can be assigned", func(t *testing.T) {
		actionID := insertID(t, d, `INSERT INTO thunderdome.retro_action (retro_id, content)
			VALUES ($1, 'action') RETURNING id`, retroID)
		assignees := func() int {
			return count(t, d, `SELECT count(*) FROM thunderdome.retro_action_assignee WHERE action_id = $1`, actionID)
		}

		_, err := retros.RetroActionAssigneeAdd(retroID, actionID, strangerID)
		require.NoError(t, err)
		assert.Equal(t, 0, assignees())

		_, err = d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2)`, retroID, strangerID)
		require.NoError(t, err)
		_, err = retros.RetroActionAssigneeAdd(retroID, actionID, strangerID)
		require.NoError(t, err)
		assert.Equal(t, 1, assignees())
	})
}

func TestPokerAccess(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy(),
		AESHashKey: "integration-test-key"}
	ownerID, otherID := insertUser(t, d), insertUser(t, d)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)
	newTeam := func(members ...string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('integration') RETURNING id`)
		for _, member := range members {
			_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
				id, member)
			require.NoError(t, err)
		}
		return id
	}
	newGame := func(t *testing.T, autoFinish bool, joinCode string) (string, string) {
		t.Helper()
		g, err := games.CreateGame(ctx, ownerID, "integration", scaleID, []string{"1"}, nil, autoFinish, "ceil",
			joinCode, "", false, "", thunderdome.PokerVoteTimer{})
		require.NoError(t, err)
		_, err = games.CreateStory(g.ID, "secret story", "story", "", "", "", "", 1)
		require.NoError(t, err)
		storyID := insertID(t, d, `SELECT id FROM thunderdome.poker_story WHERE poker_id = $1`, g.ID)
		_, err = games.ActivateStoryVoting(g.ID, storyID)
		require.NoError(t, err)
		return g.ID, storyID
	}

	t.Run("games only move between the user's teams", func(t *testing.T) {
		gameID, _ := newGame(t, false, "")
		mine, theirs := newTeam(ownerID), newTeam(otherID)

		assert.NoError(t, games.ConfirmTeamChange(gameID, ownerID, ""), "unchanged")
		assert.NoError(t, games.ConfirmTeamChange(gameID, ownerID, mine))
		assert.Error(t, games.ConfirmTeamChange(gameID, ownerID, theirs))

		_, err := d.DB.Exec(`UPDATE thunderdome.poker SET team_id = $2 WHERE id = $1`, gameID, theirs)
		require.NoError(t, err)
		assert.NoError(t, games.ConfirmTeamChange(gameID, ownerID, theirs), "unchanged")
		assert.Error(t, games.ConfirmTeamChange(gameID, ownerID, mine), "leaving another's team")
		assert.Error(t, games.ConfirmTeamChange(gameID, ownerID, ""), "detaching from another's team")
	})

	t.Run("the game decides whether voting finishes on its own", func(t *testing.T) {
		for _, autoFinish := range []bool{false, true} {
			gameID, storyID := newGame(t, autoFinish, "")

			_, finish, err := games.SetVote(gameID, ownerID, storyID, "1")

			require.NoError(t, err)
			assert.Equal(t, autoFinish, finish)
		}
	})

	t.Run("game lists hide votes and unjoined stories", func(t *testing.T) {
		gameID, storyID := newGame(t, false, "join-code")
		_, _, err := games.SetVote(gameID, ownerID, storyID, "1")
		require.NoError(t, err)
		teamID := newTeam(otherID)
		_, err = d.DB.Exec(`UPDATE thunderdome.poker SET team_id = $2 WHERE id = $1`, gameID, teamID)
		require.NoError(t, err)

		listed := func(userID string) *thunderdome.Story {
			list, _, err := games.GetGamesByUser(userID, 100, 0)
			require.NoError(t, err)
			for _, g := range list {
				if g.ID == gameID {
					require.Len(t, g.Stories, 1)
					return g.Stories[0]
				}
			}
			t.Fatal("game not listed")
			return nil
		}

		assert.Empty(t, listed(ownerID).Votes)
		assert.Equal(t, "secret story", listed(ownerID).Name)
		assert.Empty(t, listed(otherID).Votes)
		assert.Empty(t, listed(otherID).Name)
	})
}

func TestOidcLinkingRequiresVerifiedEmail(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	auths := &auth.Service{DB: d.DB, Logger: d.Logger}
	const email = "linked@example.com"
	userID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type) VALUES ('integration', $1, 'REGISTERED')
		RETURNING id`, email)
	identities := func() int {
		return count(t, d, `SELECT count(*) FROM thunderdome.auth_identity WHERE user_id = $1`, userID)
	}

	_, _, err := auths.OauthUpsertUser(ctx, "oidc", "unverified", email, false, "integration", "", true)
	assert.ErrorIs(t, err, thunderdome.ErrOauthEmailNotVerified)
	assert.Equal(t, 0, identities())

	linked, _, err := auths.OauthUpsertUser(ctx, "oidc", "verified", email, true, "integration", "", true)
	require.NoError(t, err)
	assert.Equal(t, userID, linked.ID)

	// without the requirement the provider's email is trusted as before
	linked, _, err = auths.OauthUpsertUser(ctx, "other", "unverified", email, false, "integration", "", false)
	require.NoError(t, err)
	assert.Equal(t, userID, linked.ID)
}
