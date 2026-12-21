package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectTimeEntries(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	sam := insertUser(t, d)
	alex := insertUser(t, d)

	created := &thunderdome.Project{ProjectKey: "TIME", Name: "time", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))

	at := func(value string) time.Time {
		parsed, err := time.Parse(time.RFC3339, value)
		require.NoError(t, err)
		return parsed
	}
	category := func(name string) *thunderdome.TimeCategory {
		categories, err := items.ListTimeCategories(ctx, created.ID, true)
		require.NoError(t, err)
		for _, c := range categories {
			if c.Name == name {
				return c
			}
		}
		t.Fatalf("no category %s", name)
		return nil
	}

	t.Run("a new project starts with the usual categories in order", func(t *testing.T) {
		categories, err := items.ListTimeCategories(ctx, created.ID, false)

		require.NoError(t, err)
		names := make([]string, 0, len(categories))
		for _, c := range categories {
			names = append(names, c.Name)
		}
		assert.Equal(t, []string{"Standup", "Planning", "Refinement", "Review", "Retrospective", "Meeting", "Other"}, names)
	})

	t.Run("categories can be added, renamed and archived", func(t *testing.T) {
		input, err := thunderdome.NewTimeCategoryInput("Support rota", "red", 0, false)
		require.NoError(t, err)
		added, err := items.CreateTimeCategory(ctx, created.ID, input)
		require.NoError(t, err)
		assert.Equal(t, 8, added.SortOrder, "goes last")

		_, err = items.CreateTimeCategory(ctx, created.ID, thunderdome.TimeCategoryInput{Name: "support ROTA", Color: "red"})
		assert.ErrorIs(t, err, thunderdome.ErrTimeCategoryDuplicate, "names differ by more than case")

		input.Name, input.Archived = "On call", true
		changed, err := items.UpdateTimeCategory(ctx, created.ID, added.ID, input)
		require.NoError(t, err)
		assert.Equal(t, "On call", changed.Name)
		assert.True(t, changed.Archived)

		open, err := items.ListTimeCategories(ctx, created.ID, false)
		require.NoError(t, err)
		assert.Len(t, open, 7)

		_, err = items.UpdateTimeCategory(ctx, f.orgProject, added.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrTimeCategoryNotFound, "another project's category")

		require.NoError(t, items.DeleteTimeCategory(ctx, created.ID, added.ID))
		all, err := items.ListTimeCategories(ctx, created.ID, true)
		require.NoError(t, err)
		assert.Len(t, all, 7)
	})

	t.Run("time is logged against a category", func(t *testing.T) {
		standup := category("Standup")
		entry, err := items.CreateTimeEntry(ctx, created.ID, sam, thunderdome.TimeEntryInput{
			CategoryID: standup.ID, Minutes: 15, StartedAt: at("2026-12-01T14:00:00Z"), Description: "daily",
		})

		require.NoError(t, err)
		assert.Equal(t, 15, entry.Minutes)
		assert.Equal(t, "Standup", entry.CategoryName)
		assert.Equal(t, sam, entry.Author.ID)
		assert.Nil(t, entry.SprintID)
	})

	t.Run("only an open category of the project takes time", func(t *testing.T) {
		other := category("Other")
		archived, err := thunderdome.NewTimeCategoryInput("Other", "gray", other.SortOrder, true)
		require.NoError(t, err)
		_, err = items.UpdateTimeCategory(ctx, created.ID, other.ID, archived)
		require.NoError(t, err)

		in := thunderdome.TimeEntryInput{CategoryID: other.ID, Minutes: 5, StartedAt: at("2026-12-01T14:00:00Z")}
		_, err = items.CreateTimeEntry(ctx, created.ID, sam, in)
		assert.ErrorIs(t, err, thunderdome.ErrTimeCategoryArchived)

		restored, err := thunderdome.NewTimeCategoryInput("Other", "gray", other.SortOrder, false)
		require.NoError(t, err)
		_, err = items.UpdateTimeCategory(ctx, created.ID, other.ID, restored)
		require.NoError(t, err)

		_, err = items.CreateTimeEntry(ctx, f.orgProject, sam, in)
		assert.ErrorIs(t, err, thunderdome.ErrTimeCategoryNotFound, "a category of another project")
	})

	t.Run("a sprint of another project is refused", func(t *testing.T) {
		sprint := insert(`INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'elsewhere') RETURNING id`,
			f.orgProject)

		_, err := items.CreateTimeEntry(ctx, created.ID, sam, thunderdome.TimeEntryInput{
			CategoryID: category("Review").ID, SprintID: sprint, Minutes: 5, StartedAt: at("2026-12-01T14:00:00Z"),
		})

		assert.ErrorIs(t, err, thunderdome.ErrTimeEntryInvalid)
	})

	t.Run("only the author changes an entry and an admin may delete it", func(t *testing.T) {
		planning := category("Planning")
		entry, err := items.CreateTimeEntry(ctx, created.ID, sam, thunderdome.TimeEntryInput{
			CategoryID: planning.ID, Minutes: 60, StartedAt: at("2026-12-02T15:00:00Z"),
		})
		require.NoError(t, err)

		input := thunderdome.TimeEntryInput{CategoryID: planning.ID, Minutes: 90, StartedAt: entry.StartedAt}
		_, err = items.UpdateTimeEntry(ctx, created.ID, entry.ID, alex, input)
		assert.ErrorIs(t, err, thunderdome.ErrTimeEntryForbidden)

		changed, err := items.UpdateTimeEntry(ctx, created.ID, entry.ID, sam, input)
		require.NoError(t, err)
		assert.Equal(t, 90, changed.Minutes)

		_, err = items.UpdateTimeEntry(ctx, f.orgProject, entry.ID, sam, input)
		assert.ErrorIs(t, err, thunderdome.ErrTimeEntryNotFound, "another project's entry")

		assert.ErrorIs(t, items.DeleteTimeEntry(ctx, created.ID, entry.ID, alex, false), thunderdome.ErrTimeEntryForbidden)
		require.NoError(t, items.DeleteTimeEntry(ctx, created.ID, entry.ID, alex, true))
		assert.ErrorIs(t, items.DeleteTimeEntry(ctx, created.ID, entry.ID, alex, true), thunderdome.ErrTimeEntryNotFound)
	})

	t.Run("a category with time can't be deleted", func(t *testing.T) {
		assert.ErrorIs(t, items.DeleteTimeCategory(ctx, created.ID, category("Standup").ID), thunderdome.ErrTimeCategoryInUse)
	})

	t.Run("entries are listed latest first, by person and by day in the viewer's zone", func(t *testing.T) {
		retro := category("Retrospective")
		_, err := items.CreateTimeEntry(ctx, created.ID, alex, thunderdome.TimeEntryInput{
			CategoryID: retro.ID, Minutes: 45, StartedAt: at("2026-12-03T02:00:00Z"),
		})
		require.NoError(t, err)

		all, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{})
		require.NoError(t, err)
		require.Len(t, all, 2)
		assert.Equal(t, "Retrospective", all[0].CategoryName)

		mine, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{UserID: sam})
		require.NoError(t, err)
		require.Len(t, mine, 1)
		assert.Equal(t, "Standup", mine[0].CategoryName)

		// 02:00 UTC on the 3rd is still the 2nd five hours behind
		day := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
		behind, err := items.ListTimeEntries(ctx, created.ID,
			thunderdome.TimeEntryFilter{From: day, To: day, OffsetMinutes: -300})
		require.NoError(t, err)
		require.Len(t, behind, 1)
		assert.Equal(t, "Retrospective", behind[0].CategoryName)

		utc, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{From: day, To: day})
		require.NoError(t, err)
		assert.Empty(t, utc)
	})

	t.Run("a deleted account keeps its time", func(t *testing.T) {
		gone := insertUser(t, d)
		_, err := items.CreateTimeEntry(ctx, created.ID, gone, thunderdome.TimeEntryInput{
			CategoryID: category("Meeting").ID, Minutes: 30, StartedAt: at("2026-12-04T15:00:00Z"),
		})
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, gone)
		require.NoError(t, err)

		entries, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{CategoryID: category("Meeting").ID})
		require.NoError(t, err)
		require.Len(t, entries, 1)
		assert.Nil(t, entries[0].Author)
	})
}

