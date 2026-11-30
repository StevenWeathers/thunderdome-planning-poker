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
		return insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, phase, phase_time_limit_min, phase_time_start)
			VALUES ('integration', $1, $2, $3, NOW() - make_interval(secs => $4)) RETURNING id`,
			ownerID, phase, limitMin, elapsed.Seconds())
	}
	// remaining compares against the database clock, which phase_time_start comes from
	remaining := func(t *testing.T, retroID string) float64 {
		t.Helper()
		var seconds float64
		require.NoError(t, d.DB.QueryRow(`SELECT EXTRACT(EPOCH FROM
			phase_time_start + make_interval(mins => phase_time_limit_min) - NOW())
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
