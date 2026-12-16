package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestTeamOnboarding(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &team.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	person := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1::varchar, $1::varchar || '@example.com', 'REGISTERED', true) RETURNING id`, name)
	}
	join := func(teamID string, userID string) {
		_, err := svc.TeamAddUser(ctx, teamID, userID, "MEMBER")
		require.NoError(t, err)
	}
	ana, ben, cy, outsider := person("ana"), person("ben"), person("cy"), person("oz")
	join(f.team, ana)
	join(f.team, ben)
	join(f.soloTeam, outsider)

	steps := []*thunderdome.OnboardingTemplateStep{
		{Text: "Read the handbook", Link: "/wiki", DueOffsetDays: 3},
		{Text: "Set up your laptop"},
	}
	template := func(owner thunderdome.OnboardingOwner, name string, autoStart bool) *thunderdome.OnboardingTemplate {
		input := thunderdome.OnboardingTemplateInput{Name: name, Steps: steps, AutoStart: autoStart}
		require.NoError(t, input.Normalize())
		made, err := svc.OnboardingTemplateCreate(ctx, owner, input)
		require.NoError(t, err)

		return made
	}
	teamOwner := thunderdome.OnboardingOwner{TeamID: f.team}
	deptOwner := thunderdome.OnboardingOwner{DepartmentID: f.dept}
	orgOwner := thunderdome.OnboardingOwner{OrganizationID: f.org}

	t.Run("templates belong to their owner and a team can use those above it", func(t *testing.T) {
		mine := template(teamOwner, "Team", false)
		dept := template(deptOwner, "Department", false)
		org := template(orgOwner, "Organization", false)
		assert.Equal(t, thunderdome.OnboardingScopeTeam, mine.Scope)
		assert.Equal(t, thunderdome.OnboardingScopeDepartment, dept.Scope)
		assert.Equal(t, thunderdome.OnboardingScopeOrganization, org.Scope)

		own, err := svc.OnboardingTemplateList(ctx, deptOwner)
		require.NoError(t, err)
		require.Len(t, own, 1)
		assert.Equal(t, dept.ID, own[0].ID)

		usable, err := svc.OnboardingTemplatesForTeam(ctx, f.team)
		require.NoError(t, err)
		assert.Len(t, usable, 3)

		solo, err := svc.OnboardingTemplatesForTeam(ctx, f.soloTeam)
		require.NoError(t, err)
		assert.Empty(t, solo)

		// a change by another owner finds nothing
		input := thunderdome.OnboardingTemplateInput{Name: "Taken over", Steps: steps}
		require.NoError(t, input.Normalize())
		_, err = svc.OnboardingTemplateUpdate(ctx, thunderdome.OnboardingOwner{TeamID: f.soloTeam}, mine.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrOnboardingNotFound)
		assert.ErrorIs(t, svc.OnboardingTemplateDelete(ctx, thunderdome.OnboardingOwner{TeamID: f.soloTeam}, mine.ID),
			thunderdome.ErrOnboardingNotFound)

		input.Name = "Renamed"
		updated, err := svc.OnboardingTemplateUpdate(ctx, teamOwner, mine.ID, input)
		require.NoError(t, err)
		assert.Equal(t, "Renamed", updated.Name)
		require.NoError(t, svc.OnboardingTemplateDelete(ctx, teamOwner, mine.ID))
	})

	t.Run("a template of another team isn't offered", func(t *testing.T) {
		other := template(thunderdome.OnboardingOwner{TeamID: f.soloTeam}, "Solo", false)
		_, err := svc.OnboardingStart(ctx, f.team, ana, thunderdome.OnboardingStartInput{TemplateID: other.ID, UserID: ben})
		assert.ErrorIs(t, err, thunderdome.ErrOnboardingNotFound)
	})

	t.Run("a team of no organization has a checklist too", func(t *testing.T) {
		own := template(thunderdome.OnboardingOwner{TeamID: f.soloTeam}, "Alone", false)
		started, err := svc.OnboardingStart(ctx, f.soloTeam, outsider,
			thunderdome.OnboardingStartInput{TemplateID: own.ID, UserID: outsider})
		require.NoError(t, err)
		assert.Empty(t, started.OrganizationID)
		assert.Empty(t, started.DepartmentID)
		assert.Equal(t, f.soloTeam, started.TeamID)

		list, err := svc.OnboardingListForUser(ctx, outsider)
		require.NoError(t, err)
		assert.NotEmpty(t, list)
	})

	t.Run("starting copies the steps with their due dates", func(t *testing.T) {
		org := template(orgOwner, "Start", false)
		started, err := svc.OnboardingStart(ctx, f.team, ana,
			thunderdome.OnboardingStartInput{TemplateID: org.ID, UserID: ben, BuddyID: ana})
		require.NoError(t, err)
		assert.Equal(t, "Start", started.Title)
		assert.Equal(t, ben, started.Member.ID)
		assert.Equal(t, ana, started.Buddy.ID)
		require.Len(t, started.Steps, 2)
		assert.NotEmpty(t, started.Steps[0].DueOn)
		assert.Empty(t, started.Steps[1].DueOn)
		assert.Equal(t, 2, started.StepsTotal)
		assert.Zero(t, started.StepsDone)

		// the template changing leaves it as it was
		input := thunderdome.OnboardingTemplateInput{Name: "Start", Steps: steps[:1]}
		require.NoError(t, input.Normalize())
		_, err = svc.OnboardingTemplateUpdate(ctx, orgOwner, org.ID, input)
		require.NoError(t, err)
		again, err := svc.OnboardingGet(ctx, f.team, started.ID)
		require.NoError(t, err)
		assert.Len(t, again.Steps, 2)

		_, err = svc.OnboardingStart(ctx, f.team, ana, thunderdome.OnboardingStartInput{TemplateID: org.ID, UserID: ben})
		assert.ErrorIs(t, err, thunderdome.ErrOnboardingAlreadyStarted)

		// a checklist is only found in its own team
		_, err = svc.OnboardingGet(ctx, f.soloTeam, started.ID)
		assert.ErrorIs(t, err, thunderdome.ErrOnboardingNotFound)
	})

	t.Run("the member and buddy must be on the team", func(t *testing.T) {
		org := template(orgOwner, "People", false)
		for _, in := range []thunderdome.OnboardingStartInput{
			{TemplateID: org.ID, UserID: outsider},
			{TemplateID: org.ID, UserID: ben, BuddyID: outsider},
		} {
			_, err := svc.OnboardingStart(ctx, f.team, ana, in)
			assert.ErrorIs(t, err, thunderdome.ErrOnboardingNotTeamMember)
		}
		_, err := svc.OnboardingStart(ctx, f.team, ana,
			thunderdome.OnboardingStartInput{TemplateID: org.ID, UserID: ben, BuddyID: ben})
		assert.ErrorIs(t, err, thunderdome.ErrOnboardingInvalid)
	})

	t.Run("checking the steps completes the checklist and putting one back reopens it", func(t *testing.T) {
		org := template(orgOwner, "Steps", false)
		started, err := svc.OnboardingStart(ctx, f.team, ana, thunderdome.OnboardingStartInput{TemplateID: org.ID, UserID: ana})
		require.NoError(t, err)

		first, err := svc.OnboardingSetStep(ctx, f.team, started.ID, started.Steps[0].ID, true, ana)
		require.NoError(t, err)
		assert.Equal(t, 1, first.StepsDone)
		assert.Nil(t, first.CompletedAt)
		assert.True(t, first.Steps[0].Done)
		assert.Equal(t, ana, first.Steps[0].DoneBy.ID)

		done, err := svc.OnboardingSetStep(ctx, f.team, started.ID, started.Steps[1].ID, true, ben)
		require.NoError(t, err)
		assert.NotNil(t, done.CompletedAt)
		// a step checked again keeps who checked it first
		assert.Equal(t, ana, done.Steps[0].DoneBy.ID)

		list, err := svc.OnboardingList(ctx, f.team, ana, true)
		require.NoError(t, err)
		for _, o := range list {
			assert.NotEqual(t, started.ID, o.ID, "a complete checklist isn't in progress")
		}

		back, err := svc.OnboardingSetStep(ctx, f.team, started.ID, started.Steps[1].ID, false, ben)
		require.NoError(t, err)
		assert.Nil(t, back.CompletedAt)
		assert.False(t, back.Steps[1].Done)
		assert.Nil(t, back.Steps[1].DoneBy)

		_, err = svc.OnboardingSetStep(ctx, f.team, started.ID, "00000000-0000-0000-0000-000000000000", true, ana)
		assert.ErrorIs(t, err, thunderdome.ErrOnboardingNotFound)
		_, err = svc.OnboardingSetStep(ctx, f.soloTeam, started.ID, started.Steps[0].ID, true, ana)
		assert.ErrorIs(t, err, thunderdome.ErrOnboardingNotFound)
	})

	t.Run("overdue steps are counted", func(t *testing.T) {
		org := template(orgOwner, "Late", false)
		started, err := svc.OnboardingStart(ctx, f.team, ana, thunderdome.OnboardingStartInput{TemplateID: org.ID, UserID: ben})
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.onboarding_step SET due_on = CURRENT_DATE - 1 WHERE id = $1`,
			started.Steps[0].ID)
		require.NoError(t, err)

		got, err := svc.OnboardingGet(ctx, f.team, started.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, got.StepsOverdue)
		assert.True(t, got.Steps[0].Overdue)

		done, err := svc.OnboardingSetStep(ctx, f.team, started.ID, started.Steps[0].ID, true, ben)
		require.NoError(t, err)
		assert.Zero(t, done.StepsOverdue)
	})

	t.Run("a member sees theirs and the ones they follow, an admin all", func(t *testing.T) {
		all, err := svc.OnboardingList(ctx, f.team, cy, true)
		require.NoError(t, err)
		assert.NotEmpty(t, all)

		none, err := svc.OnboardingList(ctx, f.team, cy, false)
		require.NoError(t, err)
		assert.Empty(t, none)
		assert.NotNil(t, none)

		mine, err := svc.OnboardingListForUser(ctx, ana)
		require.NoError(t, err)
		for _, o := range mine {
			assert.True(t, o.Member.ID == ana || (o.Buddy != nil && o.Buddy.ID == ana))
		}
		assert.NotEmpty(t, mine)
	})

	t.Run("a template that starts itself does for each member who joins", func(t *testing.T) {
		auto := template(deptOwner, "Welcome", true)
		join(f.team, cy)

		list, err := svc.OnboardingListForUser(ctx, cy)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, auto.ID, list[0].TemplateID)
		assert.Len(t, list[0].Steps, 2)
		assert.Nil(t, list[0].Buddy)

		// another team of no department isn't one it applies to
		join(f.soloTeam, ben)
		forBen, err := svc.OnboardingListForUser(ctx, ben)
		require.NoError(t, err)
		for _, o := range forBen {
			assert.NotEqual(t, f.soloTeam, o.TeamID)
		}
	})

	t.Run("leaving the team ends the checklists in progress", func(t *testing.T) {
		require.NoError(t, svc.TeamRemoveUser(ctx, f.team, cy))
		list, err := svc.OnboardingListForUser(ctx, cy)
		require.NoError(t, err)
		assert.Empty(t, list)
	})

	t.Run("deleting a checklist", func(t *testing.T) {
		list, err := svc.OnboardingList(ctx, f.team, ana, true)
		require.NoError(t, err)
		require.NotEmpty(t, list)
		require.NoError(t, svc.OnboardingDelete(ctx, f.team, list[0].ID))
		assert.ErrorIs(t, svc.OnboardingDelete(ctx, f.team, list[0].ID), thunderdome.ErrOnboardingNotFound)
	})

	t.Run("deleting a template keeps the checklists started from it", func(t *testing.T) {
		org := template(orgOwner, "Gone", false)
		_, err := svc.OnboardingStart(ctx, f.team, ana, thunderdome.OnboardingStartInput{TemplateID: org.ID, UserID: cy})
		// cy left the team above
		assert.ErrorIs(t, err, thunderdome.ErrOnboardingNotTeamMember)
		started, err := svc.OnboardingStart(ctx, f.team, ana, thunderdome.OnboardingStartInput{TemplateID: org.ID, UserID: ana})
		require.NoError(t, err)
		require.NoError(t, svc.OnboardingTemplateDelete(ctx, orgOwner, org.ID))
		kept, err := svc.OnboardingGet(ctx, f.team, started.ID)
		require.NoError(t, err)
		assert.Empty(t, kept.TemplateID)
		assert.Len(t, kept.Steps, 2)
	})
}
