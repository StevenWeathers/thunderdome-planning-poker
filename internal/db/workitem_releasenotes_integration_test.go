package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestReleaseNotes(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	release, err := items.CreateRelease(ctx, f.teamProject, author, thunderdome.ReleaseInput{Name: "1.0"})
	require.NoError(t, err)

	t.Run("a release without notes offers its name as the title", func(t *testing.T) {
		notes, err := items.GetReleaseNotes(ctx, f.teamProject, release.ID)
		require.NoError(t, err)
		assert.Equal(t, "1.0", notes.Title)
		assert.Empty(t, notes.Body)
		assert.Zero(t, notes.Version)
		assert.Nil(t, notes.PublishedAt)
	})

	t.Run("saving sanitizes and counts versions, and a stale save is refused", func(t *testing.T) {
		save := func(title string, body string, version int) (*thunderdome.ReleaseNotes, error) {
			return items.SaveReleaseNotes(ctx, f.teamProject, release.ID, author,
				thunderdome.ReleaseNotesInput{Title: title, Body: body, Version: version})
		}
		notes, err := save("First", `<h2>New</h2><script>alert(1)</script>`, 0)
		require.NoError(t, err)
		assert.Equal(t, "<h2>New</h2>", notes.Body)
		assert.Equal(t, 1, notes.Version)

		_, err = save("Other", "", 0)
		assert.ErrorIs(t, err, thunderdome.ErrReleaseNotesChanged)

		notes, err = save("Second", "<p>b</p>", 1)
		require.NoError(t, err)
		assert.Equal(t, 2, notes.Version)

		_, err = save("Third", "", 1)
		assert.ErrorIs(t, err, thunderdome.ErrReleaseNotesChanged)

		found, err := items.GetReleaseNotes(ctx, f.teamProject, release.ID)
		require.NoError(t, err)
		assert.Equal(t, "Second", found.Title)
		assert.Equal(t, "<p>b</p>", found.Body)
	})

	t.Run("notes belong to the project of their release", func(t *testing.T) {
		_, err := items.GetReleaseNotes(ctx, f.soloProject, release.ID)
		assert.ErrorIs(t, err, thunderdome.ErrReleaseNotFound)
		_, err = items.SaveReleaseNotes(ctx, f.soloProject, release.ID, author,
			thunderdome.ReleaseNotesInput{Title: "x", Version: 0})
		assert.ErrorIs(t, err, thunderdome.ErrReleaseNotFound)
	})

	t.Run("lists the delivered items to start from, by type", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		next, err := items.CreateRelease(ctx, f.teamProject, author, thunderdome.ReleaseInput{Name: "2.0"})
		require.NoError(t, err)

		create := func(title string, typeKey string, status string, parentID string) *thunderdome.Item {
			in := thunderdome.ItemInput{
				Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, ActorID: author,
				ReleaseID: &next.ID,
			}
			require.NoError(t, in.Normalize())
			item, err := items.CreateItem(ctx, f.teamProject, author, in)
			require.NoError(t, err)
			if status != "" {
				require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author,
					findLookup(lookups.Statuses, status).ID, "", ""))
			}

			return item
		}
		story := create("Dark mode", "story", "done", "")
		create("Half done", "story", "in-progress", "")
		create("Crash on save", "bug", "done", "")
		create("A sub-task", "sub-task", "done", story.ID)
		create("An incident", "incident", "done", "")
		create("A requirement", "requirement", "done", "")
		create("Dropped", "story", "canceled", "")
		archived := create("Archived", "story", "done", "")
		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, archived.ID, author))

		groups, err := items.ListReleaseNotesItems(ctx, f.teamProject, next.ID)
		require.NoError(t, err)
		titles := map[string][]string{}
		for _, group := range groups {
			titles[group.TypeName] = group.Titles
		}
		assert.Equal(t, map[string][]string{
			findLookup(lookups.Types, "story").Name: {"Dark mode"},
			findLookup(lookups.Types, "bug").Name:   {"Crash on save"},
		}, titles)
	})

	t.Run("deleting the release deletes its notes", func(t *testing.T) {
		require.NoError(t, items.DeleteRelease(ctx, f.teamProject, release.ID, author))
		var count int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_release_notes WHERE release_id = $1`, release.ID).Scan(&count))
		assert.Zero(t, count)
	})

	t.Run("an image in the notes survives the cleanup", func(t *testing.T) {
		kept, err := items.CreateRelease(ctx, f.teamProject, author, thunderdome.ReleaseInput{Name: "3.0"})
		require.NoError(t, err)
		upload := func() string {
			id, err := items.CreateImage(ctx, f.teamProject, author,
				thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("png")}, 1<<20)
			require.NoError(t, err)

			return id
		}
		used, unused := upload(), upload()
		_, err = items.SaveReleaseNotes(ctx, f.teamProject, kept.ID, author, thunderdome.ReleaseNotesInput{
			Title: "Images", Body: `<img src="/api/projects/` + f.teamProject + `/images/` + used + `">`,
		})
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_image SET created_at = NOW() - INTERVAL '2 days'`)
		require.NoError(t, err)

		upload()

		_, err = items.GetImage(ctx, f.teamProject, used)
		assert.NoError(t, err)
		_, err = items.GetImage(ctx, f.teamProject, unused)
		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
	})
}
