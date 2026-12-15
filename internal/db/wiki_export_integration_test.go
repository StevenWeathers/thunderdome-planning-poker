package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiExportFiles(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, _ := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	mine := thunderdome.WikiScope{ProjectID: f.teamProject}
	theirs := thunderdome.WikiScope{TeamID: f.team}
	mineWiki, err := svc.EnsureWiki(ctx, mine)
	require.NoError(t, err)
	theirsWiki, err := svc.EnsureWiki(ctx, theirs)
	require.NoError(t, err)
	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
	image, err := svc.CreateImage(ctx, mine, mineWiki, author, picture, 1000)
	require.NoError(t, err)
	file, err := svc.CreateAttachment(ctx, mine, mineWiki, author,
		thunderdome.ItemAttachmentFile{Name: "plan.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.7")}, 1000)
	require.NoError(t, err)
	foreign, err := svc.CreateImage(ctx, theirs, theirsWiki, author, picture, 1000)
	require.NoError(t, err)

	t.Run("says what each is, and leaves out those of another wiki and those that aren't there", func(t *testing.T) {
		found, err := svc.ExportFiles(ctx, mineWiki, []string{image, file, foreign, "99999999-9999-4999-8999-999999999999"})
		require.NoError(t, err)

		require.Len(t, found, 2)
		byID := map[string]*thunderdome.WikiExportFile{found[0].ID: found[0], found[1].ID: found[1]}
		assert.Equal(t, &thunderdome.WikiExportFile{ID: image, Image: true, ContentType: "image/png", Size: 6}, byID[image])
		assert.Equal(t, &thunderdome.WikiExportFile{ID: file, Name: "plan.pdf", ContentType: "application/pdf", Size: 8}, byID[file])
	})

	t.Run("none asked for is none found", func(t *testing.T) {
		found, err := svc.ExportFiles(ctx, mineWiki, nil)
		require.NoError(t, err)
		assert.Empty(t, found)
	})
}
