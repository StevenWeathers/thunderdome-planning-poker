package db_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// statsByDay is what is recorded, by day and then metric
func statsByDay(t *testing.T, svc *admin.Service) map[string]map[string]thunderdome.DailyStat {
	t.Helper()

	stats, err := svc.ListDailyStats(context.Background(), time.Now().AddDate(-1, 0, 0), time.Now().AddDate(0, 0, 1),
		thunderdome.DailyStatMetrics)
	require.NoError(t, err)

	days := map[string]map[string]thunderdome.DailyStat{}
	for _, s := range stats {
		if days[s.Day] == nil {
			days[s.Day] = map[string]thunderdome.DailyStat{}
		}
		days[s.Day][s.Metric] = *s
	}

	return days
}

func utcDay(daysAgo int) string {
	return time.Now().UTC().AddDate(0, 0, -daysAgo).Format(time.DateOnly)
}

// seedDailyStatRecords adds a record of each counted kind, made today
func seedDailyStatRecords(t *testing.T, d *db.Service) {
	t.Helper()

	userID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
		VALUES ('new', 'new@example.com', 'REGISTERED') RETURNING id`)
	insertUser(t, d)
	insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('org') RETURNING id`)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('team') RETURNING id`)
	projectID := insertID(t, d, `INSERT INTO thunderdome.project (name, project_key, team_id)
		VALUES ('p', 'DAY', $1) RETURNING id`, teamID)
	insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('game') RETURNING id`)
	insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('retro', $1) RETURNING id`, userID)
	insertID(t, d, `INSERT INTO thunderdome.storyboard (name, owner_id) VALUES ('board', $1) RETURNING id`, userID)
	insertID(t, d, `INSERT INTO thunderdome.sprint_review (name, owner_id) VALUES ('review', $1) RETURNING id`, userID)
	insertID(t, d, `INSERT INTO thunderdome.project_item (project_id, item_key, rank, status_id, title, type_id, created_by)
		VALUES ($1, 'DAY-1', '1', (SELECT id FROM thunderdome.item_status LIMIT 1), 'item',
		(SELECT id FROM thunderdome.item_type WHERE type_key = 'bug' AND organization_id IS NULL), $2) RETURNING id`,
		projectID, userID)
	wikiID := insertID(t, d, `INSERT INTO thunderdome.wiki (team_id) VALUES ($1) RETURNING id`, teamID)
	insertID(t, d, `INSERT INTO thunderdome.wiki_page (wiki_id, title) VALUES ($1, 'page') RETURNING id`, wikiID)
	insertID(t, d, `INSERT INTO thunderdome.diagram (project_id, name, data) VALUES ($1, 'flow', '{}') RETURNING id`, projectID)
	insertID(t, d, `INSERT INTO thunderdome.wiki_page (wiki_id, title, deleted_at)
		VALUES ($1, 'trashed', NOW()) RETURNING id`, wikiID)
}

var dailyStatKinds = []string{"users_registered", "users_guest", "organizations", "teams", "projects", "games",
	"retros", "storyboards", "work_items", "wiki_pages", "diagrams", "sprint_reviews"}

// diagrams and Sprint Reviews came after the days before recording were filled in, so none of those count them
var backfilledStatKinds = dailyStatKinds[:len(dailyStatKinds)-2]

func TestRecordDailyStats(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	seedDailyStatRecords(t, d)
	// made and last active long enough ago to be in only the longer windows, or none
	for _, ago := range []int{3, 20, 40} {
		insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, created_date, last_active)
			VALUES ('old', 'old' || ($1::int)::text || '@example.com', 'REGISTERED',
			NOW() - $1::int * INTERVAL '1 day', NOW() - $1::int * INTERVAL '1 day') RETURNING id`, ago)
	}

	require.NoError(t, svc.RecordDailyStats(ctx))
	today := statsByDay(t, svc)[utcDay(0)]
	require.Len(t, today, len(thunderdome.DailyStatMetrics))
	for _, kind := range dailyStatKinds {
		total, made := int64(1), int64(1)
		switch kind {
		case "users_registered":
			total = 4
		case "wiki_pages": // one is in the trash
			made = 2
		}
		assert.Equal(t, total, today[kind+"_total"].Value, kind)
		assert.Equal(t, made, today[kind+"_new"].Value, kind)
		assert.False(t, today[kind+"_new"].Estimated, kind)
	}
	assert.Equal(t, int64(1), today["active_users_1d"].Value, "guests are not counted")
	assert.Equal(t, int64(2), today["active_users_7d"].Value)
	assert.Equal(t, int64(3), today["active_users_30d"].Value)

	_, err := d.DB.Exec(`DELETE FROM thunderdome.poker`)
	require.NoError(t, err)
	require.NoError(t, svc.RecordDailyStats(ctx))
	again := statsByDay(t, svc)
	require.Len(t, again, 1, "no day is made up")
	require.Len(t, again[utcDay(0)], len(thunderdome.DailyStatMetrics), "no row is made twice")
	assert.Equal(t, int64(0), again[utcDay(0)]["games_total"].Value)
	assert.Equal(t, int64(1), again[utcDay(0)]["games_new"].Value, "deleting doesn't undo what was made that day")
}

