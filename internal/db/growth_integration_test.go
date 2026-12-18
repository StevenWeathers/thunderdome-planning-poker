package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/competency"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/growth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/oneonone"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestGrowth(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	s := &growth.Service{DB: f.s.DB}
	boss, ann, bob, cat, dan, eve := f.ids["boss"], f.ids["ann"], f.ids["bob"], f.ids["cat"], f.ids["dan"], f.ids["eve"]
	f.exec(`UPDATE thunderdome.organization_user SET role = 'ADMIN' WHERE user_id = $1`, f.ids["fay"])
	var competencyID string
	require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.competency (organization_id, name, levels)
		VALUES ($1, 'Delivery', '["a","b"]') RETURNING id`, f.org).Scan(&competencyID))

	profile := func(reader string, user string) *thunderdome.GrowthProfile {
		found, err := s.Profile(ctx, reader, f.org, user)
		require.NoError(t, err)

		return found
	}
	hidden := func(reader string, user string) {
		_, err := s.Profile(ctx, reader, f.org, user)
		assert.ErrorIs(t, err, thunderdome.ErrGrowthNotFound)
	}

	require.NoError(t, s.Rate(ctx, dan, f.org, dan, competencyID, 2))
	assert.ErrorIs(t, s.Rate(ctx, dan, f.org, dan, competencyID, 3), thunderdome.ErrGrowthInvalid)
	require.NoError(t, s.Rate(ctx, ann, f.org, dan, competencyID, 1))
	mine := profile(dan, dan)
	assert.Equal(t, 2, mine.Competencies[0].Self)
	require.Len(t, mine.Competencies[0].Ratings, 1)
	assert.Equal(t, thunderdome.GrowthRating{RaterName: "ann", Level: 1}, *mine.Competencies[0].Ratings[0])

	// another who may review adds theirs beside it, and takes back only that
	f.exec(`UPDATE thunderdome.organization_role SET can_write_reviews = TRUE WHERE name = 'Guide'`)
	f.exec(`INSERT INTO thunderdome.organization_reporting_link
			(organization_id, user_id, lead_id, role_id, role_name, role_kind)
		SELECT organization_id, $1, $2, id, name, kind FROM thunderdome.organization_role WHERE name = 'Guide'`, dan, bob)
	require.NoError(t, s.Rate(ctx, bob, f.org, dan, competencyID, 2))
	assert.Len(t, profile(dan, dan).Competencies[0].Ratings, 2)
	require.NoError(t, s.Rate(ctx, bob, f.org, dan, competencyID, 0))
	assert.Len(t, profile(dan, dan).Competencies[0].Ratings, 1)
	f.exec(`UPDATE thunderdome.organization_role SET can_write_reviews = FALSE WHERE name = 'Guide'`)
	assert.True(t, profile(ann, dan).CanRate)

	// peers, a lead's lead and admins see nothing, and a support role without reviews none either
	hidden(eve, dan)
	hidden(boss, dan)
	hidden(f.ids["fay"], dan)
	hidden(boss, cat)
	hidden(f.ids["outsider"], dan)
	people, err := s.People(ctx, ann, f.org)
	require.NoError(t, err)
	assert.Len(t, people, 3)

	require.NoError(t, s.AddAction(ctx, ann, f.org, dan, thunderdome.GrowthActionInput{Title: "Shadow on call"}))
	added := profile(dan, dan).Actions[0].ID

	// a reporting lead whose role writes no reviews reads and changes nothing
	f.exec(`UPDATE thunderdome.organization_role SET can_write_reviews = FALSE WHERE name = 'Lead of people'`)
	reading := profile(ann, dan)
	assert.False(t, reading.CanWrite)
	assert.ErrorIs(t, s.Rate(ctx, ann, f.org, dan, competencyID, 2), thunderdome.ErrGrowthReadOnly)
	assert.ErrorIs(t, s.AddAction(ctx, ann, f.org, dan, thunderdome.GrowthActionInput{Title: "x"}),
		thunderdome.ErrGrowthReadOnly)
	assert.Empty(t, reading.Competencies, "ratings are for raters")
	assert.False(t, reading.Actions[0].CanDelete)
	assert.ErrorIs(t, s.DeleteAction(ctx, ann, f.org, dan, added), thunderdome.ErrGrowthReadOnly)
	f.exec(`UPDATE thunderdome.organization_role SET can_write_reviews = TRUE WHERE name = 'Lead of people'`)

	require.NoError(t, s.AddAction(ctx, ann, f.org, dan,
		thunderdome.GrowthActionInput{Title: "Lead a release", CompetencyID: competencyID, DueDate: "2027-03-01"}))
	require.NoError(t, s.AddAction(ctx, dan, f.org, dan, thunderdome.GrowthActionInput{Title: "Give a talk"}))
	actions := profile(dan, dan).Actions
	require.Len(t, actions, 3)
	require.NoError(t, s.DeleteAction(ctx, ann, f.org, dan, added))
	actions = profile(dan, dan).Actions
	assert.Equal(t, "Delivery", actions[0].CompetencyName)
	require.NoError(t, s.SetActionDone(ctx, dan, f.org, dan, actions[0].ID, true))
	assert.ErrorIs(t, s.DeleteAction(ctx, ann, f.org, dan, actions[1].ID), thunderdome.ErrGrowthNotFound,
		"a lead removes only what they added")
	assert.ErrorIs(t, s.SetActionDone(ctx, bob, f.org, bob, actions[1].ID, true), thunderdome.ErrGrowthNotFound)

	// growth actions can be brought to a 1:1 of the two
	ones := &oneonone.Service{DB: f.s.DB}
	id, err := ones.Create(ctx, ann, f.org, dan, "", "2027-01-04")
	require.NoError(t, err)
	points, err := ones.TalkingPoints(ctx, ann, id)
	require.NoError(t, err)
	require.Len(t, points, 2)
	assert.Equal(t, thunderdome.OneOnOneRefGrowth, points[0].Type)
	detail, err := ones.Get(ctx, ann, id)
	require.NoError(t, err)
	item := thunderdome.OneOnOneItemInput{Kind: "topic", RefType: points[0].Type, RefID: points[0].ID}
	require.NoError(t, item.Normalize())
	require.NoError(t, ones.AddItem(ctx, ann, id, detail.Meetings[0].ID, item))

	// a new lead sees past and present plans, the former lead nothing
	f.exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = NOW() WHERE user_id = $1`, dan)
	f.exec(`INSERT INTO thunderdome.organization_reporting_link
			(organization_id, user_id, lead_id, role_id, role_name, role_kind)
		SELECT organization_id, $1, $2, role_id, role_name, role_kind
		FROM thunderdome.organization_reporting_link WHERE user_id = $3 LIMIT 1`, dan, boss, eve)
	hidden(ann, dan)
	next := profile(boss, dan)
	assert.Len(t, next.Actions, 2)
	assert.Equal(t, "ann", next.Competencies[0].Ratings[0].RaterName)

	// with competencies off the plan stays without ratings, and with growth off all of it is gone
	f.exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, 'competencies')`, f.team)
	mine = profile(dan, dan)
	assert.Empty(t, mine.Competencies)
	assert.Len(t, mine.Actions, 2)
	assert.ErrorIs(t, s.Rate(ctx, dan, f.org, dan, competencyID, 1), thunderdome.ErrGrowthNotFound)
	f.exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, 'growth')`, f.team)
	hidden(dan, dan)
	hidden(boss, dan)

	// the library still reads the same
	library, err := (&competency.Service{DB: f.s.DB}).Library(ctx, boss, f.org)
	require.NoError(t, err)
	assert.Len(t, library.Competencies, 1)
}