func TestTimesheetCategoryTime(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sam := insertUser(t, d)
	alex := insertUser(t, d)

	created := &thunderdome.Project{ProjectKey: "SHEET", Name: "sheet", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))
	lookups, err := items.GetProjectItemLookups(ctx, created.ID)
	require.NoError(t, err)
	item, err := items.CreateItem(ctx, created.ID, sam,
		thunderdome.ItemInput{Title: "Login", TypeID: findLookup(lookups.Types, "task").ID})
	require.NoError(t, err)

	at := func(value string) time.Time {
		parsed, err := time.Parse(time.RFC3339, value)
		require.NoError(t, err)
		return parsed
	}
	day := func(value string) time.Time {
		parsed, err := time.Parse(time.DateOnly, value)
		require.NoError(t, err)
		return parsed
	}
	categories, err := items.ListTimeCategories(ctx, created.ID, false)
	require.NoError(t, err)
	standup, retro := categories[0], categories[4]
	logTime := func(who string, category *thunderdome.TimeCategory, minutes int, started string) {
		_, err := items.CreateTimeEntry(ctx, created.ID, who, thunderdome.TimeEntryInput{
			CategoryID: category.ID, Minutes: minutes, StartedAt: at(started),
		})
		require.NoError(t, err)
	}
	_, err = items.CreateItemWorklog(ctx, created.ID, item.ID, sam,
		thunderdome.ItemWorklogInput{TimeSpentMinutes: 60, StartedAt: at("2026-12-01T09:00:00Z")})
	require.NoError(t, err)
	logTime(sam, standup, 15, "2026-12-01T14:00:00Z")
	_, err = items.CreateTimeEntry(ctx, created.ID, sam, thunderdome.TimeEntryInput{
		CategoryID: standup.ID, Minutes: 15, StartedAt: at("2026-12-01T15:00:00Z"), Description: "Follow-up",
	})
	require.NoError(t, err)
	logTime(alex, standup, 15, "2026-12-01T14:00:00Z")
	logTime(alex, retro, 45, "2026-12-03T23:30:00Z")
	// outside the week
	logTime(sam, retro, 500, "2026-12-07T00:00:00Z")

	t.Run("each time entry is a row of its own beside the work items", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, created.ID, day("2026-11-30"), day("2026-12-06"), 0, "")
		require.NoError(t, err)

		got := make([]string, 0)
		ids := map[string]bool{}
		for _, row := range timesheet.CategoryRows {
			assert.NotEmpty(t, row.CategoryColor)
			ids[row.EntryID] = true
			got = append(got, fmt.Sprintf("%s %s %s %d %q", row.CategoryName, row.Date, row.UserID, row.Minutes,
				row.Description))
		}
		assert.ElementsMatch(t, []string{
			"Standup 2026-12-01 " + sam + ` 15 ""`,
			"Standup 2026-12-01 " + sam + ` 15 "Follow-up"`,
			"Standup 2026-12-01 " + alex + ` 15 ""`,
			"Retrospective 2026-12-03 " + alex + ` 45 ""`,
		}, got)
		assert.Len(t, ids, 4)
		assert.Len(t, timesheet.Rows, 1, "the work item is still there")
	})

	t.Run("members total all their time, on work items or not", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, created.ID, day("2026-11-30"), day("2026-12-06"), 0, "")
		require.NoError(t, err)

		totals := map[string]int{}
		for _, member := range timesheet.Members {
			totals[member.ID] = member.TotalMinutes
		}
		assert.Equal(t, map[string]int{sam: 90, alex: 60}, totals)
	})

	t.Run("one member is picked out, without losing the others as members", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, created.ID, day("2026-11-30"), day("2026-12-06"), 0, alex)
		require.NoError(t, err)

		assert.Len(t, timesheet.CategoryRows, 2)
		assert.Empty(t, timesheet.Rows)
		assert.Len(t, timesheet.Members, 2)
	})

	t.Run("days are the viewer's", func(t *testing.T) {
		// 23:30 UTC on the 3rd is the 4th an hour ahead
		timesheet, err := items.ListTimesheet(ctx, created.ID, day("2026-12-04"), day("2026-12-04"), 60, "")
		require.NoError(t, err)

		require.Len(t, timesheet.CategoryRows, 1)
		assert.Equal(t, "2026-12-04", timesheet.CategoryRows[0].Date)
	})

	t.Run("time on categories alone makes a member", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, created.ID, day("2026-12-03"), day("2026-12-03"), 0, "")
		require.NoError(t, err)

		assert.Empty(t, timesheet.Rows)
		require.Len(t, timesheet.Members, 1)
		assert.Equal(t, alex, timesheet.Members[0].ID)
	})
}

