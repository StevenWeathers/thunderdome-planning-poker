package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestReviewReminderEmails(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	f.exec(`UPDATE thunderdome.users SET email = name || '@example.com', verified = TRUE`)
	id, err := f.create(teamScope, f.team, "self", "reporting")
	require.NoError(t, err)
	notices := &notification.Service{DB: f.s.DB, Logger: f.s.Logger}
	remind := func() {
		_, err := f.s.ReviewNotifyDue(ctx)
		require.NoError(t, err)
	}
	due := func(self, reporting int) {
		f.exec(`UPDATE thunderdome.review_cycle SET due_dates = jsonb_build_object(
			'self', ((NOW() AT TIME ZONE 'UTC')::date + $1::int)::text,
			'reporting', ((NOW() AT TIME ZONE 'UTC')::date + $2::int)::text) WHERE id = $3`, self, reporting, id)
	}
	// claimed takes what is waiting and marks it sent, giving what each person is emailed
	claimed := func() map[string][]string {
		queued, err := notices.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		sent := map[string][]string{}
		for _, q := range queued {
			assert.Equal(t, "Cycle", q.ReviewCycleName)
			sent[q.UserName] = append(sent[q.UserName], q.Type)
			require.NoError(t, notices.ItemEmailSent(ctx, q.ID))
		}

		return sent
	}
	f.exec(`UPDATE thunderdome.review_cycle SET name = 'Cycle' WHERE id = $1`, id)
	// eve has turned these emails off
	f.exec(`INSERT INTO thunderdome.user_item_email_preference (user_id, assigned) VALUES ($1, FALSE)`, f.ids["eve"])

	due(2, 2)
	remind()
	soon := []string{thunderdome.NotificationTypeReviewDue}
	assert.Equal(t, map[string][]string{"ann": soon, "dan": soon}, claimed(),
		"one each, however many reviews, and none for eve")

	// a review added for the same day is no new email
	f.exec(`UPDATE thunderdome.review_pairing SET due_reminded_date = NULL
		WHERE cycle_id = $1 AND reviewer_id = $2`, id, f.ids["ann"])
	remind()
	assert.Empty(t, claimed())

	// a later due date is
	f.exec(`UPDATE thunderdome.review_pairing SET due_reminded_date = NULL
		WHERE cycle_id = $1 AND reviewer_id = $2`, id, f.ids["ann"])
	due(2, 3)
	remind()
	assert.Equal(t, map[string][]string{"ann": soon}, claimed())

	// what no longer applies when it comes to be sent is let go
	due(-1, -1)
	remind()
	require.NoError(t, f.save(f.ids["dan"], f.pairing(id, "self", "dan", "dan"), true))
	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'reviews')`,
		f.org)
	assert.Empty(t, claimed(), "reviews are off")
	f.exec(`DELETE FROM thunderdome.organization_hidden_feature`)
	f.exec(`UPDATE thunderdome.notification SET email_last_attempt_date = NULL, email_attempts = 0`)
	assert.Equal(t, map[string][]string{"ann": {thunderdome.NotificationTypeReviewOverdue}}, claimed(),
		"dan has submitted")

	f.exec(`UPDATE thunderdome.notification SET email_pending = TRUE, email_last_attempt_date = NULL, email_attempts = 0`)
	f.exec(`UPDATE thunderdome.review_cycle SET closed_date = NOW() WHERE id = $1`, id)
	assert.Empty(t, claimed(), "closed")
}