func TestRecordDailyStatsByInstancesAtOnce(t *testing.T) {
	d := testDB(t)
	seedDailyStatRecords(t, d)

	var instances sync.WaitGroup
	for range 8 {
		instances.Go(func() {
			assert.NoError(t, (&admin.Service{DB: d.DB, Logger: d.Logger}).RecordDailyStats(context.Background()))
		})
	}
	instances.Wait()

	today := statsByDay(t, &admin.Service{DB: d.DB, Logger: d.Logger})[utcDay(0)]
	require.Len(t, today, len(thunderdome.DailyStatMetrics))
	assert.Equal(t, int64(1), today["teams_new"].Value, "counted once however many record it")
}

func TestRecordDailyStatsFinishesYesterdaysNewCounts(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	insertID(t, d, `INSERT INTO thunderdome.team (name, created_date)
		VALUES ('late', (date_trunc('day', NOW() AT TIME ZONE 'UTC') - INTERVAL '1 second') AT TIME ZONE 'UTC')
		RETURNING id`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.daily_stat (day, metric, value)
		SELECT (NOW() AT TIME ZONE 'UTC')::date - 1, m, 0 FROM unnest(ARRAY['teams_new', 'teams_total']) m`)
	require.NoError(t, err)

	require.NoError(t, svc.RecordDailyStats(ctx))

	yesterday := statsByDay(t, svc)[utcDay(1)]
	require.Len(t, yesterday, 2, "a day that was missed stays missing")
	assert.Equal(t, int64(1), yesterday["teams_new"].Value)
	assert.Equal(t, int64(0), yesterday["teams_total"].Value, "totals stay as they were recorded")
}

// the version before daily stats were added
const beforeDailyStats = 20261221125605

func TestDailyStatsAreBackfilled(t *testing.T) {
	d := testDB(t)
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	seedDailyStatRecords(t, d)
	require.NoError(t, goose.DownTo(d.DB, "migrations", beforeDailyStats))
	for _, table := range []string{"users", "organization", "team", "poker", "retro", "storyboard"} {
		_, err := d.DB.Exec(`UPDATE thunderdome.` + table + ` SET created_date = NOW() - INTERVAL '10 days'`)
		require.NoError(t, err)
	}
	for _, table := range []string{"project", "project_item", "wiki_page"} {
		_, err := d.DB.Exec(`UPDATE thunderdome.` + table + ` SET created_at = NOW() - INTERVAL '10 days'`)
		require.NoError(t, err)
	}
	insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('today') RETURNING id`)

	require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))

	days := statsByDay(t, svc)
	require.Len(t, days, 1, "today is left to the job, and days with nothing have no rows")
	backfilled := days[utcDay(10)]
	require.Len(t, backfilled, len(backfilledStatKinds), "only new counts, never totals or active users")
	for _, kind := range backfilledStatKinds {
		made := int64(1)
		if kind == "wiki_pages" {
			made = 2
		}
		assert.Equal(t, made, backfilled[kind+"_new"].Value, kind)
		assert.True(t, backfilled[kind+"_new"].Estimated, kind)
	}
}
