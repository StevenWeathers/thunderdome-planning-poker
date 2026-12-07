package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardImport checks that CSV rows are added to a storyboard without changing what is on it.
func TestStoryboardImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	owner := insertUser(t, d)
	named := insert(`INSERT INTO thunderdome.users (name, type) VALUES ('Imp Orted', 'REGISTERED') RETURNING id`)

	newBoard := func(t *testing.T) string {
		t.Helper()
		id := insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'import') RETURNING id`, owner)
		_, err := d.DB.ExecContext(ctx, `INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2)`, id, named)
		require.NoError(t, err)

		return id
	}
	stories := func(id string) map[string]*thunderdome.StoryboardStory {
		out := map[string]*thunderdome.StoryboardStory{}
		for _, g := range svc.GetStoryboardGoals(id) {
			for _, c := range g.Columns {
				for _, s := range c.Stories {
					out[s.Name] = s
				}
			}
		}

		return out
	}
	row := func(goal, column, story string) thunderdome.StoryboardImportRow {
		return thunderdome.StoryboardImportRow{Goal: goal, Column: column, Story: story}
	}

	t.Run("rows make the goals and columns they name and add their stories in order", func(t *testing.T) {
		id := newBoard(t)

		res, err := svc.ImportStoryboardRows(ctx, id, owner, []thunderdome.StoryboardImportRow{
			row("Sign up", "Start", "One"), row("sign up", " start ", "Two"), row("Sign up", "Finish", "Three"),
			row("Pay", "Start", "Four"),
		}, false)

		require.NoError(t, err)
		assert.True(t, res.Applied)
		assert.Equal(t, 2, res.Goals)
		assert.Equal(t, 3, res.Columns)
		assert.Equal(t, 4, res.Stories)
		goals := svc.GetStoryboardGoals(id)
		require.Len(t, goals, 2)
		assert.Equal(t, "Sign up", goals[0].Name)
		require.Len(t, goals[0].Columns, 2)
		assert.Equal(t, []string{"One", "Two"}, []string{goals[0].Columns[0].Stories[0].Name, goals[0].Columns[0].Stories[1].Name})
	})

	t.Run("a second import appends and leaves what is there", func(t *testing.T) {
		id := newBoard(t)
		_, err := svc.ImportStoryboardRows(ctx, id, owner, []thunderdome.StoryboardImportRow{row("G", "C", "First")}, false)
		require.NoError(t, err)

		res, err := svc.ImportStoryboardRows(ctx, id, owner, []thunderdome.StoryboardImportRow{row("g", "c", "Second")}, false)

		require.NoError(t, err)
		assert.Equal(t, 0, res.Goals)
		assert.Equal(t, 0, res.Columns)
		goals := svc.GetStoryboardGoals(id)
		require.Len(t, goals, 1)
		require.Len(t, goals[0].Columns[0].Stories, 2)
		assert.Equal(t, "First", goals[0].Columns[0].Stories[0].Name)
		assert.Equal(t, "Second", goals[0].Columns[0].Stories[1].Name)
	})

	t.Run("a story keeps its points, status, color, link, due date, release, assignee, labels and criteria", func(t *testing.T) {
		id := newBoard(t)
		release := insert(`INSERT INTO thunderdome.storyboard_release (storyboard_id, name, display_order) VALUES ($1, 'MVP', 'a0') RETURNING id`, id)
		full := row("G", "C", "Full")
		full.Points, full.Closed, full.Color, full.Link = "5", true, "Blue", "https://example.com/x"
		full.Release, full.Assignee, full.Due = "mvp", "imp orted", "2027-03-04"
		full.Labels = []string{"UI", "ui", "API"}
		full.Criteria = []thunderdome.StoryboardImportCriterion{{Text: "works", Done: true}, {Text: "is fast"}}

		res, err := svc.ImportStoryboardRows(ctx, id, owner, []thunderdome.StoryboardImportRow{full}, false)

		require.NoError(t, err)
		assert.Empty(t, res.Warnings)
		assert.Equal(t, 2, res.Labels)
		s := stories(id)["Full"]
		require.NotNil(t, s)
		assert.Equal(t, "5", s.Points)
		assert.Equal(t, "done", s.Status)
		assert.True(t, s.Closed)
		assert.Equal(t, "blue", s.Color)
		assert.Equal(t, "https://example.com/x", s.Link)
		require.NotNil(t, s.DueDate)
		assert.Equal(t, "2027-03-04", *s.DueDate)
		require.NotNil(t, s.ReleaseID)
		assert.Equal(t, release, *s.ReleaseID)
		require.NotNil(t, s.AssigneeID)
		assert.Equal(t, named, *s.AssigneeID)
		assert.Len(t, s.LabelIDs, 2)
		require.Len(t, s.Criteria, 2)
		assert.True(t, s.Criteria[0].Done)
	})

	t.Run("values that can't be used are left out with a warning", func(t *testing.T) {
		id := newBoard(t)
		bad := row("G", "C", "Bad")
		bad.Points, bad.Color, bad.Link = "123456789", "chartreuse", "javascript:alert(1)"
		bad.Release, bad.Assignee, bad.Due = "Nope", "Nobody", "soon"

		res, err := svc.ImportStoryboardRows(ctx, id, owner, []thunderdome.StoryboardImportRow{bad}, false)

		require.NoError(t, err)
		assert.True(t, res.Applied)
		codes := []string{}
		for _, w := range res.Warnings {
			assert.Equal(t, 1, w.Row)
			codes = append(codes, w.Code)
		}
		assert.ElementsMatch(t, []string{
			thunderdome.StoryboardImportPointsDropped, thunderdome.StoryboardImportColorUnknown,
			thunderdome.StoryboardImportLinkInvalid, thunderdome.StoryboardImportReleaseUnknown,
			thunderdome.StoryboardImportAssigneeUnknown, thunderdome.StoryboardImportDueInvalid,
		}, codes)
		s := stories(id)["Bad"]
		require.NotNil(t, s)
		assert.Empty(t, s.Points)
		assert.Empty(t, s.Link)
		assert.Nil(t, s.ReleaseID)
		assert.Nil(t, s.AssigneeID)
	})

	t.Run("a row without names stops everything, and a dry run adds nothing", func(t *testing.T) {
		id := newBoard(t)

		res, err := svc.ImportStoryboardRows(ctx, id, owner, []thunderdome.StoryboardImportRow{
			row("G", "C", "Fine"), row("G", "", "No column"), row("G", "C", strings.Repeat("x", 300)),
		}, false)

		require.NoError(t, err)
		assert.False(t, res.Applied)
		require.Len(t, res.Errors, 2)
		assert.Equal(t, 2, res.Errors[0].Row)
		assert.Equal(t, thunderdome.StoryboardImportNameRequired, res.Errors[0].Code)
		assert.Equal(t, thunderdome.StoryboardImportNameTooLong, res.Errors[1].Code)
		assert.Empty(t, svc.GetStoryboardGoals(id))

		dry, err := svc.ImportStoryboardRows(ctx, id, owner, []thunderdome.StoryboardImportRow{row("G", "C", "Fine")}, true)
		require.NoError(t, err)
		assert.False(t, dry.Applied)
		assert.Equal(t, 1, dry.Stories)
		assert.Equal(t, 1, dry.Goals)
		assert.Empty(t, svc.GetStoryboardGoals(id))
	})

	t.Run("no rows, or too many, are refused", func(t *testing.T) {
		id := newBoard(t)

		_, err := svc.ImportStoryboardRows(ctx, id, owner, nil, false)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardImportInvalid)
		_, err = svc.ImportStoryboardRows(ctx, id, owner, make([]thunderdome.StoryboardImportRow, thunderdome.StoryboardImportMaxRows+1), false)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardImportInvalid)
	})
}
