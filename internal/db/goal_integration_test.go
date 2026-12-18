package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/objective"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func goalInput(t *testing.T, title string, visibility string) thunderdome.GoalInput {
	t.Helper()
	input := thunderdome.GoalInput{Visibility: visibility, ObjectiveInput: thunderdome.ObjectiveInput{
		Title: title, PeriodStart: "2027-01-01", PeriodEnd: "2027-03-31"}}
	require.NoError(t, input.Normalize())

	return input
}

func TestPersonalGoalAccess(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	goals := &objective.Service{DB: f.s.DB}
	create := func(owner string, title string, visibility string) string {
		id, err := goals.CreateGoal(ctx, f.ids[owner], f.org, goalInput(t, title, visibility), false)
		require.NoError(t, err)

		return id
	}
	sees := func(reader string, owner string) []string {
		found, err := goals.Goals(ctx, f.ids[reader], f.org, f.ids[owner])
		require.NoError(t, err)
		titles := make([]string, 0, len(found))
		for _, g := range found {
			titles = append(titles, g.Title)
		}

		return titles
	}

	private := create("dan", "private", "")
	create("dan", "shared with team", thunderdome.GoalVisibleToTeam)
	create("dan", "shared with all", thunderdome.GoalVisibleToOrganization)
	all := []string{"private", "shared with all", "shared with team"}

	// the person and who they report to see everything; being an admin shows nothing more
	assert.Equal(t, all, sees("dan", "dan"))
	assert.Equal(t, all, sees("ann", "dan"))
	assert.Equal(t, []string{"shared with all", "shared with team"}, sees("eve", "dan"))
	assert.Equal(t, []string{"shared with all"}, sees("boss", "dan"))
	_, err := goals.Goal(ctx, f.ids["boss"], f.org, private)
	assert.ErrorIs(t, err, thunderdome.ErrGoalNotFound)

	// only the person changes it
	for _, other := range []string{"ann", "boss"} {
		assert.Error(t, goals.UpdateGoal(ctx, f.ids[other], f.org, private, goalInput(t, "mine", ""), false), other)
		assert.ErrorIs(t, goals.DeleteGoal(ctx, f.ids[other], f.org, private), thunderdome.ErrGoalNotFound, other)
	}

	// a new lead sees past and present goals, the former one no longer
	f.exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = now() WHERE user_id = $1`, f.ids["dan"])
	f.exec(`INSERT INTO thunderdome.organization_reporting_link (organization_id, user_id, lead_id, role_id, role_name,
			role_kind, is_primary)
		SELECT organization_id, user_id, $2, role_id, role_name, role_kind, is_primary
		FROM thunderdome.organization_reporting_link WHERE user_id = $1 LIMIT 1`, f.ids["dan"], f.ids["cat"])
	assert.Equal(t, all, sees("cat", "dan"))
	assert.Equal(t, []string{"shared with all"}, sees("ann", "dan"))

	// turned off by a team of theirs, nothing shows or is written
	f.exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, 'goals')`, f.team)
	assert.Empty(t, sees("dan", "dan"))
	assert.Empty(t, sees("cat", "dan"))
	_, err = goals.CreateGoal(ctx, f.ids["dan"], f.org, goalInput(t, "no", ""), false)
	assert.ErrorIs(t, err, thunderdome.ErrGoalUnavailable)
	f.exec(`DELETE FROM thunderdome.team_hidden_feature WHERE team_id = $1`, f.team)

	// leaving the organization ends access
	f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, f.ids["dan"])
	assert.Empty(t, sees("dan", "dan"))
	assert.Empty(t, sees("cat", "dan"))
}

func TestPersonalGoalProgressAndRollUp(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	goals := &objective.Service{DB: f.s.DB}
	dan := f.ids["dan"]
	admin := thunderdome.ItemViewer{UserID: f.ids["boss"]}
	orgScope := thunderdome.ObjectiveScope{OrganizationID: f.org}
	parent := goalInput(t, "Company", "").ObjectiveInput
	company, err := goals.CreateObjective(ctx, orgScope, admin, parent)
	require.NoError(t, err)

	input := goalInput(t, "Mine", "")
	input.ObjectiveID = company.ID
	_, err = goals.CreateGoal(ctx, dan, f.org, input, false)
	assert.ErrorIs(t, err, thunderdome.ErrGoalRollUp, "without OKRs")
	id, err := goals.CreateGoal(ctx, dan, f.org, input, true)
	require.NoError(t, err)
	require.NoError(t, goals.UpdateGoal(ctx, dan, f.org, id, input, false), "what it rolls up to is kept")

	result := thunderdome.KeyResultInput{Title: "Talks", TargetValue: 4}
	require.NoError(t, result.Normalize())
	require.NoError(t, goals.SaveGoalKeyResult(ctx, dan, f.org, id, "", result))
	detail, err := goals.Goal(ctx, dan, f.org, id)
	require.NoError(t, err)
	require.Len(t, detail.KeyResults, 1)
	assert.Equal(t, "Company", detail.ObjectiveTitle)

	checkIn := thunderdome.ObjectiveCheckIn{Status: thunderdome.ObjectiveStatusAtRisk, Note: "one down",
		Values: []thunderdome.ObjectiveCheckInValue{{KeyResultID: detail.KeyResults[0].ID, Value: 1}}}
	require.NoError(t, checkIn.Normalize())
	require.NoError(t, goals.CheckInGoal(ctx, dan, f.org, id, checkIn))
	detail, err = goals.Goal(ctx, f.ids["ann"], f.org, id)
	require.NoError(t, err)
	assert.False(t, detail.CanEdit)
	assert.InDelta(t, 0.25, detail.Progress, 0.001)
	require.Len(t, detail.Updates, 1)
	assert.Equal(t, "one down", detail.Updates[0].Note)

	// a personal goal never enters the organization's objectives or their progress
	listed, err := goals.ListObjectives(ctx, orgScope, admin, thunderdome.ObjectiveFilter{})
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Zero(t, listed[0].ChildCount)
	assert.Zero(t, listed[0].Progress)
}

