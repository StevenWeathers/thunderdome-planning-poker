package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestAvailabilityData(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &availability.Service{DB: d.DB}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	admin := insertUser(t, d)
	ana := insertUser(t, d)
	outsider := insertUser(t, d)
	for user, role := range map[string]string{admin: "ADMIN", ana: "MEMBER"} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`,
			f.team, user, role)
		require.NoError(t, err)
	}

	t.Run("members default to a full week", func(t *testing.T) {
		members, err := svc.ListTeamAvailability(ctx, f.team)
		require.NoError(t, err)
		require.Len(t, members, 2)
		for _, m := range members {
			assert.Equal(t, thunderdome.DefaultWorkingDays, m.WorkingDays)
			assert.Equal(t, 100, m.FocusPercent)
		}
	})

	t.Run("sets working days and focus for a member only", func(t *testing.T) {
		require.NoError(t, svc.SetTeamMemberAvailability(ctx, f.team, ana,
			thunderdome.Availability{WorkingDays: []int{1, 2, 3, 4}, FocusPercent: 70}))
		// again replaces
		require.NoError(t, svc.SetTeamMemberAvailability(ctx, f.team, ana,
			thunderdome.Availability{WorkingDays: []int{1, 2, 3, 4}, FocusPercent: 60}))
		assert.ErrorIs(t, svc.SetTeamMemberAvailability(ctx, f.team, outsider,
			thunderdome.Availability{WorkingDays: []int{1}, FocusPercent: 100}), thunderdome.ErrAvailabilityNotTeamMember)

		members, err := svc.ListTeamAvailability(ctx, f.team)
		require.NoError(t, err)
		for _, m := range members {
			if m.User.ID == ana {
				assert.Equal(t, []int{1, 2, 3, 4}, m.WorkingDays)
				assert.Equal(t, 60, m.FocusPercent)
			}
		}
	})

	t.Run("time off is kept as dates for the team", func(t *testing.T) {
		id, err := svc.CreateTeamTimeOff(ctx, f.team, ana,
			thunderdome.TimeOffInput{DateRange: thunderdome.DateRange{Start: "2027-01-11", End: "2027-01-12"}})
		require.NoError(t, err)
		_, err = svc.CreateTeamTimeOff(ctx, f.team, outsider,
			thunderdome.TimeOffInput{DateRange: thunderdome.DateRange{Start: "2027-01-11", End: "2027-01-12"}})
		assert.ErrorIs(t, err, thunderdome.ErrAvailabilityNotTeamMember)

		list, err := svc.ListTeamTimeOff(ctx, f.team, "2027-01-01", "2027-01-31")
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, ana, list[0].User.ID)
		assert.Equal(t, "2027-01-12", list[0].End)

		list, err = svc.ListTeamTimeOff(ctx, f.team, "2027-02-01", "")
		require.NoError(t, err)
		assert.Empty(t, list)

		owner, err := svc.TeamTimeOffUser(ctx, f.team, id)
		require.NoError(t, err)
		assert.Equal(t, ana, owner)
		// the other team doesn't see it
		_, err = svc.TeamTimeOffUser(ctx, f.soloTeam, id)
		assert.ErrorIs(t, err, thunderdome.ErrTimeOffNotFound)
		assert.ErrorIs(t, svc.DeleteTeamTimeOff(ctx, f.soloTeam, id), thunderdome.ErrTimeOffNotFound)

		require.NoError(t, svc.DeleteTeamTimeOff(ctx, f.team, id))
		assert.ErrorIs(t, svc.DeleteTeamTimeOff(ctx, f.team, id), thunderdome.ErrTimeOffNotFound)
	})

	t.Run("holidays are inherited down and scoped on removal", func(t *testing.T) {
		org, err := svc.CreateHoliday(ctx, availability.Scope{OrganizationID: f.org},
			thunderdome.HolidayInput{Name: "Org day", Date: "2027-01-05"})
		require.NoError(t, err)
		dept, err := svc.CreateHoliday(ctx, availability.Scope{DepartmentID: f.dept},
			thunderdome.HolidayInput{Name: "Dept day", Date: "2027-01-06"})
		require.NoError(t, err)
		team, err := svc.CreateHoliday(ctx, availability.Scope{TeamID: f.team},
			thunderdome.HolidayInput{Name: "Team day", Date: "2027-01-07"})
		require.NoError(t, err)
		_, err = svc.CreateHoliday(ctx, availability.Scope{TeamID: f.soloTeam},
			thunderdome.HolidayInput{Name: "Elsewhere", Date: "2027-01-08"})
		require.NoError(t, err)

		names := func(scope availability.Scope) []string {
			list, err := svc.ListHolidays(ctx, scope)
			require.NoError(t, err)
			out := make([]string, 0, len(list))
			for _, h := range list {
				out = append(out, h.Name+":"+h.Scope)
			}

			return out
		}
		assert.Equal(t, []string{"Org day:organization", "Dept day:department", "Team day:team"},
			names(availability.Scope{TeamID: f.team}))
		assert.Equal(t, []string{"Org day:organization", "Dept day:department"},
			names(availability.Scope{DepartmentID: f.dept}))
		assert.Equal(t, []string{"Org day:organization"}, names(availability.Scope{OrganizationID: f.org}))

		// a team can't remove what it inherits
		assert.ErrorIs(t, svc.DeleteHoliday(ctx, availability.Scope{TeamID: f.team}, org.ID),
			thunderdome.ErrHolidayNotFound)
		require.NoError(t, svc.DeleteHoliday(ctx, availability.Scope{TeamID: f.team}, team.ID))
		require.NoError(t, svc.DeleteHoliday(ctx, availability.Scope{DepartmentID: f.dept}, dept.ID))
		assert.Equal(t, []string{"Org day:organization"}, names(availability.Scope{TeamID: f.team}))

		_, err = svc.CreateHoliday(ctx, availability.Scope{}, thunderdome.HolidayInput{Name: "x", Date: "2027-01-01"})
		assert.Error(t, err)
	})

	t.Run("sprint capacity reflects availability and assigned work", func(t *testing.T) {
		// 2027-01-04 to 2027-01-15, ten weekdays. Ana works four days a week at 60% focus, is off Jan 11-12, and
		// the organization holiday is on Jan 5.
		sprint, err := items.CreateSprint(ctx, f.teamProject, admin, thunderdome.SprintInput{
			Name: "Sprint 1", StartDate: "2027-01-04", EndDate: "2027-01-15",
		})
		require.NoError(t, err)
		_, err = svc.CreateTeamTimeOff(ctx, f.team, ana,
			thunderdome.TimeOffInput{DateRange: thunderdome.DateRange{Start: "2027-01-11", End: "2027-01-12"}})
		require.NoError(t, err)
		for _, user := range []string{admin, ana} {
			require.NoError(t, items.SetSprintCapacity(ctx, f.teamProject, sprint.ID, user,
				thunderdome.SprintCapacityInput{Points: 20, Hours: 100, AllocationPercent: 100}))
		}

		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		create := func(title string, points string, hours float64, assignees ...string) {
			in := thunderdome.ItemInput{
				Title: title, TypeID: findLookup(lookups.Types, "story").ID, StoryPoints: points,
				OriginalEstimateHours: hours, AssigneeIDs: assignees, SprintID: &sprint.ID, ActorID: admin,
			}
			require.NoError(t, in.Normalize())
			_, err := items.CreateItem(ctx, f.teamProject, admin, in)
			require.NoError(t, err)
		}
		create("solo", "8", 20, ana)
		create("shared", "6", 10, ana, admin)
		create("unassigned", "5", 5)

		capacity, err := items.GetSprintCapacity(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		byUser := map[string]*thunderdome.SprintCapacityMember{}
		for _, m := range capacity.Members {
			byUser[m.User.ID] = m
		}
		// holidays in the sprint include the organization's, but not another team's
		require.Len(t, capacity.Holidays, 1)
		assert.Equal(t, "Org day", capacity.Holidays[0].Name)

		// admin: full week less the holiday, 9 of 10 days
		assert.Equal(t, 9, byUser[admin].AvailableDays)
		assert.InDelta(t, 18, byUser[admin].EffectivePoints, 0.001)
		assert.InDelta(t, 3, byUser[admin].PlannedPoints, 0.001) // half of the shared story
		assert.False(t, byUser[admin].Over)

		// ana: Mon-Thu x2 = 8, less the holiday (Tue Jan 5) and the two days off (Mon-Tue Jan 11-12) = 5, at 60%
		assert.Equal(t, 5, byUser[ana].AvailableDays)
		assert.Equal(t, 60, byUser[ana].FocusPercent)
		assert.InDelta(t, 6, byUser[ana].EffectivePoints, 0.001) // 20 x 60% x 5/10
		assert.InDelta(t, 11, byUser[ana].PlannedPoints, 0.001)  // 8 + half of 6
		assert.InDelta(t, 25, byUser[ana].PlannedHours, 0.001)   // 20 + half of 10
		assert.True(t, byUser[ana].Over)
		assert.InDelta(t, 24, capacity.Points, 0.001)
	})
}