func TestProjectCeremonies(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	member := insertUser(t, d)
	outsider := insertUser(t, d)
	insertID(t, d, `INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2) RETURNING user_id`, f.team, member)

	created := &thunderdome.Project{ProjectKey: "RITE", Name: "rite", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))
	categories, err := items.ListTimeCategories(ctx, created.ID, false)
	require.NoError(t, err)
	standup, retro := categories[0], categories[4]

	standupInput := func() thunderdome.CeremonyInput {
		input := thunderdome.CeremonyInput{
			CategoryID: standup.ID, Title: "Daily standup", DurationMinutes: 15, StartTime: "09:00",
			TimeZone: "America/New_York", Weekdays: []int{1, 2, 3, 4, 5}, StartDate: "2026-12-01", Active: true,
			AllMembers: true,
		}
		require.NoError(t, input.Normalize())
		return input
	}

	t.Run("a ceremony is held on weekdays at a time of day in a zone", func(t *testing.T) {
		ceremony, err := items.CreateCeremony(ctx, created.ID, member, standupInput())

		require.NoError(t, err)
		assert.Equal(t, "Daily standup", ceremony.Title)
		assert.Equal(t, "Standup", ceremony.CategoryName)
		assert.Equal(t, "09:00", ceremony.StartTime)
		assert.Equal(t, "America/New_York", ceremony.TimeZone)
		assert.Equal(t, []int{1, 2, 3, 4, 5}, ceremony.Weekdays)
		assert.Equal(t, 1, ceremony.IntervalWeeks)
		assert.Equal(t, "2026-12-01", ceremony.StartDate)
		assert.Empty(t, ceremony.EndDate)
		assert.True(t, ceremony.AllMembers)
		assert.Empty(t, ceremony.Attendees)
		assert.Len(t, ceremony.Occurrences(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)), 5)
	})

	t.Run("a retro every other Thursday is limited to named members", func(t *testing.T) {
		input := thunderdome.CeremonyInput{
			CategoryID: retro.ID, Title: "Sprint retro", DurationMinutes: 60, StartTime: "15:00",
			TimeZone: "America/New_York", Weekdays: []int{4}, IntervalWeeks: 2, StartDate: "2026-12-03",
			EndDate: "2027-06-30", Active: true, AttendeeIDs: []string{member},
		}
		require.NoError(t, input.Normalize())

		ceremony, err := items.CreateCeremony(ctx, created.ID, member, input)

		require.NoError(t, err)
		assert.False(t, ceremony.AllMembers)
		require.Len(t, ceremony.Attendees, 1)
		assert.Equal(t, member, ceremony.Attendees[0].ID)
		assert.Equal(t, "2027-06-30", ceremony.EndDate)
		assert.Equal(t, 2, ceremony.IntervalWeeks)
	})

	t.Run("they are listed by the time they start", func(t *testing.T) {
		ceremonies, err := items.ListCeremonies(ctx, created.ID)

		require.NoError(t, err)
		require.Len(t, ceremonies, 2)
		assert.Equal(t, "Daily standup", ceremonies[0].Title)
		assert.Equal(t, "Sprint retro", ceremonies[1].Title)
		assert.Len(t, ceremonies[1].Attendees, 1)
	})

	t.Run("only people with access to the project can be named", func(t *testing.T) {
		input := standupInput()
		input.AllMembers, input.AttendeeIDs = false, []string{outsider}

		_, err := items.CreateCeremony(ctx, created.ID, member, input)

		assert.ErrorIs(t, err, thunderdome.ErrCeremonyInvalid)
		ceremonies, err := items.ListCeremonies(ctx, created.ID)
		require.NoError(t, err)
		assert.Len(t, ceremonies, 2, "nothing was kept")
	})

	t.Run("the category must be the project's own", func(t *testing.T) {
		other := &thunderdome.Project{ProjectKey: "OTHER", Name: "other", TeamID: &f.team}
		require.NoError(t, projects.CreateProject(ctx, other))
		elsewhere, err := items.ListTimeCategories(ctx, other.ID, false)
		require.NoError(t, err)
		input := standupInput()
		input.CategoryID = elsewhere[0].ID

		_, err = items.CreateCeremony(ctx, created.ID, member, input)

		assert.ErrorIs(t, err, thunderdome.ErrTimeCategoryNotFound)
	})

	t.Run("a ceremony is paused, moved to everyone and given an end", func(t *testing.T) {
		ceremonies, err := items.ListCeremonies(ctx, created.ID)
		require.NoError(t, err)
		retroCeremony := ceremonies[1]
		input := thunderdome.CeremonyInput{
			CategoryID: retro.ID, Title: "Sprint retro", DurationMinutes: 45, StartTime: "16:00",
			TimeZone: "Europe/London", Weekdays: []int{4}, IntervalWeeks: 2, StartDate: "2026-12-03", Active: false,
			AllMembers: true,
		}
		require.NoError(t, input.Normalize())

		changed, err := items.UpdateCeremony(ctx, created.ID, retroCeremony.ID, input)

		require.NoError(t, err)
		assert.False(t, changed.Active)
		assert.Equal(t, "Europe/London", changed.TimeZone)
		assert.Empty(t, changed.Attendees)
		assert.Empty(t, changed.EndDate)
		assert.Empty(t, changed.Occurrences(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)))

		_, err = items.UpdateCeremony(ctx, created.ID, "6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11", input)
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyNotFound)
		_, err = items.UpdateCeremony(ctx, f.orgProject, retroCeremony.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyNotFound, "another project's ceremony")
	})

	t.Run("deleting one keeps the time logged from it", func(t *testing.T) {
		ceremonies, err := items.ListCeremonies(ctx, created.ID)
		require.NoError(t, err)
		entry, err := items.CreateTimeEntry(ctx, created.ID, member, thunderdome.TimeEntryInput{
			CategoryID: standup.ID, Minutes: 15, StartedAt: time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC),
		})
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_time_entry SET ceremony_id = $1 WHERE id = $2`, ceremonies[0].ID, entry.ID)
		require.NoError(t, err)

		require.NoError(t, items.DeleteCeremony(ctx, created.ID, ceremonies[0].ID))

		entries, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{})
		require.NoError(t, err)
		assert.Len(t, entries, 1)
		assert.ErrorIs(t, items.DeleteCeremony(ctx, created.ID, ceremonies[0].ID), thunderdome.ErrCeremonyNotFound)
	})

	t.Run("a project has a limited number", func(t *testing.T) {
		for range thunderdome.CeremoniesMax {
			_, err := items.CreateCeremony(ctx, created.ID, member, standupInput())
			if err != nil {
				assert.ErrorIs(t, err, thunderdome.ErrCeremonyLimitReached)
				return
			}
		}
		_, err := items.CreateCeremony(ctx, created.ID, member, standupInput())
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyLimitReached)
	})
}

func TestCeremonyOccurrenceCancellation(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	admin := insertUser(t, d)

	created := &thunderdome.Project{ProjectKey: "HOLI", Name: "holiday", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))
	categories, err := items.ListTimeCategories(ctx, created.ID, false)
	require.NoError(t, err)
	input := thunderdome.CeremonyInput{
		CategoryID: categories[0].ID, Title: "Standup", DurationMinutes: 15, StartTime: "09:00", TimeZone: "America/New_York",
		Weekdays: []int{1, 2, 3, 4, 5}, StartDate: "2026-12-01", Active: true, AllMembers: true,
	}
	require.NoError(t, input.Normalize())
	ceremony, err := items.CreateCeremony(ctx, created.ID, admin, input)
	require.NoError(t, err)
	christmas := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)

	t.Run("one day is called off and the series goes on", func(t *testing.T) {
		changed, err := items.CancelCeremonyOccurrence(ctx, created.ID, ceremony.ID, christmas, admin, true)

		require.NoError(t, err)
		assert.Equal(t, []string{"2026-12-25"}, changed.CancelledDates)
		occurrences := changed.Occurrences(time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC))
		require.Len(t, occurrences, 3)
		assert.True(t, occurrences[1].Cancelled)
		assert.False(t, occurrences[2].Cancelled)
	})

	t.Run("calling off a day again changes nothing", func(t *testing.T) {
		changed, err := items.CancelCeremonyOccurrence(ctx, created.ID, ceremony.ID, christmas, admin, true)

		require.NoError(t, err)
		assert.Len(t, changed.CancelledDates, 1)
	})

	t.Run("a day it is not held on can't be called off", func(t *testing.T) {
		saturday := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

		_, err := items.CancelCeremonyOccurrence(ctx, created.ID, ceremony.ID, saturday, admin, true)

		assert.ErrorIs(t, err, thunderdome.ErrCeremonyOccurrenceInvalid)
	})

	t.Run("another project's ceremony is not found", func(t *testing.T) {
		_, err := items.CancelCeremonyOccurrence(ctx, f.orgProject, ceremony.ID, christmas, admin, true)

		assert.ErrorIs(t, err, thunderdome.ErrCeremonyNotFound)
	})

	t.Run("the day is brought back", func(t *testing.T) {
		changed, err := items.CancelCeremonyOccurrence(ctx, created.ID, ceremony.ID, christmas, admin, false)

		require.NoError(t, err)
		assert.Empty(t, changed.CancelledDates)
	})
}

func TestCeremonyConfirmAndSkip(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sam := insertUser(t, d)
	alex := insertUser(t, d)
	for _, id := range []string{sam, alex} {
		insertID(t, d, `INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2) RETURNING user_id`, f.team, id)
	}

	created := &thunderdome.Project{ProjectKey: "CONF", Name: "confirm", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))
	categories, err := items.ListTimeCategories(ctx, created.ID, false)
	require.NoError(t, err)
	input := thunderdome.CeremonyInput{
		CategoryID: categories[0].ID, Title: "Daily standup", DurationMinutes: 15, StartTime: "09:00",
		TimeZone: "America/New_York", Weekdays: []int{1, 2, 3, 4, 5}, StartDate: "2026-12-01", Active: true, AllMembers: true,
	}
	require.NoError(t, input.Normalize())
	standup, err := items.CreateCeremony(ctx, created.ID, sam, input)
	require.NoError(t, err)
	limited := input
	limited.Title, limited.AllMembers, limited.AttendeeIDs = "Sam only", false, []string{sam}
	only, err := items.CreateCeremony(ctx, created.ID, sam, limited)
	require.NoError(t, err)

	// a Friday, noon in New York
	now := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	date := func(value string) time.Time {
		return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, mustDays(t, value))
	}
	pendingDates := func(user string) []string {
		pending, err := items.ListPendingCeremonies(ctx, created.ID, user, now)
		require.NoError(t, err)
		list := make([]string, 0, len(pending))
		for _, p := range pending {
			list = append(list, p.Title+" "+p.Date)
		}
		return list
	}

	t.Run("each person is asked about the ceremonies that are theirs", func(t *testing.T) {
		assert.Len(t, pendingDates(sam), 20, "ten days of each of the two ceremonies")
		assert.Len(t, pendingDates(alex), 10, "not the one limited to Sam")
		assert.Equal(t, "Daily standup 2026-12-18", pendingDates(alex)[0], "the latest first")
	})

	t.Run("confirming logs the time once, as long as the ceremony by default", func(t *testing.T) {
		entry, err := items.ConfirmCeremonyOccurrence(ctx, created.ID, standup.ID, sam, date("2026-12-17"), 0, now)

		require.NoError(t, err)
		assert.Equal(t, 15, entry.Minutes)
		assert.Equal(t, "Daily standup", entry.Description)
		assert.True(t, entry.StartedAt.Equal(time.Date(2026, 12, 17, 14, 0, 0, 0, time.UTC)), "09:00 in New York")
		assert.NotContains(t, pendingDates(sam), "Daily standup 2026-12-17")
		assert.Contains(t, pendingDates(alex), "Daily standup 2026-12-17", "their own answer is still open")

		_, err = items.ConfirmCeremonyOccurrence(ctx, created.ID, standup.ID, sam, date("2026-12-17"), 0, now)
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyOccurrenceNotPending)
	})

	t.Run("the minutes can be adjusted but not past a day", func(t *testing.T) {
		entry, err := items.ConfirmCeremonyOccurrence(ctx, created.ID, standup.ID, sam, date("2026-12-16"), 25, now)
		require.NoError(t, err)
		assert.Equal(t, 25, entry.Minutes)

		_, err = items.ConfirmCeremonyOccurrence(ctx, created.ID, standup.ID, sam, date("2026-12-15"), 1441, now)
		assert.ErrorIs(t, err, thunderdome.ErrTimeEntryInvalid)
		assert.Contains(t, pendingDates(sam), "Daily standup 2026-12-15", "a refused answer isn't spent")
	})

	t.Run("skipping logs nothing and isn't asked again", func(t *testing.T) {
		require.NoError(t, items.SkipCeremonyOccurrence(ctx, created.ID, standup.ID, sam, date("2026-12-15"), now))

		assert.NotContains(t, pendingDates(sam), "Daily standup 2026-12-15")
		assert.ErrorIs(t, items.SkipCeremonyOccurrence(ctx, created.ID, standup.ID, sam, date("2026-12-15"), now),
			thunderdome.ErrCeremonyOccurrenceNotPending)
		entries, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{UserID: sam})
		require.NoError(t, err)
		assert.Len(t, entries, 2)
	})

	t.Run("a ceremony that isn't theirs, isn't over, is old or was called off can't be answered", func(t *testing.T) {
		_, err := items.ConfirmCeremonyOccurrence(ctx, created.ID, only.ID, alex, date("2026-12-14"), 0, now)
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyOccurrenceNotPending, "limited to Sam")

		_, err = items.ConfirmCeremonyOccurrence(ctx, created.ID, standup.ID, alex, date("2026-12-18"), 0,
			time.Date(2026, 12, 18, 14, 10, 0, 0, time.UTC))
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyOccurrenceNotPending, "ends at 14:15 UTC")

		_, err = items.ConfirmCeremonyOccurrence(ctx, created.ID, standup.ID, alex, date("2026-12-02"), 0, now)
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyOccurrenceNotPending, "older than 14 days")

		_, err = items.CancelCeremonyOccurrence(ctx, created.ID, standup.ID, date("2026-12-11"), sam, true)
		require.NoError(t, err)
		_, err = items.ConfirmCeremonyOccurrence(ctx, created.ID, standup.ID, alex, date("2026-12-11"), 0, now)
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyOccurrenceNotPending, "called off")

		_, err = items.ConfirmCeremonyOccurrence(ctx, created.ID, standup.ID, alex, date("2026-12-19"), 0, now)
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyOccurrenceNotPending, "a Saturday")
	})

	t.Run("another project's ceremony is not found", func(t *testing.T) {
		_, err := items.ConfirmCeremonyOccurrence(ctx, f.orgProject, standup.ID, sam, date("2026-12-14"), 0, now)

		assert.ErrorIs(t, err, thunderdome.ErrCeremonyNotFound)
	})

	t.Run("deleting the time doesn't bring the question back", func(t *testing.T) {
		entries, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{UserID: sam})
		require.NoError(t, err)
		require.NoError(t, items.DeleteTimeEntry(ctx, created.ID, entries[0].ID, sam, false))

		assert.NotContains(t, pendingDates(sam), "Daily standup 2026-12-17")
	})
}

// mustDays is how many days after the first of December 2026 a YYYY-MM-DD date is
func mustDays(t *testing.T, value string) int {
	t.Helper()
	parsed, err := time.Parse(time.DateOnly, value)
	require.NoError(t, err)

	return int(parsed.Sub(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).Hours() / 24)
}

func TestTimeSuggestionsFromGames(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sam := insertUser(t, d)
	alex := insertUser(t, d)
	spectator := insertUser(t, d)
	created := &thunderdome.Project{ProjectKey: "SUGG", Name: "suggest", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))
	categories, err := items.ListTimeCategories(ctx, created.ID, false)
	require.NoError(t, err)

	now := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	game := func(name string, linked bool, started time.Time, ended *time.Time) string {
		id := insertID(t, d, `INSERT INTO thunderdome.poker (owner_id, name, created_date, end_time)
			VALUES ($1, $2, $3, $4) RETURNING id`, sam, name, started, ended)
		if linked {
			insertID(t, d, `INSERT INTO thunderdome.project_poker (poker_id, project_id) VALUES ($1, $2) RETURNING poker_id`, id, created.ID)
		}
		insertID(t, d, `INSERT INTO thunderdome.poker_user (poker_id, user_id) VALUES ($1, $2) RETURNING user_id`, id, sam)
		insertID(t, d, `INSERT INTO thunderdome.poker_user (poker_id, user_id, spectator) VALUES ($1, $2, true) RETURNING user_id`, id, spectator)

		return id
	}
	story := func(gameID string, position int, started time.Time, minutes int) {
		insertID(t, d, `INSERT INTO thunderdome.poker_story (poker_id, name, "position", votestart_time, voteend_time)
			VALUES ($1, 'story', $2, $3, $4) RETURNING id`, gameID, position, started, started.Add(time.Duration(minutes)*time.Minute))
	}
	ended := func(at time.Time) *time.Time { return &at }

	voted := game("Voted game", true, now.Add(-5*time.Hour), ended(now.Add(-1*time.Hour)))
	story(voted, 1, now.Add(-4*time.Hour), 10)
	story(voted, 2, now.Add(-3*time.Hour), 20)
	game("Quiet game", true, now.Add(-3*time.Hour), ended(now.Add(-2*time.Hour)))
	game("Marathon", true, now.Add(-40*time.Hour), ended(now.Add(-30*time.Minute)))
	game("Still running", true, now.Add(-time.Hour), nil)
	game("Not in the project", false, now.Add(-3*time.Hour), ended(now.Add(-2*time.Hour)))
	game("Too old", true, now.AddDate(0, 0, -20), ended(now.AddDate(0, 0, -20).Add(time.Hour)))

	list := func(user string) []*thunderdome.TimeSuggestion {
		suggestions, err := items.ListTimeSuggestions(ctx, created.ID, user, now)
		require.NoError(t, err)
		return suggestions
	}
	names := func(suggestions []*thunderdome.TimeSuggestion) []string {
		list := make([]string, 0, len(suggestions))
		for _, suggestion := range suggestions {
			list = append(list, suggestion.Name)
		}
		return list
	}

	t.Run("a player gets the finished games of the project from the last 14 days, the latest first", func(t *testing.T) {
		assert.Equal(t, []string{"Marathon", "Voted game", "Quiet game"}, names(list(sam)))
	})

	t.Run("the minutes are the voting, else the length of the game, capped at 8 hours", func(t *testing.T) {
		got := list(sam)

		require.NotNil(t, got[1].Minutes)
		assert.Equal(t, 30, *got[1].Minutes, "10m and 20m of voting")
		assert.Equal(t, 60, *got[2].Minutes, "no voting, so creation to end")
		assert.Equal(t, 480, *got[0].Minutes, "39 and a half hours is capped")
		assert.Equal(t, thunderdome.TimeSourcePoker, got[1].SourceType)
		assert.Equal(t, categories[1].ID, got[1].CategoryID, "Planning")
	})

	t.Run("only people who played are asked, not spectators", func(t *testing.T) {
		assert.Empty(t, list(alex))
		assert.Empty(t, list(spectator))
	})

	t.Run("confirming logs the time once, with the minutes and category given", func(t *testing.T) {
		got := list(sam)[1]

		entry, err := items.ConfirmTimeSuggestion(ctx, created.ID, sam, got.SourceType, got.SourceID,
			thunderdome.TimeSuggestionConfirmation{CategoryID: categories[1].ID, Minutes: 45}, now)

		require.NoError(t, err)
		assert.Equal(t, 45, entry.Minutes)
		assert.Equal(t, "Voted game", entry.Description)
		assert.Equal(t, []string{"Marathon", "Quiet game"}, names(list(sam)))

		_, err = items.ConfirmTimeSuggestion(ctx, created.ID, sam, got.SourceType, got.SourceID,
			thunderdome.TimeSuggestionConfirmation{CategoryID: categories[1].ID, Minutes: 45}, now)
		assert.ErrorIs(t, err, thunderdome.ErrTimeSuggestionNotFound)
	})

	t.Run("an archived category refuses the time and keeps the suggestion", func(t *testing.T) {
		archived, err := items.CreateTimeCategory(ctx, created.ID, thunderdome.TimeCategoryInput{Name: "Gone", Color: "gray", Archived: true})
		require.NoError(t, err)
		got := list(sam)[0]

		_, err = items.ConfirmTimeSuggestion(ctx, created.ID, sam, got.SourceType, got.SourceID,
			thunderdome.TimeSuggestionConfirmation{CategoryID: archived.ID, Minutes: 5}, now)

		assert.ErrorIs(t, err, thunderdome.ErrTimeCategoryArchived)
		assert.Len(t, list(sam), 2)
	})

	t.Run("dismissing logs nothing and isn't suggested again", func(t *testing.T) {
		got := list(sam)[0]

		require.NoError(t, items.DismissTimeSuggestion(ctx, created.ID, sam, got.SourceType, got.SourceID, now))

		assert.Equal(t, []string{"Quiet game"}, names(list(sam)))
		assert.ErrorIs(t, items.DismissTimeSuggestion(ctx, created.ID, sam, got.SourceType, got.SourceID, now),
			thunderdome.ErrTimeSuggestionNotFound)
		entries, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{UserID: sam})
		require.NoError(t, err)
		assert.Len(t, entries, 1)
	})

	t.Run("one's answer is not another's", func(t *testing.T) {
		quiet := list(sam)[0]
		insertID(t, d, `INSERT INTO thunderdome.poker_user (poker_id, user_id) VALUES ($1, $2) RETURNING user_id`, quiet.SourceID, alex)

		require.NoError(t, items.DismissTimeSuggestion(ctx, created.ID, alex, quiet.SourceType, quiet.SourceID, now))

		assert.Equal(t, []string{"Quiet game"}, names(list(sam)))
	})

	t.Run("a game that isn't theirs can't be answered", func(t *testing.T) {
		err := items.DismissTimeSuggestion(ctx, created.ID, spectator, thunderdome.TimeSourcePoker, voted, now)

		assert.ErrorIs(t, err, thunderdome.ErrTimeSuggestionNotFound)
	})
}

func TestTimeSuggestionsFromRetros(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sam := insertUser(t, d)
	alex := insertUser(t, d)
	created := &thunderdome.Project{ProjectKey: "RETS", Name: "retros", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))
	categories, err := items.ListTimeCategories(ctx, created.ID, false)
	require.NoError(t, err)

	now := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	retro := func(name string, phase string, linked bool, started time.Time, ended time.Time) string {
		id := insertID(t, d, `INSERT INTO thunderdome.retro (owner_id, name, phase, created_date, updated_date, completed_date)
			VALUES ($1, $2, $3::text, $4, $5, CASE WHEN $3::text = 'completed' THEN $5::timestamptz END) RETURNING id`,
			sam, name, phase, started, ended)
		if linked {
			insertID(t, d, `INSERT INTO thunderdome.project_retro (retro_id, project_id) VALUES ($1, $2) RETURNING retro_id`, id, created.ID)
		}
		insertID(t, d, `INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2) RETURNING user_id`, id, sam)
		insertID(t, d, `INSERT INTO thunderdome.retro_user (retro_id, user_id, spectator) VALUES ($1, $2, true) RETURNING user_id`, id, alex)

		return id
	}
	done := retro("Sprint 12 retro", "completed", true, now.Add(-3*time.Hour), now.Add(-2*time.Hour))
	retro("Still going", "action_items", true, now.Add(-3*time.Hour), now.Add(-2*time.Hour))
	retro("Not in the project", "completed", false, now.Add(-3*time.Hour), now.Add(-2*time.Hour))
	retro("Long ago", "completed", true, now.AddDate(0, 0, -30), now.AddDate(0, 0, -30).Add(time.Hour))

	list := func(user string) []*thunderdome.TimeSuggestion {
		suggestions, err := items.ListTimeSuggestions(ctx, created.ID, user, now)
		require.NoError(t, err)
		return suggestions
	}

	t.Run("a participant gets the completed retros of the project from the last 14 days", func(t *testing.T) {
		got := list(sam)

		require.Len(t, got, 1)
		assert.Equal(t, thunderdome.TimeSourceRetro, got[0].SourceType)
		assert.Equal(t, done, got[0].SourceID)
		assert.Equal(t, "Sprint 12 retro", got[0].Name)
		require.NotNil(t, got[0].Minutes)
		assert.Equal(t, 60, *got[0].Minutes, "from the start to completed")
		assert.Equal(t, categories[4].ID, got[0].CategoryID, "Retrospective")
	})

	t.Run("a spectator isn't asked", func(t *testing.T) {
		assert.Empty(t, list(alex))
	})

	t.Run("confirming logs the time once, linked to the retro", func(t *testing.T) {
		entry, err := items.ConfirmTimeSuggestion(ctx, created.ID, sam, thunderdome.TimeSourceRetro, done,
			thunderdome.TimeSuggestionConfirmation{CategoryID: categories[4].ID, Minutes: 50}, now)

		require.NoError(t, err)
		assert.Equal(t, 50, entry.Minutes)
		assert.Empty(t, list(sam))
		var sourceType, sourceID string
		require.NoError(t, d.DB.QueryRow(`SELECT source_type, source_id FROM thunderdome.project_time_entry WHERE id = $1`,
			entry.ID).Scan(&sourceType, &sourceID))
		assert.Equal(t, thunderdome.TimeSourceRetro, sourceType)
		assert.Equal(t, done, sourceID)
	})
}

func TestTimeSuggestionsFromStoryboards(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sam := insertUser(t, d)
	alex := insertUser(t, d)
	created := &thunderdome.Project{ProjectKey: "BRDS", Name: "boards", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))
	categories, err := items.ListTimeCategories(ctx, created.ID, false)
	require.NoError(t, err)

	now := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	board := func(name string, linked bool, updated time.Time) string {
		id := insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name, created_date, updated_date)
			VALUES ($1, $2, $3, $3) RETURNING id`, sam, name, updated)
		if linked {
			insertID(t, d, `INSERT INTO thunderdome.project_storyboard (storyboard_id, project_id) VALUES ($1, $2) RETURNING storyboard_id`, id, created.ID)
		}
		insertID(t, d, `INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2) RETURNING user_id`, id, sam)

		return id
	}
	mapped := board("Onboarding map", true, now.Add(-26*time.Hour))
	board("Not in the project", false, now.Add(-26*time.Hour))
	board("Long ago", true, now.AddDate(0, 0, -30))

	list := func(user string) []*thunderdome.TimeSuggestion {
		suggestions, err := items.ListTimeSuggestions(ctx, created.ID, user, now)
		require.NoError(t, err)
		return suggestions
	}

	t.Run("a participant gets the boards of the project updated in the last 14 days, without minutes", func(t *testing.T) {
		got := list(sam)

		require.Len(t, got, 1)
		assert.Equal(t, thunderdome.TimeSourceStoryboard, got[0].SourceType)
		assert.Equal(t, mapped, got[0].SourceID)
		assert.Nil(t, got[0].Minutes, "a storyboard keeps no duration")
		assert.True(t, got[0].EndedAt.Equal(now.Add(-26*time.Hour)), "the day it was updated")
		assert.Equal(t, categories[2].ID, got[0].CategoryID, "Refinement")
	})

	t.Run("someone who didn't take part isn't asked", func(t *testing.T) {
		assert.Empty(t, list(alex))
	})

	t.Run("confirming logs the minutes the person gave, on the day it was updated", func(t *testing.T) {
		entry, err := items.ConfirmTimeSuggestion(ctx, created.ID, sam, thunderdome.TimeSourceStoryboard, mapped,
			thunderdome.TimeSuggestionConfirmation{CategoryID: categories[2].ID, Minutes: 90, Description: "mapped onboarding"}, now)

		require.NoError(t, err)
		assert.Equal(t, 90, entry.Minutes)
		assert.Equal(t, "mapped onboarding", entry.Description)
		assert.True(t, entry.StartedAt.Equal(now.Add(-26*time.Hour)))
		assert.Empty(t, list(sam))
	})
}

