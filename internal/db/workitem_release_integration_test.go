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

func TestWorkItemReleases(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	input := func(title string, typeKey string, parentID string, points string) thunderdome.ItemInput {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, StoryPoints: points,
			ActorID: author,
		}
		require.NoError(t, in.Normalize())

		return in
	}
	create := func(in thunderdome.ItemInput) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	newRelease := func(name string, target string) *thunderdome.Release {
		release, err := items.CreateRelease(ctx, f.teamProject, author,
			thunderdome.ReleaseInput{Name: name, TargetDate: target})
		require.NoError(t, err)

		return release
	}
	releaseOf := func(item *thunderdome.Item) string {
		found, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		if found.ReleaseID == nil {
			return ""
		}

		return found.ReleaseName
	}
	set := func(releaseID string, children bool, list ...*thunderdome.Item) {
		ids := make([]string, 0, len(list))
		for _, item := range list {
			ids = append(ids, item.ID)
		}
		require.NoError(t, items.SetItemsRelease(ctx, f.teamProject, author, ids, releaseID, children, false))
	}
	progress := func(release *thunderdome.Release) thunderdome.ItemProgress {
		found, err := items.GetRelease(ctx, f.teamProject, release.ID)
		require.NoError(t, err)

		return found.Progress
	}
	move := func(item *thunderdome.Item, status string) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author,
			findLookup(lookups.Statuses, status).ID, "", ""))
	}
	latest := func(item *thunderdome.Item) *thunderdome.ItemHistoryEntry {
		entries, _, err := items.ListItemHistory(ctx, f.teamProject, item.ID, 1, 0)
		require.NoError(t, err)
		require.Len(t, entries, 1)

		return entries[0]
	}

	later := newRelease("Later", "")
	next := newRelease("Next", "2027-03-01")
	soon := newRelease("Soon", "2027-01-01")

	t.Run("names are unique in a project, releases belong to one", func(t *testing.T) {
		_, err := items.CreateRelease(ctx, f.teamProject, author, thunderdome.ReleaseInput{Name: "SOON"})
		assert.ErrorIs(t, err, thunderdome.ErrReleaseExists)
		_, err = items.UpdateRelease(ctx, f.teamProject, next.ID, thunderdome.ReleaseInput{Name: "soon"})
		assert.ErrorIs(t, err, thunderdome.ErrReleaseExists)
		other, err := items.CreateRelease(ctx, f.soloProject, author, thunderdome.ReleaseInput{Name: "Soon"})
		require.NoError(t, err)

		_, err = items.GetRelease(ctx, f.teamProject, other.ID)
		assert.ErrorIs(t, err, thunderdome.ErrReleaseNotFound)
		item := create(input("loose", "story", "", ""))
		assert.ErrorIs(t, items.SetItemsRelease(ctx, f.teamProject, author, []string{item.ID}, other.ID, false, false),
			thunderdome.ErrReleaseInvalid)
		in := input("loose", "story", "", "")
		in.ReleaseID = &other.ID
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, in)
		assert.ErrorIs(t, err, thunderdome.ErrReleaseInvalid)

		releases, err := items.ListReleases(ctx, f.teamProject)
		require.NoError(t, err)
		require.Len(t, releases, 3)
		assert.Equal(t, []string{"Soon", "Next", "Later"},
			[]string{releases[0].Name, releases[1].Name, releases[2].Name})
	})

	epic := create(input("epic", "epic", "", ""))
	story := create(input("story", "story", epic.ID, "3"))
	sub := create(input("sub", "sub-task", story.ID, "0.5"))
	elsewhere := create(input("elsewhere", "story", epic.ID, "XL"))
	set(later.ID, false, elsewhere)

	t.Run("takes the items under it, other than those in a release of their own", func(t *testing.T) {
		set(soon.ID, false, epic)
		assert.Equal(t, "", releaseOf(story))

		set(next.ID, true, epic)
		for _, item := range []*thunderdome.Item{epic, story, sub} {
			assert.Equal(t, "Next", releaseOf(item), item.Title)
		}
		assert.Equal(t, "Later", releaseOf(elsewhere))

		set(soon.ID, true, epic)
		assert.Equal(t, "Soon", releaseOf(sub))
		entry := latest(sub)
		assert.Equal(t, thunderdome.ItemHistoryRelease, entry.Field)
		assert.Equal(t, "Next", entry.From[0].Name)
		assert.Equal(t, "Soon", entry.To[0].Name)

		set("", true, epic)
		assert.Equal(t, "", releaseOf(sub))
		assert.Equal(t, "Later", releaseOf(elsewhere))
		set(soon.ID, true, epic)
	})

	t.Run("new sub-items start in their parent's release", func(t *testing.T) {
		child := create(input("child", "sub-task", story.ID, ""))
		assert.Equal(t, "Soon", releaseOf(child))

		in := input("apart", "sub-task", story.ID, "")
		in.ReleaseID = new("")
		assert.Equal(t, "", releaseOf(create(in)))
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, child.ID, author, true))
	})

	t.Run("saving without a release keeps it", func(t *testing.T) {
		_, err := items.UpdateItem(ctx, f.teamProject, story.ID, input("story", "story", epic.ID, "3"))
		require.NoError(t, err)
		assert.Equal(t, "Soon", releaseOf(story))

		in := input("story", "story", epic.ID, "3")
		in.ReleaseID = new("")
		_, err = items.UpdateItem(ctx, f.teamProject, story.ID, in)
		require.NoError(t, err)
		assert.Equal(t, "", releaseOf(story))
		set(soon.ID, false, story)
	})

	unknown := create(input("unknown", "story", "", "?"))
	finished := create(input("finished", "story", "", "5"))
	archived := create(input("archived", "story", "", "100"))
	set(soon.ID, false, unknown, finished, archived)
	move(finished, "done")
	move(story, "in-progress")
	require.NoError(t, items.ArchiveItem(ctx, f.teamProject, archived.ID, author))

	t.Run("counts active items and the points that are numbers", func(t *testing.T) {
		assert.Equal(t, thunderdome.ItemProgress{
			// epic, sub, unknown
			ToDo: 3, InProgress: 1, Done: 1,
			Points: 8.5, DonePoints: 5, Unestimated: 2,
		}, progress(soon))

		listed, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{ReleaseID: soon.ID}, 100, 0)
		require.NoError(t, err)
		assert.Equal(t, 5, count)
		assert.Equal(t, "Soon", listed[0].ReleaseName)
		_, count, err = items.ListItems(ctx, f.teamProject,
			thunderdome.ItemFilter{ReleaseID: thunderdome.ItemFilterNoRelease, Search: "loose"}, 100, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
	})

	t.Run("releasing moves what isn't finished", func(t *testing.T) {
		ship := func(unfinished string, target string) error {
			return items.ShipRelease(ctx, f.teamProject, soon.ID, author, unfinished, target, false)
		}
		assert.ErrorIs(t, ship(thunderdome.ReleaseUnfinishedMove, soon.ID), thunderdome.ErrReleaseInvalid)
		assert.ErrorIs(t, ship(thunderdome.ReleaseUnfinishedMove, ""), thunderdome.ErrReleaseInvalid)
		assert.ErrorIs(t, ship("drop", ""), thunderdome.ErrReleaseInvalid)

		require.NoError(t, ship(thunderdome.ReleaseUnfinishedMove, next.ID))
		for _, item := range []*thunderdome.Item{epic, story, sub, unknown} {
			assert.Equal(t, "Next", releaseOf(item), item.Title)
		}
		assert.Equal(t, "Soon", releaseOf(finished))
		assert.Equal(t, "Soon", releaseOf(archived), "archived items stay")
		assert.ErrorIs(t, ship(thunderdome.ReleaseUnfinishedKeep, ""), thunderdome.ErrReleaseReleased)

		found, err := items.GetRelease(ctx, f.teamProject, soon.ID)
		require.NoError(t, err)
		assert.NotNil(t, found.ReleasedAt)
		releases, err := items.ListReleases(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, "Soon", releases[len(releases)-1].Name, "released go last")
	})

	t.Run("only admins take items out of a released release", func(t *testing.T) {
		for _, target := range []string{"", next.ID} {
			assert.ErrorIs(t, items.SetItemsRelease(ctx, f.teamProject, author, []string{finished.ID}, target, false,
				false), thunderdome.ErrReleaseRemoveForbidden)
			// one that may move doesn't go without the other
			assert.ErrorIs(t, items.SetItemsRelease(ctx, f.teamProject, author, []string{unknown.ID, finished.ID},
				target, false, false), thunderdome.ErrReleaseRemoveForbidden)

			in := input("finished", "story", "", "5")
			in.ReleaseID = &target
			_, err := items.UpdateItem(ctx, f.teamProject, finished.ID, in)
			assert.ErrorIs(t, err, thunderdome.ErrReleaseRemoveForbidden)
			_, err = items.PatchItem(ctx, f.teamProject, finished.ID,
				thunderdome.ItemPatch{ReleaseID: &target, ActorID: author})
			assert.ErrorIs(t, err, thunderdome.ErrReleaseRemoveForbidden)
		}
		assert.Equal(t, "Soon", releaseOf(finished))

		// an admin may, either way
		_, err := items.PatchItem(ctx, f.teamProject, finished.ID,
			thunderdome.ItemPatch{ReleaseID: new(""), ActorID: author, ActorIsProjectAdmin: true})
		require.NoError(t, err)
		assert.Equal(t, "", releaseOf(finished))

		// puts it back for what follows
		reship := func() {
			require.NoError(t, items.ReopenRelease(ctx, f.teamProject, soon.ID))
			set(soon.ID, false, finished)
			require.NoError(t, items.ShipRelease(ctx, f.teamProject, soon.ID, author,
				thunderdome.ReleaseUnfinishedKeep, "", false))
		}
		reship()
		require.NoError(t, items.SetItemsRelease(ctx, f.teamProject, author, []string{finished.ID}, "", false, true))
		assert.Equal(t, "", releaseOf(finished))
		reship()
	})

	t.Run("a released release takes nothing new until reopened", func(t *testing.T) {
		assert.ErrorIs(t, items.SetItemsRelease(ctx, f.teamProject, author, []string{unknown.ID}, soon.ID, false, false),
			thunderdome.ErrReleaseReleased)
		assert.ErrorIs(t, items.ShipRelease(ctx, f.teamProject, next.ID, author,
			thunderdome.ReleaseUnfinishedMove, soon.ID, false), thunderdome.ErrReleaseReleased)

		// one already in it can still be saved
		in := input("finished", "story", "", "5")
		in.ReleaseID = &soon.ID
		_, err := items.UpdateItem(ctx, f.teamProject, finished.ID, in)
		require.NoError(t, err)

		// a new sub-item doesn't join it
		set(next.ID, false, epic)
		shipped := create(input("shipped parent", "story", "", ""))
		set(later.ID, false, shipped)
		require.NoError(t, items.ShipRelease(ctx, f.teamProject, later.ID, author,
			thunderdome.ReleaseUnfinishedKeep, "", false))
		assert.Equal(t, "Later", releaseOf(shipped))
		assert.Equal(t, "", releaseOf(create(input("after", "sub-task", shipped.ID, ""))))

		require.NoError(t, items.ReopenRelease(ctx, f.teamProject, soon.ID))
		set(soon.ID, false, unknown)
		assert.Equal(t, "Soon", releaseOf(unknown))
	})

	t.Run("removing the unfinished, then deleting, keeps the items", func(t *testing.T) {
		require.NoError(t, items.ShipRelease(ctx, f.teamProject, next.ID, author,
			thunderdome.ReleaseUnfinishedRemove, "", false))
		assert.Equal(t, "", releaseOf(story))

		require.NoError(t, items.DeleteRelease(ctx, f.teamProject, soon.ID, author))
		assert.Equal(t, "", releaseOf(finished))
		assert.Equal(t, "", releaseOf(archived))
		entry := latest(finished)
		assert.Equal(t, thunderdome.ItemHistoryRelease, entry.Field)
		assert.Equal(t, "Soon", entry.From[0].Name)
		assert.Empty(t, entry.To)
		assert.ErrorIs(t, items.DeleteRelease(ctx, f.teamProject, soon.ID, author), thunderdome.ErrReleaseNotFound)
	})
}
