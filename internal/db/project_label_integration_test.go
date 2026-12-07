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

func TestProjectLabels(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, author)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(title string, labels ...string) *thunderdome.Item {
		input := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, "story").ID, Labels: labels, ActorID: author,
		}
		require.NoError(t, input.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, input)
		require.NoError(t, err)

		return item
	}
	labelsOf := func(item *thunderdome.Item) []string {
		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)

		return got.Labels
	}
	find := func(name string) *thunderdome.ProjectLabel {
		list, err := items.ListProjectLabels(ctx, f.teamProject)
		require.NoError(t, err)
		for _, label := range list {
			if label.Name == name {
				return label
			}
		}

		return nil
	}

	one := create("one", "bug", "ui")
	two := create("two", "Bug", "Defect")
	three := create("three", "defect")

	t.Run("labels typed on items become managed ones", func(t *testing.T) {
		list, err := items.ListProjectLabels(ctx, f.teamProject)
		require.NoError(t, err)
		names := make([]string, 0, len(list))
		for _, label := range list {
			names = append(names, label.Name)
			assert.Equal(t, thunderdome.ProjectLabelDefaultColor, label.Color)
		}
		assert.Equal(t, []string{"bug", "Defect", "ui"}, names)
		assert.Equal(t, 2, find("bug").ItemCount)
		assert.Equal(t, 2, find("Defect").ItemCount)
		assert.Equal(t, []string{"bug", "Defect"}, labelsOf(two), "written as the managed label is")

		other, err := items.ListProjectLabels(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Empty(t, other)
	})

	t.Run("a label is added with a color and not twice", func(t *testing.T) {
		made, err := items.CreateProjectLabel(ctx, f.teamProject, thunderdome.ProjectLabelInput{Name: " Spike ", Color: "red"})
		require.NoError(t, err)
		assert.Equal(t, "Spike", made.Name)
		assert.Equal(t, "red", made.Color)

		_, err = items.CreateProjectLabel(ctx, f.teamProject, thunderdome.ProjectLabelInput{Name: "SPIKE"})
		assert.ErrorIs(t, err, thunderdome.ErrProjectLabelExists)
		_, err = items.CreateProjectLabel(ctx, f.teamProject, thunderdome.ProjectLabelInput{Name: "x", Color: "brown"})
		assert.ErrorIs(t, err, thunderdome.ErrProjectLabelInvalid)
		_, err = items.CreateProjectLabel(ctx, f.teamProject, thunderdome.ProjectLabelInput{Name: " "})
		assert.ErrorIs(t, err, thunderdome.ErrProjectLabelInvalid)
	})

	t.Run("renaming gives the items the new name and records it", func(t *testing.T) {
		_, before, err := items.ListItemHistory(ctx, f.teamProject, one.ID, 100, 0)
		require.NoError(t, err)

		label := find("ui")
		renamed, err := items.UpdateProjectLabel(ctx, f.teamProject, label.ID, author,
			thunderdome.ProjectLabelInput{Name: "frontend", Color: "blue"})
		require.NoError(t, err)
		assert.Equal(t, "frontend", renamed.Name)
		assert.Equal(t, "blue", renamed.Color)
		assert.Equal(t, 1, renamed.ItemCount)
		assert.Equal(t, []string{"bug", "frontend"}, labelsOf(one))

		_, after, err := items.ListItemHistory(ctx, f.teamProject, one.ID, 100, 0)
		require.NoError(t, err)
		assert.Equal(t, before+1, after)

		recolored, err := items.UpdateProjectLabel(ctx, f.teamProject, label.ID, author,
			thunderdome.ProjectLabelInput{Name: "frontend", Color: "green"})
		require.NoError(t, err)
		assert.Equal(t, "green", recolored.Color)
		_, unchanged, err := items.ListItemHistory(ctx, f.teamProject, one.ID, 100, 0)
		require.NoError(t, err)
		assert.Equal(t, after, unchanged, "a color is not a change to the items")

		_, err = items.UpdateProjectLabel(ctx, f.teamProject, label.ID, author, thunderdome.ProjectLabelInput{Name: "BUG"})
		assert.ErrorIs(t, err, thunderdome.ErrProjectLabelExists)
		_, err = items.UpdateProjectLabel(ctx, f.soloProject, label.ID, author, thunderdome.ProjectLabelInput{Name: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrProjectLabelNotFound, "another project's label")
	})

	t.Run("merging keeps the target once on each item", func(t *testing.T) {
		bug, defect := find("bug"), find("Defect")
		merged, err := items.MergeProjectLabels(ctx, f.teamProject, bug.ID, []string{defect.ID}, author)
		require.NoError(t, err)
		assert.Equal(t, "bug", merged.Name)
		assert.Equal(t, 3, merged.ItemCount)
		assert.Equal(t, []string{"bug", "frontend"}, labelsOf(one))
		assert.Equal(t, []string{"bug"}, labelsOf(two), "had both, keeps one")
		assert.Equal(t, []string{"bug"}, labelsOf(three))
		assert.Nil(t, find("Defect"))

		_, err = items.MergeProjectLabels(ctx, f.teamProject, bug.ID, []string{bug.ID}, author)
		assert.ErrorIs(t, err, thunderdome.ErrProjectLabelInvalid)
		_, err = items.MergeProjectLabels(ctx, f.teamProject, bug.ID, nil, author)
		assert.ErrorIs(t, err, thunderdome.ErrProjectLabelInvalid)
		_, err = items.MergeProjectLabels(ctx, f.teamProject, bug.ID, []string{defect.ID}, author)
		assert.ErrorIs(t, err, thunderdome.ErrProjectLabelNotFound, "already merged")
	})

	t.Run("deleting takes the label off the items", func(t *testing.T) {
		require.NoError(t, items.DeleteProjectLabel(ctx, f.teamProject, find("frontend").ID, author))
		assert.Equal(t, []string{"bug"}, labelsOf(one))
		assert.Nil(t, find("frontend"))
		assert.ErrorIs(t, items.DeleteProjectLabel(ctx, f.teamProject, "00000000-0000-0000-0000-000000000000", author),
			thunderdome.ErrProjectLabelNotFound)
	})

	t.Run("archived items follow along", func(t *testing.T) {
		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, three.ID, author))
		_, err := items.UpdateProjectLabel(ctx, f.teamProject, find("bug").ID, author,
			thunderdome.ProjectLabelInput{Name: "defect"})
		require.NoError(t, err)
		assert.Equal(t, []string{"defect"}, labelsOf(three))
	})
}
