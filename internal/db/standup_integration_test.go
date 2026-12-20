package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestStandup(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	checkins := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	member := func(role string) string {
		id := insertUser(t, d)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`, f.team, id, role)
		return id
	}
	first, second, viewer := member("MEMBER"), member("ADMIN"), member("VIEWER")
	get := func() *thunderdome.Standup {
		standup, err := checkins.StandupGet(ctx, f.team)
		require.NoError(t, err)
		return standup
	}

	assert.Nil(t, get(), "none running")
	assert.ErrorIs(t, checkins.StandupStep(ctx, f.team, 0), thunderdome.ErrStandupNotFound)
	for _, outsider := range []string{viewer, insertUser(t, d)} {
		err := checkins.StandupStart(ctx, f.team, "2026-03-02", []string{first, outsider}, 0)
		assert.ErrorIs(t, err, thunderdome.ErrStandupInvalid)
	}

	require.NoError(t, checkins.StandupStart(ctx, f.team, "2026-03-02", []string{second, first}, 120))
	assert.Equal(t, &thunderdome.Standup{Date: "2026-03-02", UserIDs: []string{second, first}, TimerSeconds: 120}, get())

	require.NoError(t, checkins.StandupStep(ctx, f.team, 2), "the parking lot, after everyone")
	assert.Equal(t, 2, get().Position)
	assert.ErrorIs(t, checkins.StandupStep(ctx, f.team, 3), thunderdome.ErrStandupNotFound)

	exec(`UPDATE thunderdome.team_standup SET turn_started = NOW() - INTERVAL '2 hours' WHERE team_id = $1`, f.team)
	assert.Nil(t, get(), "left behind")

	require.NoError(t, checkins.StandupStart(ctx, f.team, "2026-03-03", []string{first}, 0))
	assert.Equal(t, 0, get().Position, "begins again")
	require.NoError(t, checkins.StandupEnd(ctx, f.team))
	assert.Nil(t, get())
}