func TestSuggestionsInsideCeremonies(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sam := insertUser(t, d)
	insertID(t, d, `INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2) RETURNING user_id`, f.team, sam)
	created := &thunderdome.Project{ProjectKey: "OVER", Name: "overlap", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))
	categories, err := items.ListTimeCategories(ctx, created.ID, false)
	require.NoError(t, err)
	planning, retroCategory := categories[1], categories[4]

	// Thursdays at 15:00 for an hour is 20:00 to 21:00 UTC, Wednesdays at 10:00 is 15:00 to 16:00 UTC
	schedule := func(title string, category string, weekday int, clock string) *thunderdome.ProjectCeremony {
		input := thunderdome.CeremonyInput{
			CategoryID: category, Title: title, DurationMinutes: 60, StartTime: clock, TimeZone: "America/New_York",
			Weekdays: []int{weekday}, StartDate: "2026-12-01", Active: true, AllMembers: true,
		}
		require.NoError(t, input.Normalize())
		ceremony, err := items.CreateCeremony(ctx, created.ID, sam, input)
		require.NoError(t, err)
		return ceremony
	}
	retroSlot := schedule("Sprint retro", retroCategory.ID, 4, "15:00")
	planningSlot := schedule("Planning", planning.ID, 3, "10:00")

	now := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	at := func(day int, hour int, minute int) time.Time {
		return time.Date(2026, 12, day, hour, minute, 0, 0, time.UTC)
	}
	retro := func(name string, started time.Time, ended time.Time) string {
		id := insertID(t, d, `INSERT INTO thunderdome.retro (owner_id, name, phase, created_date, updated_date, completed_date)
			VALUES ($1, $2, 'completed', $3, $4, $4) RETURNING id`, sam, name, started, ended)
		insertID(t, d, `INSERT INTO thunderdome.project_retro (retro_id, project_id) VALUES ($1, $2) RETURNING retro_id`, id, created.ID)
		insertID(t, d, `INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2) RETURNING user_id`, id, sam)
		return id
	}
	game := func(name string, started time.Time, ended time.Time) string {
		id := insertID(t, d, `INSERT INTO thunderdome.poker (owner_id, name, created_date, end_time)
			VALUES ($1, $2, $3, $4) RETURNING id`, sam, name, started, ended)
		insertID(t, d, `INSERT INTO thunderdome.project_poker (poker_id, project_id) VALUES ($1, $2) RETURNING poker_id`, id, created.ID)
		insertID(t, d, `INSERT INTO thunderdome.poker_user (poker_id, user_id) VALUES ($1, $2) RETURNING user_id`, id, sam)
		return id
	}
	suggestion := func(name string) *thunderdome.TimeSuggestion {
		suggestions, err := items.ListTimeSuggestions(ctx, created.ID, sam, now)
		require.NoError(t, err)
		for _, s := range suggestions {
			if s.Name == name {
				return s
			}
		}
		return nil
	}
	pendingDates := func() []string {
		pending, err := items.ListPendingCeremonies(ctx, created.ID, sam, now)
		require.NoError(t, err)
		list := make([]string, 0, len(pending))
		for _, p := range pending {
			list = append(list, p.Title+" "+p.Date)
		}
		return list
	}
	entryCount := func() int {
		entries, err := items.ListTimeEntries(ctx, created.ID, thunderdome.TimeEntryFilter{UserID: sam})
		require.NoError(t, err)
		return len(entries)
	}
	day := func(value string) time.Time {
		return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, mustDays(t, value))
	}

	inSlot := retro("Retro in the slot", at(17, 20, 0), at(17, 20, 50))
	confirmedFirst := retro("Retro after the ceremony was confirmed", at(10, 20, 0), at(10, 20, 55))
	touching := retro("Retro right after the slot", at(17, 21, 0), at(17, 22, 0))
	game("Game in a retro slot", at(17, 20, 0), at(17, 20, 40))
	dismissed := game("Game in the planning slot", at(16, 15, 0), at(16, 15, 45))

	t.Run("a retro inside the retro slot is one suggestion tied to it, and the slot isn't asked again", func(t *testing.T) {
		got := suggestion("Retro in the slot")

		require.NotNil(t, got)
		assert.Equal(t, retroSlot.ID, got.CeremonyID)
		assert.Equal(t, "2026-12-17", got.OccurrenceDate)
		assert.NotContains(t, pendingDates(), "Sprint retro 2026-12-17")
		assert.Contains(t, pendingDates(), "Planning 2026-12-09", "a slot with nothing held in it is still asked")
	})

	t.Run("a retro right after the slot, or a game of another category inside it, stands alone", func(t *testing.T) {
		assert.Empty(t, suggestion("Retro right after the slot").CeremonyID, "touching isn't overlap")
		assert.Empty(t, suggestion("Game in a retro slot").CeremonyID, "Planning isn't Retrospective")
		_ = touching
	})

	t.Run("confirming the suggestion logs one entry for both", func(t *testing.T) {
		entry, err := items.ConfirmTimeSuggestion(ctx, created.ID, sam, thunderdome.TimeSourceRetro, inSlot,
			thunderdome.TimeSuggestionConfirmation{CategoryID: retroCategory.ID, Minutes: 50}, now)

		require.NoError(t, err)
		assert.Equal(t, 50, entry.Minutes)
		assert.Equal(t, 1, entryCount())
		assert.Nil(t, suggestion("Retro in the slot"))
		assert.NotContains(t, pendingDates(), "Sprint retro 2026-12-17")
		_, err = items.ConfirmCeremonyOccurrence(ctx, created.ID, retroSlot.ID, sam, day("2026-12-17"), 0, now)
		assert.ErrorIs(t, err, thunderdome.ErrCeremonyOccurrenceNotPending, "answered by the suggestion")
		assert.Equal(t, 1, entryCount())
	})

	t.Run("a slot confirmed first leaves nothing to suggest for the same time", func(t *testing.T) {
		_, err := items.ConfirmCeremonyOccurrence(ctx, created.ID, retroSlot.ID, sam, day("2026-12-10"), 0, now)
		require.NoError(t, err)

		assert.Nil(t, suggestion("Retro after the ceremony was confirmed"))
		assert.Equal(t, 2, entryCount())
		_ = confirmedFirst
	})

	t.Run("dismissing the suggestion asks about the slot again", func(t *testing.T) {
		got := suggestion("Game in the planning slot")
		require.NotNil(t, got)
		assert.Equal(t, planningSlot.ID, got.CeremonyID)
		assert.NotContains(t, pendingDates(), "Planning 2026-12-16")

		require.NoError(t, items.DismissTimeSuggestion(ctx, created.ID, sam, thunderdome.TimeSourcePoker, dismissed, now))

		assert.Contains(t, pendingDates(), "Planning 2026-12-16")
	})

	t.Run("a slot that was skipped doesn't hide a game held in it", func(t *testing.T) {
		skipped := game("Game after a skipped slot", at(9, 15, 0), at(9, 15, 30))
		require.NoError(t, items.SkipCeremonyOccurrence(ctx, created.ID, planningSlot.ID, sam, day("2026-12-09"), now))

		got := suggestion("Game after a skipped slot")

		require.NotNil(t, got)
		assert.Empty(t, got.CeremonyID)
		_ = skipped
	})
}

