package db_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// every stat the dashboard showed is in one of the areas, so none is lost with it
func TestAdminStatsAreasHoldEveryStat(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}

	old, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	encoded, err := json.Marshal(old)
	require.NoError(t, err)
	var stats map[string]any
	require.NoError(t, json.Unmarshal(encoded, &stats))

	held := map[string]int{}
	for _, name := range thunderdome.AdminStatsAreas {
		area, areaErr := svc.StatsArea(ctx, name)
		require.NoError(t, areaErr, name)
		for key := range area.Counts {
			held[key]++
		}
		for key := range area.Breakdowns {
			held[key]++
		}
	}
	// open support tickets are on the dashboard itself
	delete(stats, "openSupportTicketCount")

	for key := range stats {
		assert.Equal(t, 1, held[key], key)
	}
	assert.Len(t, held, len(stats))
}

func TestAdminStatsPokerGamesByType(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	ada := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('ada', 'REGISTERED') RETURNING id`)
	game := func(columns, values string) {
		insertID(t, d, `INSERT INTO thunderdome.poker (owner_id, name`+columns+`)
			VALUES ($1, 'g'`+values+`) RETURNING id`, ada)
	}
	game("", "")
	game(", voting_mode", ", 'sync'")
	game(", voting_mode, async_phase", ", 'async', 'voting'")

	counts := func(svc *admin.Service) []int64 {
		t.Helper()
		poker, err := svc.StatsArea(ctx, thunderdome.AdminStatsAreaPoker)
		require.NoError(t, err)
		return []int64{poker.Counts["liveBattleCount"], poker.Counts["asyncBattleCount"], poker.Counts["affinityBattleCount"]}
	}
	assert.Equal(t, []int64{2, 1, 0}, counts(&admin.Service{DB: d.DB, Logger: d.Logger}))

	game(", voting_mode, affinity_phase", ", 'affinity', 'setup'")
	// a new service, as totals are cached for a minute
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	assert.Equal(t, []int64{2, 1, 1}, counts(svc))

	stats, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int{2, 1, 1}, []int{stats.LivePokerCount, stats.AsyncPokerCount, stats.AffinityPokerCount})
}

func TestAdminStatsOverviewAndAreas(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	ada := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
		VALUES ('ada', 'ada@example.com', 'REGISTERED') RETURNING id`)
	guest := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('guest', 'GUEST') RETURNING id`)
	insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('org') RETURNING id`)
	insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('team') RETURNING id`)
	insertID(t, d, `INSERT INTO thunderdome.subscription (user_id, customer_id, subscription_id, type, expires)
		VALUES ($1, 'c1', 's1', 'user', NOW() + INTERVAL '1 day') RETURNING id`, ada)
	insertID(t, d, `INSERT INTO thunderdome.subscription (user_id, customer_id, subscription_id, type, expires)
		VALUES ($1, 'c2', 's2', 'user', NOW() - INTERVAL '1 day') RETURNING id`, ada)

	// ada and the guest are in one game and ada also in a second, a third has nobody connected
	game := func(users ...string) {
		id := insertID(t, d, `INSERT INTO thunderdome.poker (owner_id, name) VALUES ($1, 'g') RETURNING id`, ada)
		for _, user := range users {
			exec(`INSERT INTO thunderdome.poker_user (poker_id, user_id, active) VALUES ($1, $2, TRUE)`, id, user)
		}
	}
	game(ada, guest)
	game(ada)
	game()
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (owner_id, name) VALUES ($1, 'r') RETURNING id`, ada)
	exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id, active) VALUES ($1, $2, TRUE)`, retroID, ada)

	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	overview, err := svc.StatsOverview(ctx)
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.AdminStatsOverview{
		RegisteredUserCount: 1, UnregisteredUserCount: 1, OrganizationCount: 1, TeamCount: 1,
		ActiveSubscriptionCount: 1,
		Active: thunderdome.ActiveNow{
			Poker: thunderdome.ActiveSessions{Sessions: 2, Users: 2},
			Retro: thunderdome.ActiveSessions{Sessions: 1, Users: 1},
		},
	}, overview)

	poker, err := svc.StatsArea(ctx, thunderdome.AdminStatsAreaPoker)
	require.NoError(t, err)
	assert.EqualValues(t, 3, poker.Counts["battleCount"])
	assert.EqualValues(t, 2, poker.Counts["activeBattleCount"])
	assert.EqualValues(t, 2, poker.Counts["activeBattleUserCount"], "one person in two games counts once")

	// totals are cached for a minute, what is active now and open tickets are not
	insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('later') RETURNING id`)
	exec(`UPDATE thunderdome.poker_user SET active = FALSE`)
	insertID(t, d, `INSERT INTO thunderdome.support_ticket (user_id, full_name, email, inquiry)
		VALUES ($1, 'ada', 'ada@example.com', 'help') RETURNING id`, ada)
	game()

	overview, err = svc.StatsOverview(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, overview.OrganizationCount)
	assert.Equal(t, thunderdome.ActiveSessions{}, overview.Active.Poker)
	assert.Equal(t, 1, overview.OpenSupportTicketCount)

	poker, err = svc.StatsArea(ctx, thunderdome.AdminStatsAreaPoker)
	require.NoError(t, err)
	assert.EqualValues(t, 3, poker.Counts["battleCount"])
	assert.EqualValues(t, 0, poker.Counts["activeBattleCount"])

	// the API Keys page pages by this count, so a deleted key is gone from it at once
	keys := func() int64 {
		users, usersErr := svc.StatsArea(ctx, thunderdome.AdminStatsAreaUsers)
		require.NoError(t, usersErr)
		return users.Counts["apikeyCount"]
	}
	insertID(t, d, `INSERT INTO thunderdome.api_key (id, user_id, name) VALUES ('stats.key', $1, 'k') RETURNING id`, ada)
	assert.EqualValues(t, 1, keys())
	exec(`DELETE FROM thunderdome.api_key`)
	assert.EqualValues(t, 0, keys())

	_, err = svc.StatsArea(ctx, "nope")
	assert.ErrorIs(t, err, thunderdome.ErrAdminStatsAreaNotFound)
}
