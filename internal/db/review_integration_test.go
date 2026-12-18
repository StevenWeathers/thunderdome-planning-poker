package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var words = thunderdome.ReviewAnswers{"q": {Text: "<p>secret words</p>"}}

// save writes on whatever the review is at
func (f *cycleFixture) save(userID string, pairingID string, submit bool) error {
	var revision int
	require.NoError(f.t, f.s.DB.QueryRow(`SELECT revision FROM thunderdome.review_pairing WHERE id = $1`, pairingID).
		Scan(&revision))
	_, err := f.s.ReviewSave(context.Background(), userID, pairingID, words, submit, revision)

	return err
}

// pairing finds who writes the kind of review about the subject, whatever runs the cycle
func (f *cycleFixture) pairing(cycleID, kind, reviewer, subject string) string {
	var id string
	require.NoError(f.t, f.s.DB.QueryRow(`SELECT id FROM thunderdome.review_pairing
		WHERE cycle_id = $1 AND review_type = $2 AND reviewer_id = $3 AND subject_id = $4`,
		cycleID, kind, f.ids[reviewer], f.ids[subject]).Scan(&id), "no %s review of %s by %s", kind, subject, reviewer)

	return id
}

func TestReviewsAreTheirAuthorsUntilSubmittedAndThenLocked(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(orgScope, f.org, "self", "reporting", "upward")
	require.NoError(t, err)
	review := f.pairing(id, "reporting", "ann", "dan")

	// nobody else reads or writes it: not the subject, the lead above, or an HR reviewer
	require.NoError(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, id, []string{f.ids["cat"]}))
	for _, name := range []string{"dan", "boss", "cat", "outsider"} {
		_, err := f.s.Review(ctx, f.ids[name], review)
		assert.ErrorIs(t, err, thunderdome.ErrReviewNotFound, name)
		assert.ErrorIs(t, f.save(f.ids[name], review, true), thunderdome.ErrReviewNotFound, name)
	}

	require.NoError(t, f.save(f.ids["ann"], review, false))
	form, err := f.s.Review(ctx, f.ids["ann"], review)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ReviewStatusDraft, form.Status)
	assert.Equal(t, words, form.Answers)
	assert.Equal(t, "cat", form.HRReviewers[0].Name, "named before writing")
	for _, p := range f.detail(orgScope, f.org, id).Pairings {
		if p.ID == review {
			assert.Equal(t, thunderdome.ReviewStatusDraft, p.Status)
		}
		if p.Type == "upward" {
			assert.Empty(t, p.Status, "upward authors aren't picked out")
		}
	}

	require.NoError(t, f.save(f.ids["ann"], review, true))
	assert.ErrorIs(t, f.save(f.ids["ann"], review, false), thunderdome.ErrReviewSubmitted)
	assert.ErrorIs(t, f.s.ReviewCycleRemovePairing(ctx, orgScope, f.org, id, f.ids["viewer"], review),
		thunderdome.ErrReviewSubmitted)
	assert.ErrorIs(t, f.s.ReviewCycleDelete(ctx, orgScope, f.org, id), thunderdome.ErrReviewCycleHasReviews)
	cycles, err := f.s.ReviewCycles(ctx, orgScope, f.org, f.ids["viewer"])
	require.NoError(t, err)
	assert.Equal(t, 1, cycles[0].SubmittedCount)

	// once one upward review is in, none of that person's can be removed
	require.NoError(t, f.save(f.ids["dan"], f.pairing(id, "upward", "dan", "ann"), true))
	assert.ErrorIs(t, f.s.ReviewCycleRemovePairing(ctx, orgScope, f.org, id, f.ids["viewer"],
		f.pairing(id, "upward", "eve", "ann")), thunderdome.ErrReviewSubmitted)

	// kept without a name when its author's account goes
	f.exec(`DELETE FROM thunderdome.users WHERE id = $1`, f.ids["ann"])
	for _, p := range f.detail(orgScope, f.org, id).Pairings {
		if p.ID == review {
			assert.Empty(t, p.Reviewer.ID)
			assert.Equal(t, thunderdome.ReviewStatusSubmitted, p.Status)

			return
		}
	}
	t.Error("the submitted review is gone")
}

