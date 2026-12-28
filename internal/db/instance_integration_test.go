package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestStartingAnInstanceKeepsTheActivePeopleOfOthers(t *testing.T) {
	config := emptyDatabase(t)
	config.SharedInstances = true
	start := func(shared bool) *db.Service {
		c := *config
		c.SharedInstances = shared
		d := db.New("", &c, otelzap.New(zap.NewNop()), true)
		t.Cleanup(func() { d.StopHeartbeat(); _ = d.DB.Close() })

		return d
	}

	first := start(true)
	ctx := context.Background()
	userID := insertUser(t, first)
	scaleID := insertID(t, first, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)
	game, err := (&poker.Service{DB: first.DB, Logger: first.Logger}).CreateGame(ctx, userID, "instances", scaleID,
		[]string{"1"}, nil, false, "ceil", "", "", false, "", thunderdome.PokerVoteTimer{})
	require.NoError(t, err)
	active := func(d *db.Service) bool {
		var on bool
		require.NoError(t, d.DB.QueryRow(
			`SELECT active FROM thunderdome.poker_user WHERE poker_id = $1 AND user_id = $2`, game.ID, userID).Scan(&on))

		return on
	}
	setActive := func() {
		_, err := first.DB.Exec(`UPDATE thunderdome.poker_user SET active = true WHERE poker_id = $1`, game.ID)
		require.NoError(t, err)
	}

	t.Run("a second instance leaves alone the people connected to the first", func(t *testing.T) {
		setActive()

		second := start(true)

		assert.True(t, active(second))
	})

	t.Run("the first instance up after all have gone clears what they left", func(t *testing.T) {
		setActive()
		// every instance is gone, their last beats long past
		_, err := first.DB.Exec(`UPDATE thunderdome.instance SET beat_at = now() - interval '5 minutes'`)
		require.NoError(t, err)

		third := start(true)

		assert.False(t, active(third))
	})

	t.Run("an instance with none on record clears them too", func(t *testing.T) {
		setActive()
		var live int
		require.NoError(t, first.DB.QueryRow(`SELECT count(*) FROM thunderdome.instance WHERE beat_at > now() - interval '30 seconds'`).Scan(&live))
		require.Positive(t, live)
		_, err := first.DB.Exec(`DELETE FROM thunderdome.instance`)
		require.NoError(t, err)

		fourth := start(true)

		assert.False(t, active(fourth))
	})

	t.Run("a single instance always clears them, and keeps no record of itself", func(t *testing.T) {
		setActive()
		_, err := first.DB.Exec(`DELETE FROM thunderdome.instance`)
		require.NoError(t, err)

		alone := start(false)

		assert.False(t, active(alone))
		var rows int
		require.NoError(t, alone.DB.QueryRow(`SELECT count(*) FROM thunderdome.instance`).Scan(&rows))
		assert.Zero(t, rows)
	})
}

func TestStartingAnInstanceClearsTheActivePeopleOfSprintReviews(t *testing.T) {
	config := emptyDatabase(t)
	start := func() *db.Service {
		c := *config
		d := db.New("", &c, otelzap.New(zap.NewNop()), true)
		t.Cleanup(func() { _ = d.DB.Close() })

		return d
	}
	first := start()
	userID := insertUser(t, first)
	reviewID := insertID(t, first,
		`INSERT INTO thunderdome.sprint_review (owner_id, name) VALUES ($1, 'r') RETURNING id`, userID)
	_, err := first.DB.Exec(`INSERT INTO thunderdome.sprint_review_user (sprint_review_id, user_id, active)
		VALUES ($1, $2, TRUE)`, reviewID, userID)
	require.NoError(t, err)

	restarted := start()

	var active bool
	require.NoError(t, restarted.DB.QueryRow(
		`SELECT active FROM thunderdome.sprint_review_user WHERE sprint_review_id = $1`, reviewID).Scan(&active))
	assert.False(t, active)
}
