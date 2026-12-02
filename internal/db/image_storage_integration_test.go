package db_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// filesIn counts the files kept in a directory, which is every image kept there
func filesIn(t *testing.T, dir string) int {
	t.Helper()
	count := 0
	require.NoError(t, filepath.WalkDir(dir, func(_ string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			count++
		}
		return err
	}))

	return count
}

func newFileStore(t *testing.T) (*storage.Store, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := storage.New(context.Background(),
		storage.Config{Backend: storage.Filesystem, Filesystem: storage.FilesystemConfig{Path: dir}}, nil)
	require.NoError(t, err)

	return store, dir
}

func TestProjectImagesKeptOutsideTheDatabase(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	inDatabase := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	inFiles := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	author := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('files') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FIL', 'Files', $1) RETURNING id`, teamID)
	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels of a file")}

	// one kept before files were
	before, err := inDatabase.CreateImage(ctx, projectID, author, thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("old")},
		thunderdome.ProjectImagesMaxTotalBytes)
	require.NoError(t, err)
	assert.Zero(t, filesIn(t, dir))

	id, err := inFiles.CreateImage(ctx, projectID, author, picture, thunderdome.ProjectImagesMaxTotalBytes)
	require.NoError(t, err)

	// the row says where the bytes are, and doesn't have them
	var place string
	var key sql.NullString
	var data []byte
	var size int
	require.NoError(t, d.DB.QueryRow(
		`SELECT storage, storage_key, data, size FROM thunderdome.project_image WHERE id = $1`, id).Scan(&place, &key, &data, &size))
	assert.Equal(t, "filesystem", place)
	assert.Regexp(t, `^project-images/[0-9a-f]{2}/[0-9a-f]{32}$`, key.String)
	assert.Nil(t, data)
	assert.Equal(t, len(picture.Data), size, "the size is still counted")
	assert.Equal(t, 1, filesIn(t, dir))
	onDisk, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(key.String)))
	require.NoError(t, err)
	assert.Equal(t, picture.Data, onDisk)

	got, err := inFiles.GetImage(ctx, projectID, id)
	require.NoError(t, err)
	assert.Equal(t, picture, *got)
	// one kept in the database is read all the same, so changing where new ones go breaks nothing
	old, err := inFiles.GetImage(ctx, projectID, before)
	require.NoError(t, err)
	assert.Equal(t, "old", string(old.Data))

	// the project's total counts both
	var total int
	require.NoError(t, d.DB.QueryRow(`SELECT SUM(size) FROM thunderdome.project_image WHERE project_id = $1`, projectID).Scan(&total))
	assert.Equal(t, len(picture.Data)+3, total)

	t.Run("an image over the project's limit leaves no file behind", func(t *testing.T) {
		_, err := inFiles.CreateImage(ctx, projectID, author, picture, int64(total))

		assert.ErrorIs(t, err, thunderdome.ErrImageQuotaReached)
		assert.Equal(t, 1, filesIn(t, dir))
	})

	t.Run("a site not set up for where an image is kept says so rather than that it is gone", func(t *testing.T) {
		_, err := inDatabase.GetImage(ctx, projectID, id)

		require.Error(t, err)
		assert.ErrorIs(t, err, storage.ErrUnavailable)
		assert.NotErrorIs(t, err, thunderdome.ErrImageNotFound)
	})

	t.Run("an image whose file is gone is not found", func(t *testing.T) {
		require.NoError(t, os.Remove(filepath.Join(dir, filepath.FromSlash(key.String))))

		_, err := inFiles.GetImage(ctx, projectID, id)

		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
	})

	t.Run("another project can't read it", func(t *testing.T) {
		other := insertID(t, d,
			`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('OTH', 'Other', $1) RETURNING id`, teamID)

		_, err := inFiles.GetImage(ctx, other, before)

		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
	})
}

func TestImportedStoryImagesKeptOutsideTheDatabase(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	games := &poker.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "key", HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	userID := insertUser(t, d)
	gameID := insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('Files') RETURNING id`)
	require.NoError(t, games.AddImportedStories(ctx, gameID, userID, []thunderdome.ImportedStory{{
		Name: "Story", Description: "<p>Words</p>", Source: thunderdome.ExternalRef{
			Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net", ExternalID: "1", ExternalKey: "ABC-1",
			URL: "https://a.atlassian.net/browse/ABC-1",
		},
	}}))
	stories := games.GetStories(gameID, userID)
	require.Len(t, stories, 1)
	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels of an imported file")}

	id, err := games.StoreImportedImage(ctx, gameID, stories[0].ID, "https://a.atlassian.net/s.png", picture)
	require.NoError(t, err)

	var place string
	var data []byte
	require.NoError(t, d.DB.QueryRow(
		`SELECT storage, data FROM thunderdome.poker_imported_image WHERE id = $1`, id).Scan(&place, &data))
	assert.Equal(t, "filesystem", place)
	assert.Nil(t, data)
	assert.Equal(t, 1, filesIn(t, dir))
	got, err := games.GetImportedImage(ctx, gameID, id)
	require.NoError(t, err)
	assert.Equal(t, picture, *got)

	// the same source again is the one kept, with no second file
	again, err := games.StoreImportedImage(ctx, gameID, stories[0].ID, "https://a.atlassian.net/s.png", picture)
	require.NoError(t, err)
	assert.Equal(t, id, again)
	assert.Equal(t, 1, filesIn(t, dir))

	// a game's own limit, with no file left behind
	var key string
	require.NoError(t, d.DB.QueryRow(`SELECT storage_key FROM thunderdome.poker_imported_image WHERE id = $1`, id).Scan(&key))
	_, err = games.StoreImportedImage(ctx, gameID, stories[0].ID, "https://a.atlassian.net/big.png", thunderdome.ProjectImage{
		ContentType: "image/png", Data: make([]byte, thunderdome.StoryImagesMaxGameBytes),
	})
	assert.ErrorIs(t, err, thunderdome.ErrImageQuotaReached)
	assert.Equal(t, 1, filesIn(t, dir))

	// another game can't read it
	otherGame := insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('Other') RETURNING id`)
	_, err = games.GetImportedImage(ctx, otherGame, id)
	assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
}