func TestCeremonyCategoriesAndSharedGames(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sam := insertUser(t, d)
	made := func(key string) *thunderdome.Project {
		p := &thunderdome.Project{ProjectKey: key, Name: key, TeamID: &f.team}
		require.NoError(t, projects.CreateProject(ctx, p))
		return p
	}
	first, second := made("ONE"), made("TWO")
	categories, err := items.ListTimeCategories(ctx, first.ID, false)
	require.NoError(t, err)
	input := func(category string) thunderdome.CeremonyInput {
		in := thunderdome.CeremonyInput{
			CategoryID: category, Title: "Standup", DurationMinutes: 15, StartTime: "09:00", TimeZone: "UTC",
			Weekdays: []int{1}, StartDate: "2026-12-01", Active: true, AllMembers: true,
		}
		require.NoError(t, in.Normalize())
		return in
	}

	t.Run("a category a ceremony uses is archived, not deleted", func(t *testing.T) {
		ceremony, err := items.CreateCeremony(ctx, first.ID, sam, input(categories[0].ID))
		require.NoError(t, err)

		assert.ErrorIs(t, items.DeleteTimeCategory(ctx, first.ID, categories[0].ID), thunderdome.ErrTimeCategoryInUse)
		require.NoError(t, items.DeleteCeremony(ctx, first.ID, ceremony.ID))
		assert.NoError(t, items.DeleteTimeCategory(ctx, first.ID, categories[0].ID))
	})

	t.Run("a ceremony can't be scheduled for an archived category, but keeps one archived since", func(t *testing.T) {
		archived, err := items.UpdateTimeCategory(ctx, first.ID, categories[1].ID,
			thunderdome.TimeCategoryInput{Name: categories[1].Name, Color: categories[1].Color, Archived: true})
		require.NoError(t, err)
		_, err = items.CreateCeremony(ctx, first.ID, sam, input(archived.ID))
		assert.ErrorIs(t, err, thunderdome.ErrTimeCategoryArchived)

		open, err := items.CreateCeremony(ctx, first.ID, sam, input(categories[2].ID))
		require.NoError(t, err)
		_, err = items.UpdateTimeCategory(ctx, first.ID, categories[2].ID,
			thunderdome.TimeCategoryInput{Name: categories[2].Name, Color: categories[2].Color, Archived: true})
		require.NoError(t, err)

		renamed := input(categories[2].ID)
		renamed.Title = "Renamed"
		_, err = items.UpdateCeremony(ctx, first.ID, open.ID, renamed)
		assert.NoError(t, err, "keeping the category it has")
		_, err = items.UpdateCeremony(ctx, first.ID, open.ID, input(archived.ID))
		assert.ErrorIs(t, err, thunderdome.ErrTimeCategoryArchived, "moving to an archived one")
	})

	t.Run("a game linked to two projects is answered in each on its own", func(t *testing.T) {
		now := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
		id := insertID(t, d, `INSERT INTO thunderdome.poker (owner_id, name, created_date, end_time)
			VALUES ($1, 'Shared game', $2, $3) RETURNING id`, sam, now.Add(-3*time.Hour), now.Add(-2*time.Hour))
		insertID(t, d, `INSERT INTO thunderdome.poker_user (poker_id, user_id) VALUES ($1, $2) RETURNING user_id`, id, sam)
		for _, p := range []*thunderdome.Project{first, second} {
			insertID(t, d, `INSERT INTO thunderdome.project_poker (poker_id, project_id) VALUES ($1, $2) RETURNING poker_id`, id, p.ID)
		}

		require.NoError(t, items.DismissTimeSuggestion(ctx, first.ID, sam, thunderdome.TimeSourcePoker, id, now))

		other, err := items.ListTimeSuggestions(ctx, second.ID, sam, now)
		require.NoError(t, err)
		require.Len(t, other, 1, "still suggested in the other project")
		assert.NoError(t, items.DismissTimeSuggestion(ctx, second.ID, sam, thunderdome.TimeSourcePoker, id, now))
	})
}
