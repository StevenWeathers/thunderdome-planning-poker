package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestLiveCommentOwnership covers the retro items and reactions that are only changed over websockets, which belong
// to whoever added them. TestCommentThreads covers who changes comments.
func TestLiveCommentOwnership(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('integration') RETURNING id`)
	teamMember := func(role string) string {
		userID := insertUser(t, d)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`, teamID, userID, role)
		return userID
	}
	author := teamMember("MEMBER")
	owner := insertUser(t, d)

	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)
	r, err := retros.CreateRetro(ctx, owner, "", "integration", "", "", 3, "visible",
		false, false, false, false, templateID, thunderdome.RetroFlowSettings{})
	require.NoError(t, err)
	exec(`UPDATE thunderdome.retro SET team_id = $1 WHERE id = $2`, teamID, r.ID)
	_, err = retros.CreateRetroItem(r.ID, author, "worked", "integration")
	require.NoError(t, err)
	itemID := insertID(t, d, `SELECT id FROM thunderdome.retro_item WHERE retro_id = $1`, r.ID)

	facilitator := insertUser(t, d)
	exec(`INSERT INTO thunderdome.retro_facilitator (retro_id, user_id) VALUES ($1, $2)`, r.ID, facilitator)

	tests := []struct {
		name   string
		userID string
	}{
		{name: "author", userID: author},
		{name: "teammate", userID: teamMember("MEMBER")},
		{name: "outsider", userID: insertUser(t, d)},
		{name: "facilitator", userID: facilitator},
		{name: "team admin", userID: teamMember("ADMIN")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := func(allowed bool, err error, refused string) {
				t.Helper()
				if allowed {
					assert.NoError(t, err)
				} else {
					assert.EqualError(t, err, refused)
				}
			}

			isAuthor := tt.userID == author

			// reactions and feedback items belong to whoever added them, nobody moderates them
			exec(`DELETE FROM thunderdome.retro_item_reaction WHERE item_id = $1`, itemID)
			_, err := retros.ItemReactionAdd(r.ID, itemID, author, "👍")
			require.NoError(t, err)
			reactionID := insertID(t, d, `SELECT id FROM thunderdome.retro_item_reaction WHERE item_id = $1`, itemID)
			_, err = retros.ItemReactionDelete(r.ID, tt.userID, reactionID)
			check(isAuthor, err, "REACTION_CHANGE_NOT_ALLOWED")

			ownItemID := insertID(t, d, `INSERT INTO thunderdome.retro_item (retro_id, type, content, user_id)
				VALUES ($1, 'worked', 'deletable', $2) RETURNING id`, r.ID, author)
			_, err = retros.DeleteRetroItem(r.ID, tt.userID, "worked", ownItemID)
			check(isAuthor, err, "ITEM_CHANGE_NOT_ALLOWED")
			remaining := 1
			if isAuthor {
				remaining = 0
			}
			assert.Equal(t, remaining, count(t, d, `SELECT count(*) FROM thunderdome.retro_item WHERE id = $1`, ownItemID))
		})
	}
}
