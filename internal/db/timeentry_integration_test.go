package db_test

import (
	"context"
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