func TestPersonalGoalsBesideAReview(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	goals := &objective.Service{DB: f.s.DB}
	_, err := goals.CreateGoal(ctx, f.ids["dan"], f.org, goalInput(t, "of the period", ""), false)
	require.NoError(t, err)
	later := goalInput(t, "of another", "")
	later.PeriodStart, later.PeriodEnd = "2027-07-01", "2027-09-30"
	_, err = goals.CreateGoal(ctx, f.ids["dan"], f.org, later, false)
	require.NoError(t, err)
	cycle, err := f.create(thunderdome.ScopeFeatureOrganization, f.org, "reporting", "self")
	require.NoError(t, err)

	var pairing, self string
	for _, p := range f.detail(thunderdome.ScopeFeatureOrganization, f.org, cycle).Pairings {
		if p.Subject.Name != "dan" {
			continue
		}
		switch p.Type {
		case "reporting":
			pairing = p.ID
		case "self":
			self = p.ID
		}
	}
	for writer, id := range map[string]string{"ann": pairing, "dan": self} {
		found, err := goals.ReviewGoals(ctx, f.ids[writer], id)
		require.NoError(t, err)
		require.Len(t, found, 1, writer)
		assert.Equal(t, "of the period", found[0].Title)
	}
	// only for the person writing that review
	found, err := goals.ReviewGoals(ctx, f.ids["boss"], pairing)
	require.NoError(t, err)
	assert.Empty(t, found)
}

func TestPersonalGoalBoundaries(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	goals := &objective.Service{DB: f.s.DB}
	dan := f.ids["dan"]
	admin := thunderdome.ItemViewer{UserID: f.ids["boss"]}
	teamObjective, err := goals.CreateObjective(ctx, thunderdome.ObjectiveScope{TeamID: f.team}, admin,
		goalInput(t, "Squad", "").ObjectiveInput)
	require.NoError(t, err)
	input := goalInput(t, "Mine", "")
	input.ObjectiveID = teamObjective.ID
	id, err := goals.CreateGoal(ctx, dan, f.org, input, true)
	require.NoError(t, err)

	// with the team's objectives off its title isn't shown or offered, and saving keeps the link
	f.exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, 'objectives')`, f.team)
	detail, err := goals.Goal(ctx, dan, f.org, id)
	require.NoError(t, err)
	assert.Empty(t, detail.ObjectiveTitle)
	offered, err := goals.GoalObjectives(ctx, dan, f.org)
	require.NoError(t, err)
	assert.Empty(t, offered)
	require.NoError(t, goals.UpdateGoal(ctx, dan, f.org, id, goalInput(t, "Mine still", ""), false))
	f.exec(`DELETE FROM thunderdome.team_hidden_feature WHERE team_id = $1`, f.team)
	detail, err = goals.Goal(ctx, dan, f.org, id)
	require.NoError(t, err)
	assert.Equal(t, "Squad", detail.ObjectiveTitle)

	// a goal is only reached through its own organization
	var other string
	require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.organization (name) VALUES ('Other') RETURNING id`).Scan(&other))
	f.exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, other, dan)
	_, err = goals.Goal(ctx, dan, other, id)
	assert.ErrorIs(t, err, thunderdome.ErrGoalNotFound)
	assert.ErrorIs(t, goals.UpdateGoal(ctx, dan, other, id, input, true), thunderdome.ErrGoalNotFound)

	// someone who now only looks on still sees their goals, and can't change them
	f.exec(`UPDATE thunderdome.organization_user SET role = 'VIEWER' WHERE user_id = $1 AND organization_id = $2`, dan, f.org)
	mine, err := goals.Goals(ctx, dan, f.org, dan)
	require.NoError(t, err)
	require.Len(t, mine, 1)
	assert.False(t, mine[0].CanEdit)
	organizations, err := goals.GoalOrganizations(ctx, dan)
	require.NoError(t, err)
	for _, o := range organizations {
		assert.Equal(t, o.ID != f.org, o.CanWrite)
	}
}
