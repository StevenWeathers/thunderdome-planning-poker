package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRetroExtendPhaseTime(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	newRetro := func(phase string, limitMin int, elapsed time.Duration) string {
		return insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, phase, phase_time_limits, phase_time_start)
			VALUES ('integration', $1, $2, jsonb_build_object('brainstorm', $3::int), NOW() - make_interval(secs => $4)) RETURNING id`,
			ownerID, phase, limitMin, elapsed.Seconds())
	}
	// remaining compares against the database clock, which phase_time_start comes from
	remaining := func(t *testing.T, retroID string) float64 {
		t.Helper()
		var seconds float64
		require.NoError(t, d.DB.QueryRow(`SELECT EXTRACT(EPOCH FROM
			phase_time_start + make_interval(mins => (phase_time_limits->>'brainstorm')::int) - NOW())
			FROM thunderdome.retro WHERE id = $1`, retroID).Scan(&seconds))
		return seconds
	}

	t.Run("adds to the time left", func(t *testing.T) {
		retroID := newRetro("brainstorm", 10, 4*time.Minute)

		_, err := retros.RetroExtendPhaseTime(ctx, retroID, 5)

		require.NoError(t, err)
		assert.InDelta(t, (11 * time.Minute).Seconds(), remaining(t, retroID), 5)
	})

	t.Run("gives the full extension once time has run out", func(t *testing.T) {
		retroID := newRetro("brainstorm", 10, time.Hour)

		_, err := retros.RetroExtendPhaseTime(ctx, retroID, 1)

		require.NoError(t, err)
		assert.InDelta(t, time.Minute.Seconds(), remaining(t, retroID), 5)
	})

	t.Run("extensions accumulate", func(t *testing.T) {
		retroID := newRetro("brainstorm", 1, time.Hour)

		first, err := retros.RetroExtendPhaseTime(ctx, retroID, 5)
		require.NoError(t, err)
		second, err := retros.RetroExtendPhaseTime(ctx, retroID, 5)
		require.NoError(t, err)

		assert.Equal(t, 5*time.Minute, second.Sub(first))
	})

	t.Run("only a timed brainstorm phase can be extended", func(t *testing.T) {
		for name, retroID := range map[string]string{
			"no time limit": newRetro("brainstorm", 0, 0),
			"another phase": newRetro("group", 10, 0),
			"unknown retro": "00000000-0000-0000-0000-000000000000",
		} {
			_, err := retros.RetroExtendPhaseTime(ctx, retroID, 1)
			assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseNotTimed, name)
		}
	})
}

func TestRetroExtendPhaseTimePerPhase(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)

	// the limit of every phase after brainstorm is read from the phase_time_limits column
	for phase, limit := range map[string]string{
		"brainstorm": "(phase_time_limits->>'brainstorm')::int",
		"group":      "(phase_time_limits->>'group')::int",
		"vote":       "(phase_time_limits->>'vote')::int",
		"action":     "(phase_time_limits->>'action')::int",
	} {
		t.Run(phase+" uses its own limit", func(t *testing.T) {
			retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, phase, phase_time_limits, phase_time_start)
				VALUES ('integration', $1, $2::text, jsonb_build_object($2::text, 10), NOW() - interval '4 minutes') RETURNING id`, ownerID, phase)

			_, err := retros.RetroExtendPhaseTime(ctx, retroID, 5)

			require.NoError(t, err)
			var seconds float64
			require.NoError(t, d.DB.QueryRow(`SELECT EXTRACT(EPOCH FROM
				phase_time_start + make_interval(mins => `+limit+`) - NOW())
				FROM thunderdome.retro WHERE id = $1`, retroID).Scan(&seconds))
			assert.InDelta(t, (11 * time.Minute).Seconds(), seconds, 5)
		})
	}

	t.Run("a limit set for another phase doesn't time this one", func(t *testing.T) {
		retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, phase, phase_time_limits)
			VALUES ('integration', $1, 'group', '{"vote": 10}') RETURNING id`, ownerID)

		_, err := retros.RetroExtendPhaseTime(ctx, retroID, 1)

		assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseNotTimed)
	})
}

func TestRetroFlowSettingsAndItemEditing(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	otherID := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)

	created, err := retros.CreateRetro(ctx, ownerID, "", "integration", "", "", 3, "visible",
		false, false, false, true, templateID,
		thunderdome.RetroFlowSettings{
			PhaseLimits: thunderdome.RetroPhaseLimits{Brainstorm: 5, Group: 6, Vote: 7, Action: 8},
		})
	require.NoError(t, err)

	t.Run("create stores and returns the per phase limits", func(t *testing.T) {
		got, err := retros.RetroGetByID(created.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, 5, got.PhaseTimeLimitMin)
		assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 5, Group: 6, Vote: 7, Action: 8}, got.PhaseTimeLimits)
	})

	t.Run("edit changes them", func(t *testing.T) {
		require.NoError(t, retros.EditRetro(created.ID, "integration", "", "", 3, "visible", false, false,
			thunderdome.RetroFlowSettings{PhaseLimits: thunderdome.RetroPhaseLimits{Brainstorm: 2, Group: 1}}))

		got, err := retros.RetroGetByID(created.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, 2, got.PhaseTimeLimitMin)
		assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 2, Group: 1}, got.PhaseTimeLimits)
	})

	t.Run("edit changes cumulative voting only when it is given", func(t *testing.T) {
		yes := true
		require.NoError(t, retros.EditRetro(created.ID, "integration", "", "", 3, "visible", false, false,
			thunderdome.RetroFlowSettings{AllowCumulativeVoting: &yes}))
		got, err := retros.RetroGetByID(created.ID, ownerID)
		require.NoError(t, err)
		assert.True(t, got.AllowCumulativeVoting)

		require.NoError(t, retros.EditRetro(created.ID, "integration", "", "", 3, "visible", false, false,
			thunderdome.RetroFlowSettings{}))
		got, err = retros.RetroGetByID(created.ID, ownerID)
		require.NoError(t, err)
		assert.True(t, got.AllowCumulativeVoting, "left alone when not sent")

		no := false
		require.NoError(t, retros.EditRetro(created.ID, "integration", "", "", 3, "visible", false, false,
			thunderdome.RetroFlowSettings{AllowCumulativeVoting: &no}))
		got, err = retros.RetroGetByID(created.ID, ownerID)
		require.NoError(t, err)
		assert.False(t, got.AllowCumulativeVoting)
	})

	t.Run("phase guard reports the phase, the lock and facilitators", func(t *testing.T) {
		guard, err := retros.GetRetroPhaseGuard(ctx, created.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, "brainstorm", guard.Phase)
		assert.True(t, guard.IsFacilitator)

		guard, err = retros.GetRetroPhaseGuard(ctx, created.ID, otherID)
		require.NoError(t, err)
		assert.False(t, guard.IsFacilitator)
	})

	t.Run("update item is limited to its author unless allowed for any", func(t *testing.T) {
		_, err := retros.CreateRetroItem(created.ID, ownerID, "worked", "original")
		require.NoError(t, err)
		itemID := retros.GetRetroItems(created.ID)[0].ID

		_, err = retros.UpdateRetroItem(created.ID, itemID, otherID, false, "hijacked")
		assert.ErrorIs(t, err, thunderdome.ErrRetroItemNotAllowed)

		items, err := retros.UpdateRetroItem(created.ID, itemID, ownerID, false, "mine")
		require.NoError(t, err)
		assert.Equal(t, "mine", items[0].Content)

		items, err = retros.UpdateRetroItem(created.ID, itemID, otherID, true, "moderated")
		require.NoError(t, err)
		assert.Equal(t, "moderated", items[0].Content)

		_, err = retros.UpdateRetroItem("00000000-0000-0000-0000-000000000000", itemID, ownerID, true, "other retro")
		assert.ErrorIs(t, err, thunderdome.ErrRetroItemNotAllowed, "an item can't be changed through another retro")
	})

	t.Run("facilitator delete removes any item but only in its own retro", func(t *testing.T) {
		itemID := retros.GetRetroItems(created.ID)[0].ID

		_, err := retros.DeleteRetroItemAsFacilitator("00000000-0000-0000-0000-000000000000", itemID)
		assert.ErrorIs(t, err, thunderdome.ErrRetroItemNotAllowed)

		items, err := retros.DeleteRetroItemAsFacilitator(created.ID, itemID)
		require.NoError(t, err)
		assert.Empty(t, items)
	})
}

func TestRetroPhaseLimitsJSON(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	settings := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	_ = ownerID

	created, err := settings.CreateSettings(ctx, &thunderdome.RetroSettings{
		OrganizationID: &orgID, MaxVotes: 3, BrainstormVisibility: "visible",
		PhaseTimeLimits: thunderdome.RetroPhaseLimits{Brainstorm: 3, Group: 4, Vote: 5, Action: 6},
	})
	require.NoError(t, err)

	got, err := settings.GetSettingsByOrganization(ctx, orgID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 3, Group: 4, Vote: 5, Action: 6}, got.PhaseTimeLimits)
	assert.Equal(t, int16(3), got.PhaseTimeLimit, "the older brainstorm field is still filled in")

	created.PhaseTimeLimits.Group = 0
	_, err = settings.UpdateOrganizationSettings(ctx, created)
	require.NoError(t, err)
	got, err = settings.GetSettingsByOrganization(ctx, orgID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 3, Vote: 5, Action: 6}, got.PhaseTimeLimits)

	t.Run("a retro without limits has every phase untimed", func(t *testing.T) {
		retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('integration', $1) RETURNING id`, ownerID)

		r, err := settings.RetroGetByID(retroID, ownerID)

		require.NoError(t, err)
		assert.Equal(t, thunderdome.RetroPhaseLimits{}, r.PhaseTimeLimits)
		assert.Equal(t, 0, r.PhaseTimeLimitMin)
	})
}
