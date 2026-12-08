package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRetroAnonymousItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)
	yes, no := true, false

	plain, err := retros.CreateRetro(ctx, ownerID, "", "plain", "", "", 3, "visible",
		false, false, false, true, templateID, thunderdome.RetroFlowSettings{AnonymousItems: &no})
	require.NoError(t, err)
	anonymous, err := retros.CreateRetro(ctx, ownerID, "", "anonymous", "", "", 3, "hidden",
		false, false, false, true, templateID, thunderdome.RetroFlowSettings{})
	require.NoError(t, err)

	t.Run("a retro is anonymous unless it is created otherwise", func(t *testing.T) {
		got, err := retros.RetroGetByID(plain.ID, ownerID)
		require.NoError(t, err)
		assert.False(t, got.AnonymousItems)

		got, err = retros.RetroGetByID(anonymous.ID, ownerID)
		require.NoError(t, err)
		assert.True(t, got.AnonymousItems)
		assert.True(t, anonymous.AnonymousItems)
	})

	t.Run("the view is the phase and what the retro keeps from people", func(t *testing.T) {
		view, err := retros.GetRetroView(ctx, anonymous.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true}, view)

		_, err = retros.GetRetroView(ctx, "00000000-0000-0000-0000-000000000000")
		assert.Error(t, err)
	})

	t.Run("an edit changes it only when it is given", func(t *testing.T) {
		require.NoError(t, retros.EditRetro(plain.ID, "plain", "", "", 3, "visible", false, false,
			thunderdome.RetroFlowSettings{AnonymousItems: &yes}))
		got, err := retros.RetroGetByID(plain.ID, ownerID)
		require.NoError(t, err)
		assert.True(t, got.AnonymousItems)

		require.NoError(t, retros.EditRetro(plain.ID, "plain", "", "", 3, "visible", false, false, thunderdome.RetroFlowSettings{}))
		got, err = retros.RetroGetByID(plain.ID, ownerID)
		require.NoError(t, err)
		assert.True(t, got.AnonymousItems, "left as it was")

		require.NoError(t, retros.EditRetro(plain.ID, "plain", "", "", 3, "visible", false, false,
			thunderdome.RetroFlowSettings{AnonymousItems: &no}))
		got, err = retros.RetroGetByID(plain.ID, ownerID)
		require.NoError(t, err)
		assert.False(t, got.AnonymousItems)
	})

	t.Run("advancing the phase returns the view settings for the redactor", func(t *testing.T) {
		advanced, err := retros.RetroAdvancePhase(anonymous.ID, "group")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.RetroView{Phase: "group", BrainstormVisibility: "hidden", AnonymousItems: true}, advanced.View())
	})
}

func TestRetroHiddenFeedbackRefusesComments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	authorID := insertUser(t, d)
	otherID := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)

	for _, visibility := range []string{"hidden", "visible"} {
		t.Run(visibility, func(t *testing.T) {
			r, err := retros.CreateRetro(ctx, authorID, "", visibility, "", "", 3, visibility,
				false, false, false, true, templateID, thunderdome.RetroFlowSettings{})
			require.NoError(t, err)
			items, err := retros.CreateRetroItem(r.ID, authorID, "worked", "mine")
			require.NoError(t, err)
			itemID := items[0].ID
			blocked := visibility != "visible"

			_, err = retros.ItemCommentAdd(r.ID, itemID, authorID, "own", "")
			assert.NoError(t, err, "the author may comment on their own")
			_, err = retros.ItemReactionAdd(r.ID, itemID, authorID, "👍")
			assert.NoError(t, err, "the author may react to their own")

			_, err = retros.ItemCommentAdd(r.ID, itemID, otherID, "other", "")
			if blocked {
				assert.ErrorIs(t, err, thunderdome.ErrRetroItemNotAllowed)
			} else {
				assert.NoError(t, err)
			}
			_, err = retros.ItemReactionAdd(r.ID, itemID, otherID, "👍")
			if blocked {
				assert.ErrorIs(t, err, thunderdome.ErrRetroItemNotAllowed)
			} else {
				assert.NoError(t, err)
			}

			if blocked {
				_, err = retros.RetroAdvancePhase(r.ID, "group")
				require.NoError(t, err)
				_, err = retros.ItemCommentAdd(r.ID, itemID, otherID, "other", "")
				assert.NoError(t, err, "everyone may comment once brainstorm is over")
			}
		})
	}
}

func TestRetroSettingsAnonymousItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	settings := &retro.Service{DB: d.DB, Logger: d.Logger}
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)

	created, err := settings.CreateSettings(ctx, &thunderdome.RetroSettings{
		OrganizationID: &orgID, MaxVotes: 3, BrainstormVisibility: "visible", AnonymousItems: true,
	})
	require.NoError(t, err)

	got, err := settings.GetSettingsByOrganization(ctx, orgID)
	require.NoError(t, err)
	assert.True(t, got.AnonymousItems)

	created.AnonymousItems = false
	_, err = settings.UpdateOrganizationSettings(ctx, created)
	require.NoError(t, err)
	got, err = settings.GetSettingsByOrganization(ctx, orgID)
	require.NoError(t, err)
	assert.False(t, got.AnonymousItems)
}