func TestReviewClosingSwitchesAndDepartures(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(orgScope, f.org, "self")
	require.NoError(t, err)
	review := f.pairing(id, "self", "dan", "dan")

	assert.ErrorIs(t, f.s.ReviewCycleSetClosed(ctx, teamScope, f.team, id, true), thunderdome.ErrReviewCycleNotFound)
	require.NoError(t, f.s.ReviewCycleSetClosed(ctx, orgScope, f.org, id, true))
	assert.ErrorIs(t, f.save(f.ids["dan"], review, false), thunderdome.ErrReviewCycleClosed)
	require.NoError(t, f.s.ReviewCycleSetClosed(ctx, orgScope, f.org, id, false))
	require.NoError(t, f.save(f.ids["dan"], review, false))

	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'reviews')`, f.org)
	assert.ErrorIs(t, f.save(f.ids["dan"], review, false), thunderdome.ErrReviewNotFound)
	f.exec(`DELETE FROM thunderdome.organization_hidden_feature`)
	f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, f.ids["dan"])
	_, err = f.s.Review(ctx, f.ids["dan"], review)
	assert.ErrorIs(t, err, thunderdome.ErrReviewNotFound, "gone with membership")
}

func TestReviewReassignment(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(orgScope, f.org, "reporting")
	require.NoError(t, err)
	review := f.pairing(id, "reporting", "ann", "dan")
	require.NoError(t, f.save(f.ids["ann"], review, false))

	reassign := func(actor, to string) error {
		return f.s.ReviewCycleReassign(ctx, orgScope, f.org, id, f.ids[actor], review, f.ids[to])
	}
	assert.ErrorIs(t, reassign("viewer", "boss"), thunderdome.ErrReviewCyclePairingInvalid, "boss doesn't lead dan")
	// dan's lead changes from ann to boss
	f.exec(`UPDATE thunderdome.organization_reporting_link SET lead_id = $1 WHERE user_id = $2`, f.ids["boss"], f.ids["dan"])
	assert.ErrorIs(t, reassign("dan", "boss"), thunderdome.ErrReviewCycleOwnReview)
	assert.ErrorIs(t, f.s.ReviewCycleReassign(ctx, teamScope, f.team, id, f.ids["viewer"], review, f.ids["boss"]),
		thunderdome.ErrReviewCycleNotFound)
	require.NoError(t, reassign("viewer", "boss"))

	_, err = f.s.Review(ctx, f.ids["ann"], review)
	assert.ErrorIs(t, err, thunderdome.ErrReviewNotFound, "the old reviewer loses it")
	form, err := f.s.Review(ctx, f.ids["boss"], review)
	require.NoError(t, err)
	assert.Empty(t, form.Answers, "the new reviewer never sees the draft")
	assert.Equal(t, thunderdome.ReviewStatusNotStarted, form.Status)

	require.NoError(t, f.save(f.ids["boss"], review, true))
	assert.ErrorIs(t, reassign("viewer", "ann"), thunderdome.ErrReviewSubmitted)
}

func TestReviewReminders(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(teamScope, f.team, "self", "reporting")
	require.NoError(t, err)
	notify := func() int {
		sent, err := f.s.ReviewNotifyDue(ctx)
		require.NoError(t, err)

		return sent
	}
	due := func(days int) {
		f.exec(`UPDATE thunderdome.review_cycle SET due_dates = jsonb_build_object(
			'self', ((NOW() AT TIME ZONE 'UTC')::date + $1::int)::text,
			'reporting', ((NOW() AT TIME ZONE 'UTC')::date + $1::int)::text) WHERE id = $2`, days, id)
	}

	due(10)
	assert.Equal(t, 0, notify())
	require.NoError(t, f.save(f.ids["eve"], f.pairing(id, "self", "eve", "eve"), true))
	due(2)
	assert.Equal(t, 2, notify(), "dan, and ann once for both reports; eve has submitted")
	assert.Equal(t, 0, notify(), "once")
	due(-1)
	assert.Equal(t, 2, notify())
	mine, err := f.s.ReviewParticipations(ctx, f.ids["dan"])
	require.NoError(t, err)
	assert.True(t, mine[0].Reviews[0].Overdue)
	shown := func() int {
		list, err := (&notification.Service{DB: f.s.DB, Logger: f.s.Logger}).GetUserNotifications(ctx, f.ids["dan"], true, true)
		require.NoError(t, err)

		return len(list)
	}
	assert.Equal(t, 2, shown(), "one due, one overdue")

	require.NoError(t, f.s.ReviewCycleSetClosed(ctx, teamScope, f.team, id, true))
	f.exec(`UPDATE thunderdome.review_pairing SET overdue_reminded_date = NULL`)
	assert.Equal(t, 0, notify(), "closed")
	assert.Equal(t, 0, shown(), "nothing left to write")
}

func TestReviewSavesAndLeavers(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(orgScope, f.org, "self", "reporting", "upward")
	require.NoError(t, err)
	review := f.pairing(id, "reporting", "ann", "dan")

	// an older copy can't replace a newer one
	revision, err := f.s.ReviewSave(ctx, f.ids["ann"], review, words, false, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, revision)
	_, err = f.s.ReviewSave(ctx, f.ids["ann"], review, words, true, 0)
	assert.ErrorIs(t, err, thunderdome.ErrReviewChanged)

	// one's own upward reviews don't show in the counts
	require.NoError(t, f.save(f.ids["dan"], f.pairing(id, "upward", "dan", "ann"), true))
	submitted := func(reader string) int {
		cycles, err := f.s.ReviewCycles(ctx, orgScope, f.org, f.ids[reader])
		require.NoError(t, err)

		return cycles[0].SubmittedCount
	}
	assert.Equal(t, 0, submitted("ann"))
	assert.Equal(t, 1, submitted("boss"))

	// no one new reads what is already in
	assert.ErrorIs(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, id, []string{f.ids["cat"]}),
		thunderdome.ErrReviewCycleHRLate)
	require.NoError(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, id, []string{}))

	// a closed cycle is left as it is
	require.NoError(t, f.s.ReviewCycleSetClosed(ctx, orgScope, f.org, id, true))
	assert.ErrorIs(t, f.s.ReviewCycleRemovePairing(ctx, orgScope, f.org, id, f.ids["viewer"], review),
		thunderdome.ErrReviewCycleClosed)
	require.NoError(t, f.s.ReviewCycleSetClosed(ctx, orgScope, f.org, id, false))

	// a department turning reviews off stops its people writing in the organization's cycle
	f.exec(`INSERT INTO thunderdome.department_hidden_feature (department_id, feature) VALUES ($1, 'reviews')`, f.dept)
	_, err = f.s.Review(ctx, f.ids["ann"], review)
	assert.ErrorIs(t, err, thunderdome.ErrReviewNotFound)
	f.exec(`DELETE FROM thunderdome.department_hidden_feature`)

	// a deleted account takes its unfinished reviews, save the reporting line ones, which are emptied
	users := &user.Service{DB: f.s.DB, Logger: f.s.Logger}
	require.NoError(t, users.DeleteUser(ctx, f.ids["ann"]))
	var kept, written int
	require.NoError(t, f.s.DB.QueryRow(`SELECT COUNT(*), COUNT(answers) FROM thunderdome.review_pairing
		WHERE cycle_id = $1 AND reviewer_id IS NULL`, id).Scan(&kept, &written))
	assert.Equal(t, 3, kept, "of dan, eve and fay")
	assert.Equal(t, 0, written)
}