func TestSweepingFilesThatNothingPointsTo(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	author := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('sweep') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SWP', 'Sweep', $1) RETURNING id`, teamID)
	backend := store.ActiveBackend()
	sweeper := &storage.Sweeper{DB: d.DB, Store: store, Logger: d.Logger, Grace: time.Hour}

	upload := func() (id string, key string) {
		id, err := items.CreateImage(ctx, projectID, author, thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("x")},
			thunderdome.ProjectImagesMaxTotalBytes)
		require.NoError(t, err)
		require.NoError(t, d.DB.QueryRow(`SELECT storage_key FROM thunderdome.project_image WHERE id = $1`, id).Scan(&key))

		return id, key
	}
	// as old as a file has to be to be removed
	age := func(key string) {
		old := time.Now().Add(-3 * time.Hour)
		require.NoError(t, os.Chtimes(filepath.Join(dir, filepath.FromSlash(key)), old, old))
	}
	exists := func(key string) bool {
		_, err := backend.Get(ctx, key, 10)
		return err == nil
	}
	orphan := func(name string, old bool) string {
		key, err := storage.NewKey(name)
		require.NoError(t, err)
		require.NoError(t, backend.Put(ctx, key, "image/png", []byte("x")))
		if old {
			age(key)
		}

		return key
	}

	_, kept := upload()
	age(kept)
	deletedID, deleted := upload()
	age(deleted)
	// what rows being deleted, as with a project, leaves behind
	_, err := d.DB.Exec(`DELETE FROM thunderdome.project_image WHERE id = $1`, deletedID)
	require.NoError(t, err)
	crashed := orphan(storage.KindProjectImage, true)
	fresh := orphan(storage.KindProjectImage, false)
	// not the app's, in a bucket that is shared
	require.NoError(t, backend.Put(ctx, "other-site/aa/bbbb", "text/plain", []byte("x")))
	age("other-site/aa/bbbb")

	removed, err := sweeper.Sweep(ctx)

	require.NoError(t, err)
	assert.Equal(t, 2, removed)
	assert.True(t, exists(kept), "one a row points to")
	assert.False(t, exists(deleted), "its row is gone")
	assert.False(t, exists(crashed), "it never had a row")
	assert.True(t, exists(fresh), "a file this new may be waiting for its row")
	assert.True(t, exists("other-site/aa/bbbb"), "what the app didn't make is left alone")

	t.Run("sweeping again finds nothing", func(t *testing.T) {
		removed, err := sweeper.Sweep(ctx)

		require.NoError(t, err)
		assert.Zero(t, removed)
	})

	t.Run("only one instance sweeps at a time", func(t *testing.T) {
		stale := orphan(storage.KindProjectImage, true)
		held, err := d.DB.Conn(ctx)
		require.NoError(t, err)
		defer func() { _ = held.Close() }()
		// the lock of the sweep, which another instance has
		var locked bool
		require.NoError(t, held.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(7311452)`).Scan(&locked))
		require.True(t, locked)

		removed, err := sweeper.Sweep(ctx)

		require.NoError(t, err)
		assert.Zero(t, removed)
		assert.True(t, exists(stale))
		_, err = held.ExecContext(ctx, `SELECT pg_advisory_unlock(7311452)`)
		require.NoError(t, err)

		removed, err = sweeper.Sweep(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, removed)
		assert.False(t, exists(stale))
	})

	t.Run("refuses to remove most of what is kept, which isn't this site's", func(t *testing.T) {
		var strangers []string
		for i := 0; i < 120; i++ {
			strangers = append(strangers, orphan(storage.KindProjectImage, true))
		}

		removed, err := sweeper.Sweep(ctx)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "files of another site")
		assert.Zero(t, removed)
		for _, key := range strangers {
			require.True(t, exists(key), fmt.Sprint(key))
		}
		assert.True(t, exists(kept))
	})
}
