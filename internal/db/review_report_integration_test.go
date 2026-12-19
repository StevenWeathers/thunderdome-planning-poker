package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestReviewCompletionAndRatingReports(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	content := thunderdome.ReviewTemplateContent{
		Name: "R", ReviewTypes: []string{"self", "reporting", "upward"}, RatingScale: []string{"low", "mid", "high"},
		Questions: []*thunderdome.ReviewQuestion{
			{Heading: "Delivery", AnswerType: "rating", ReviewTypes: []string{"self", "reporting", "upward"}},
			{Heading: "Words", AnswerType: "text", ReviewTypes: []string{"self"}},
		},
	}
	require.NoError(t, content.Normalize())
	rating := content.Questions[0].ID
	id, err := f.s.ReviewCycleCreate(ctx, orgScope, f.org, f.ids["boss"],
		cycleSettings("self", "reporting", "upward"), content, "", 0)
	require.NoError(t, err)
	require.NoError(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, id, []string{f.ids["cat"]}))
	write := func(kind, reviewer, subject string, level int) {
		pairing := f.pairing(id, kind, reviewer, subject)
		_, err := f.s.ReviewSave(ctx, f.ids[reviewer], pairing,
			thunderdome.ReviewAnswers{rating: {Rating: level}}, true, 0)
		require.NoError(t, err)
	}
	ratings := func(user string) *thunderdome.ReviewRatings {
		found, err := f.s.ReviewRatings(ctx, f.ids[user], id)
		require.NoError(t, err)

		return found
	}
	group := func(found *thunderdome.ReviewRatings, kind string) *thunderdome.ReviewRatingSpread {
		for _, g := range found.Groups {
			if g.Type == kind {
				return g
			}
		}
		t.Fatalf("no %s group", kind)

		return nil
	}

	write("self", "ann", "ann", 1)
	write("self", "bob", "bob", 3)
	write("self", "cat", "cat", 2)
	two := group(ratings("cat"), "self")
	assert.True(t, two.Withheld, "one's own doesn't count, leaving two")
	assert.Empty(t, two.Counts)
	assert.Zero(t, two.People)

	write("self", "dan", "dan", 3)
	three := ratings("cat")
	assert.Len(t, three.Groups, 3, "text questions have no spread")
	self := group(three, "self")
	assert.False(t, self.Withheld)
	assert.Equal(t, 3, self.People)
	assert.Equal(t, []int{1, 0, 2}, self.Counts)
	assert.Equal(t, []string{"low", "mid", "high"}, self.Labels)

	var logged int
	require.NoError(t, f.s.DB.QueryRow(`SELECT COUNT(DISTINCT subject_id) FROM thunderdome.review_read_log
		WHERE cycle_id = $1 AND reader_id = $2`, id, f.ids["cat"]).Scan(&logged))
	assert.Equal(t, 3, logged)

	// not for admins, the reviewed, or anyone else
	for _, user := range []string{"boss", "viewer", "ann", "dan", "outsider"} {
		_, err := f.s.ReviewRatings(ctx, f.ids[user], id)
		assert.ErrorIs(t, err, thunderdome.ErrReviewNotFound, user)
	}

	// upward answers count only as released
	for _, report := range []string{"dan", "eve", "fay"} {
		write("upward", report, "ann", 2)
	}
	assert.True(t, group(ratings("cat"), "upward").Withheld, "one lead is too few to show")

	// three leads with one response each would give each away, with three each their results show them anyway
	answers := `{"` + rating + `":{"rating":3}}`
	add := func(subject string) {
		f.exec(`INSERT INTO thunderdome.review_pairing (cycle_id, review_type, subject_id, released_answers)
			VALUES ($1, 'upward', $2, $3)`, id, f.ids[subject], answers)
	}
	leads := []string{"bob", "dan", "eve"}
	for _, lead := range leads {
		add(lead)
	}
	assert.True(t, group(ratings("cat"), "upward").Withheld)
	for _, lead := range leads {
		add(lead)
		add(lead)
	}
	upward := group(ratings("cat"), "upward")
	assert.False(t, upward.Withheld)
	assert.Equal(t, []int{0, 0, 9}, upward.Counts)

	// another HR reviewer's own is left out for everyone
	require.Equal(t, 3, group(ratings("cat"), "self").People)
	f.exec(`INSERT INTO thunderdome.review_cycle_hr_reviewer (cycle_id, user_id) VALUES ($1, $2)`, id, f.ids["dan"])
	assert.True(t, group(ratings("cat"), "self").Withheld)
	f.exec(`DELETE FROM thunderdome.review_cycle_hr_reviewer WHERE user_id = $1`, f.ids["dan"])
	f.exec(`DELETE FROM thunderdome.review_pairing WHERE cycle_id = $1 AND reviewer_id IS NULL`, id)

	listed, err := f.s.ReviewResultsList(ctx, f.ids["cat"])
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.True(t, listed[0].CanReport)

	// completion says how far things are, not what was written
	completion := f.detail(orgScope, f.org, id).Completion
	require.NotNil(t, completion)
	byType := map[string]*thunderdome.ReviewCompletionType{}
	for _, c := range completion.Types {
		byType[c.Type] = c
		if c.Type != thunderdome.ReviewTypeUpward {
			assert.Equal(t, c.Total, c.Submitted+c.InProgress+c.NotStarted, c.Type)
		}
	}
	assert.Equal(t, 4, byType["self"].Submitted)
	assert.Equal(t, 3, byType["upward"].Submitted)
	assert.Zero(t, byType["upward"].NotStarted+byType["upward"].InProgress+byType["upward"].Overdue)
	for _, w := range completion.Waiting {
		assert.Positive(t, w.Count, w.Name)
	}
	assert.NotEmpty(t, completion.Waiting)

	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'reviews')`,
		f.org)
	_, err = f.s.ReviewRatings(ctx, f.ids["cat"], id)
	assert.ErrorIs(t, err, thunderdome.ErrReviewNotFound, "nothing while reviews are off")
	assert.Nil(t, f.detail(orgScope, f.org, id).Completion)
}
