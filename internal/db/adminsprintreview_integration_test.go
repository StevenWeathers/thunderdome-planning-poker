package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestAdminStatsCountSprintReviews(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	ada := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('ada', 'REGISTERED') RETURNING id`)
	bo := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('bo', 'GUEST') RETURNING id`)
	review := func() string {
		return insertID(t, d, `INSERT INTO thunderdome.sprint_review (owner_id, name) VALUES ($1, 'r') RETURNING id`, ada)
	}
	join := func(reviewID, userID string, active bool) {
		exec(`INSERT INTO thunderdome.sprint_review_user (sprint_review_id, user_id, active) VALUES ($1, $2, $3)`,
			reviewID, userID, active)
	}
	// ada is in two reviews, bo in one of them, and the third has nobody connected
	first, second, third := review(), review(), review()
	join(first, ada, true)
	join(first, bo, true)
	join(second, ada, true)
	join(third, bo, false)
	itemID := insertID(t, d, `INSERT INTO thunderdome.sprint_review_item (sprint_review_id, title, position)
		VALUES ($1, 'item', 1) RETURNING id`, first)
	exec(`INSERT INTO thunderdome.sprint_review_feedback (sprint_review_id, item_id, user_id, comment)
		VALUES ($1, $2, $3, 'on the item'), ($1, NULL, $3, 'on the review')`, first, itemID, ada)

	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	area, err := svc.StatsArea(ctx, thunderdome.AdminStatsAreaSprintReviews)
	require.NoError(t, err)
	assert.Equal(t, map[string]int64{
		"sprintReviewCount": 3, "sprintReviewItemCount": 1, "sprintReviewFeedbackCount": 2,
		"activeSprintReviewCount": 2, "activeSprintReviewUserCount": 2,
	}, area.Counts)

	overview, err := svc.StatsOverview(ctx)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ActiveSessions{Sessions: 2, Users: 2}, overview.Active.SprintReview)

	stats, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int{3, 2, 3, 1, 2}, []int{stats.SprintReviewCount, stats.ActiveSprintReviewCount,
		stats.ActiveSprintReviewUserCount, stats.SprintReviewItemCount, stats.SprintReviewFeedbackCount},
		"as for retros, a person counts in each review they are connected to")
}
