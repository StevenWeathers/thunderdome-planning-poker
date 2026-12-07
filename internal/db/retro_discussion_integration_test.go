package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRetroDiscussionPhase(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)
	no := false

	create := func(name string, flow thunderdome.RetroFlowSettings) *thunderdome.Retro {
		r, err := retros.CreateRetro(ctx, ownerID, "", name, "", "", 3, "visible",
			false, false, false, true, templateID, flow)
		require.NoError(t, err)

		return r
	}
	// a retro with two groups, the second with the most votes, ready to move out of the group phase
	withGroups := func(name string) (*thunderdome.Retro, string, string) {
		r := create(name, thunderdome.RetroFlowSettings{})
		for _, content := range []string{"first", "second"} {
			_, err := retros.CreateRetroItem(r.ID, ownerID, "worked", content)
			require.NoError(t, err)
		}
		groups := retros.GetRetroGroups(r.ID)
		require.Len(t, groups, 2)

		return r, groups[0].ID, groups[1].ID
	}
	vote := func(retroID, groupID string, count int) {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_group_vote (retro_id, group_id, user_id, vote_count)
			VALUES ($1, $2, $3, $4)`, retroID, groupID, ownerID, count)
		require.NoError(t, err)
	}

	t.Run("a retro has a discussion unless it is created without one", func(t *testing.T) {
		with := create("with", thunderdome.RetroFlowSettings{})
		without := create("without", thunderdome.RetroFlowSettings{DiscussionPhase: &no})

		got, err := retros.RetroGetByID(with.ID, ownerID)
		require.NoError(t, err)
		assert.True(t, got.DiscussionPhase)
		got, err = retros.RetroGetByID(without.ID, ownerID)
		require.NoError(t, err)
		assert.False(t, got.DiscussionPhase)
	})

	t.Run("an edit changes it only when given, and not while discussing", func(t *testing.T) {
		r, _, second := withGroups("edit")
		vote(r.ID, second, 2)
		edit := func(flow thunderdome.RetroFlowSettings) {
			require.NoError(t, retros.EditRetro(r.ID, "edit", "", "", 3, "visible", false, false, flow))
		}
		discussion := func() bool {
			got, err := retros.RetroGetByID(r.ID, ownerID)
			require.NoError(t, err)

			return got.DiscussionPhase
		}

		edit(thunderdome.RetroFlowSettings{DiscussionPhase: &no})
		assert.False(t, discussion())
		edit(thunderdome.RetroFlowSettings{})
		assert.False(t, discussion(), "left as it was")

		yes := true
		edit(thunderdome.RetroFlowSettings{DiscussionPhase: &yes})
		require.True(t, discussion())
		_, err := retros.RetroAdvancePhase(r.ID, "discuss")
		require.NoError(t, err)
		edit(thunderdome.RetroFlowSettings{DiscussionPhase: &no})
		assert.True(t, discussion(), "a retro that is discussing keeps its phase")
	})

	t.Run("the discussion starts on the group with the most votes", func(t *testing.T) {
		r, first, second := withGroups("start")
		vote(r.ID, first, 1)
		vote(r.ID, second, 3)

		advanced, err := retros.RetroAdvancePhase(r.ID, "discuss")
		require.NoError(t, err)

		assert.Equal(t, "discuss", advanced.Phase)
		assert.Equal(t, second, advanced.FocusGroupID)
		assert.True(t, advanced.DiscussionPhase)
	})

	t.Run("groups nobody voted for come after, in the order they were made", func(t *testing.T) {
		r, first, _ := withGroups("no votes")

		advanced, err := retros.RetroAdvancePhase(r.ID, "discuss")
		require.NoError(t, err)

		assert.Equal(t, first, advanced.FocusGroupID)
	})

	t.Run("a retro without a discussion can't be moved into one", func(t *testing.T) {
		r := create("skips", thunderdome.RetroFlowSettings{DiscussionPhase: &no})

		_, err := retros.RetroAdvancePhase(r.ID, "discuss")

		assert.ErrorIs(t, err, thunderdome.ErrRetroInvalidPhase)
	})

	t.Run("automatic advances follow the flow the retro has", func(t *testing.T) {
		with, _, _ := withGroups("auto with")
		_, err := retros.RetroAdvancePhase(with.ID, "vote")
		require.NoError(t, err)

		_, err = retros.RetroAutoAdvancePhase(with.ID, "action")
		assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseAlreadyChanged, "the discussion comes first")
		advanced, err := retros.RetroAutoAdvancePhase(with.ID, "discuss")
		require.NoError(t, err)
		assert.Equal(t, "discuss", advanced.Phase)
		_, err = retros.RetroAutoAdvancePhase(with.ID, "action")
		assert.ErrorIs(t, err, thunderdome.ErrRetroInvalidPhase, "only a facilitator ends the discussion")

		without := create("auto without", thunderdome.RetroFlowSettings{DiscussionPhase: &no})
		_, err = retros.RetroAdvancePhase(without.ID, "vote")
		require.NoError(t, err)
		advanced, err = retros.RetroAutoAdvancePhase(without.ID, "action")
		require.NoError(t, err)
		assert.Equal(t, "action", advanced.Phase)
	})

	t.Run("a facilitator picks the group and marks it discussed", func(t *testing.T) {
		r, first, second := withGroups("focus")
		vote(r.ID, second, 1)
		other, otherGroup, _ := withGroups("another retro")

		_, err := retros.RetroFocusGroup(ctx, r.ID, first)
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupNotDiscussable, "not before the discussion")
		assert.ErrorIs(t, retros.RetroGroupDiscussed(ctx, r.ID, first, true), thunderdome.ErrRetroGroupNotDiscussable)

		_, err = retros.RetroAdvancePhase(r.ID, "discuss")
		require.NoError(t, err)

		start, err := retros.RetroFocusGroup(ctx, r.ID, first)
		require.NoError(t, err)
		assert.False(t, start.IsZero())
		got, err := retros.RetroGetByID(r.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, first, got.FocusGroupID)
		assert.True(t, got.PhaseTimeStart.Equal(start), "its time starts over")

		_, err = retros.RetroFocusGroup(ctx, r.ID, otherGroup)
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupNotDiscussable, "a group of another retro")
		assert.ErrorIs(t, retros.RetroGroupDiscussed(ctx, r.ID, otherGroup, true), thunderdome.ErrRetroGroupNotDiscussable)
		_ = other

		require.NoError(t, retros.RetroGroupDiscussed(ctx, r.ID, first, true))
		discussed := map[string]bool{}
		for _, g := range retros.GetRetroGroups(r.ID) {
			discussed[g.ID] = g.Discussed
		}
		assert.Equal(t, map[string]bool{first: true, second: false}, discussed)
		require.NoError(t, retros.RetroGroupDiscussed(ctx, r.ID, first, false))
		assert.False(t, retros.GetRetroGroups(r.ID)[0].Discussed)
	})

	t.Run("the discussion has a time of its own that can be extended", func(t *testing.T) {
		r := create("timed", thunderdome.RetroFlowSettings{PhaseLimits: thunderdome.RetroPhaseLimits{Discuss: 5}})
		_, err := retros.RetroAdvancePhase(r.ID, "discuss")
		require.NoError(t, err)

		got, err := retros.RetroGetByID(r.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, 5, got.PhaseTimeLimit())
		_, err = retros.RetroExtendPhaseTime(ctx, r.ID, 2)
		assert.NoError(t, err)
	})

	t.Run("going back to voting starts the discussion over", func(t *testing.T) {
		r, first, second := withGroups("again")
		vote(r.ID, second, 1)
		_, err := retros.RetroAdvancePhase(r.ID, "discuss")
		require.NoError(t, err)
		require.NoError(t, retros.RetroGroupDiscussed(ctx, r.ID, first, true))

		_, err = retros.RetroAdvancePhase(r.ID, "group")
		require.NoError(t, err)
		advanced, err := retros.RetroAdvancePhase(r.ID, "vote")
		require.NoError(t, err)

		assert.Empty(t, advanced.FocusGroupID)
		for _, g := range retros.GetRetroGroups(r.ID) {
			assert.False(t, g.Discussed)
		}
	})
}

func TestRetroSettingsDiscussionPhase(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	settings := &retro.Service{DB: d.DB, Logger: d.Logger}
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)

	created, err := settings.CreateSettings(ctx, &thunderdome.RetroSettings{
		OrganizationID: &orgID, MaxVotes: 3, BrainstormVisibility: "visible", DiscussionPhase: false,
	})
	require.NoError(t, err)

	got, err := settings.GetSettingsByOrganization(ctx, orgID)
	require.NoError(t, err)
	assert.False(t, got.DiscussionPhase)

	created.DiscussionPhase = true
	_, err = settings.UpdateOrganizationSettings(ctx, created)
	require.NoError(t, err)
	got, err = settings.GetSettingsByOrganization(ctx, orgID)
	require.NoError(t, err)
	assert.True(t, got.DiscussionPhase)
}
