package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectImages(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	upload := func(projectID string) string {
		id, err := items.CreateImage(ctx, projectID, author,
			thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")},
			thunderdome.ProjectImagesMaxTotalBytes)
		require.NoError(t, err)

		return id
	}
	exists := func(projectID string, id string) bool {
		_, err := items.GetImage(ctx, projectID, id)
		if err != nil {
			require.ErrorIs(t, err, thunderdome.ErrImageNotFound)
		}

		return err == nil
	}
	age := func() { exec(`UPDATE thunderdome.project_image SET created_at = NOW() - INTERVAL '2 days'`) }

	used := upload(f.teamProject)
	image, err := items.GetImage(ctx, f.teamProject, used)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}, *image)
	assert.False(t, exists(f.soloProject, used), "an image is reached only through its project")

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	input := thunderdome.ItemInput{
		Title: "with image", TypeID: findLookup(lookups.Types, "task").ID,
		Description: `<p><img src="/api/projects/` + f.teamProject + `/images/` + used + `" alt="a"></p>`,
	}
	item, err := items.CreateItem(ctx, f.teamProject, author, input)
	require.NoError(t, err)
	assert.Contains(t, item.Description, used)

	t.Run("unused images are removed after a day", func(t *testing.T) {
		abandoned := upload(f.teamProject)
		_, err := items.UpdateItem(ctx, f.teamProject, item.ID, input)
		require.NoError(t, err)
		assert.True(t, exists(f.teamProject, abandoned), "a new upload may not be saved yet")

		age()
		fresh := upload(f.teamProject)
		assert.False(t, exists(f.teamProject, abandoned))
		assert.True(t, exists(f.teamProject, used))
		assert.True(t, exists(f.teamProject, fresh))
	})

	t.Run("removing it from the item, or the item, releases it", func(t *testing.T) {
		age()
		without := input
		without.Description = ""
		_, err := items.UpdateItem(ctx, f.teamProject, item.ID, without)
		require.NoError(t, err)
		assert.False(t, exists(f.teamProject, used))

		next := upload(f.teamProject)
		input.Description = `<img src="/api/projects/x/images/` + next + `">`
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, input)
		require.NoError(t, err)
		age()
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, item.ID, author, false))
		assert.False(t, exists(f.teamProject, next))
	})

	t.Run("a project's images have a total size", func(t *testing.T) {
		exec(`INSERT INTO thunderdome.project_image (project_id, content_type, size, data)
			VALUES ($1, 'image/png', $2, '')`, f.soloProject, thunderdome.ProjectImagesMaxTotalBytes-3)
		image := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("1234")}
		_, err := items.CreateImage(ctx, f.soloProject, author, image, thunderdome.ProjectImagesMaxTotalBytes)
		assert.ErrorIs(t, err, thunderdome.ErrImageQuotaReached)
		_, err = items.CreateImage(ctx, f.soloProject, author, image, thunderdome.ProjectImagesMaxTotalBytes+1)
		assert.NoError(t, err, "the limit is the caller's")
	})

	t.Run("images go with their project", func(t *testing.T) {
		upload(f.orgProject)
		require.NoError(t, projects.DeleteProject(ctx, f.orgProject))
		var count int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_image WHERE project_id = $1`, f.orgProject).Scan(&count))
		assert.Zero(t, count)
	})
}
