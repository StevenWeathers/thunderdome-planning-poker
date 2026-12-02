package db_test

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// place is a made up place to keep files, which can be told to do something while a file is being kept
type place struct {
	name  string
	mu    sync.Mutex
	files map[string][]byte
	onPut func(key string)
}

func newPlace(name string) *place { return &place{name: name, files: map[string][]byte{}} }

func (p *place) Name() string { return p.name }

func (p *place) Put(_ context.Context, key string, _ string, data []byte) error {
	p.mu.Lock()
	p.files[key] = append([]byte(nil), data...)
	hook := p.onPut
	p.mu.Unlock()
	if hook != nil {
		hook(key)
	}

	return nil
}

func (p *place) Get(_ context.Context, key string, maxBytes int64) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	data, ok := p.files[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	if int64(len(data)) > maxBytes {
		return nil, storage.ErrTooLarge
	}

	return append([]byte(nil), data...), nil
}

func (p *place) Delete(_ context.Context, key string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.files, key)

	return nil
}

func (p *place) List(context.Context, string, func(string, time.Time) bool) error { return nil }

func (p *place) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.files)
}

type moving struct {
	d       *db.Service
	items   *workitem.Service
	games   *poker.Service
	project string
	game    string
	story   string
	author  string
	fs      *place
	s3      *place
	store   *storage.Store
	mover   *storage.Mover
}

func newMoving(t *testing.T) *moving {
	t.Helper()
	d := testDB(t)
	m := &moving{d: d, fs: newPlace(storage.Filesystem), s3: newPlace(storage.S3)}
	m.store = storage.NewWithBackends(storage.Filesystem, m.fs, m.s3)
	m.items = &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: m.store}
	m.games = &poker.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "key", HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: m.store}
	m.author = insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('moving') RETURNING id`)
	m.project = insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('MOV', 'Moving', $1) RETURNING id`, teamID)
	m.game = insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('Moving') RETURNING id`)
	require.NoError(t, m.games.AddImportedStories(context.Background(), m.game, m.author, []thunderdome.ImportedStory{{
		Name: "Story", Description: "<p>Words</p>", Source: thunderdome.ExternalRef{
			Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net", ExternalID: "1", ExternalKey: "ABC-1",
			URL: "https://a.atlassian.net/browse/ABC-1",
		},
	}}))
	m.story = m.games.GetStories(m.game, m.author)[0].ID
	m.mover = &storage.Mover{DB: d.DB, Store: m.store, Logger: d.Logger}

	return m
}

// kept makes an image kept in a place, which is the database when it is empty, by a service set up to keep there
func (m *moving) kept(t *testing.T, where string, data string) string {
	t.Helper()
	ctx := context.Background()
	var active *storage.Store
	if where != "" {
		active = storage.NewWithBackends(where, m.fs, m.s3)
	}
	items := &workitem.Service{DB: m.d.DB, Logger: m.d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: active}
	id, err := items.CreateImage(ctx, m.project, m.author, thunderdome.ProjectImage{ContentType: "image/png", Data: []byte(data)},
		thunderdome.ProjectImagesMaxTotalBytes)
	require.NoError(t, err)

	return id
}

func (m *moving) keptImported(t *testing.T, where string, source string, data string) string {
	t.Helper()
	var active *storage.Store
	if where != "" {
		active = storage.NewWithBackends(where, m.fs, m.s3)
	}
	games := &poker.Service{DB: m.d.DB, Logger: m.d.Logger, AESHashKey: "key", HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: active}
	id, err := games.StoreImportedImage(context.Background(), m.game, m.story, source,
		thunderdome.ProjectImage{ContentType: "image/png", Data: []byte(data)})
	require.NoError(t, err)

	return id
}

func (m *moving) where(t *testing.T, table string, id string) (string, bool, bool) {
	t.Helper()
	var storageName string
	var key sql.NullString
	var data []byte
	require.NoError(t, m.d.DB.QueryRow(
		`SELECT storage, storage_key, data FROM thunderdome.`+table+` WHERE id = $1`, id).Scan(&storageName, &key, &data))

	return storageName, key.Valid, data != nil
}

func TestMovingImagesOutOfTheDatabase(t *testing.T) {
	m := newMoving(t)
	ctx := context.Background()
	one := m.kept(t, "", "aaaa")
	two := m.kept(t, "", "bbbbbb")
	three := m.kept(t, "", "cc")
	story := m.keptImported(t, "", "https://a.atlassian.net/1.png", "dddddddd")
	already := m.kept(t, storage.Filesystem, "eeeeeeeeee")
	assert.Equal(t, 1, m.fs.count())

	t.Run("a dry run says what would be moved and moves nothing", func(t *testing.T) {
		report, err := m.mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem, DryRun: true})

		require.NoError(t, err)
		assert.Equal(t, storage.MoveReport{Moved: 4, Bytes: 4 + 6 + 2 + 8}, report)
		assert.Equal(t, 1, m.fs.count())
		place, _, hasData := m.where(t, "project_image", one)
		assert.Equal(t, "database", place)
		assert.True(t, hasData)
	})

	t.Run("a limit moves some and says it stopped", func(t *testing.T) {
		report, err := m.mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem, Limit: 2})

		require.NoError(t, err)
		assert.Equal(t, 2, report.Moved)
		assert.True(t, report.Stopped)
		assert.Equal(t, 3, m.fs.count())
	})

	t.Run("running it again carries on", func(t *testing.T) {
		report, err := m.mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem})

		require.NoError(t, err)
		assert.Equal(t, 2, report.Moved)
		assert.False(t, report.Stopped)
		assert.Zero(t, report.Failed)
		assert.Equal(t, 5, m.fs.count(), "one for each image, and no more")

		for table, ids := range map[string][]string{"project_image": {one, two, three, already}, "poker_imported_image": {story}} {
			for _, id := range ids {
				place, hasKey, hasData := m.where(t, table, id)
				assert.Equal(t, "filesystem", place, id)
				assert.True(t, hasKey, id)
				assert.False(t, hasData, "the bytes are out of the row")
			}
		}
		// each is read as it was, with the size it had
		got, err := m.items.GetImage(ctx, m.project, two)
		require.NoError(t, err)
		assert.Equal(t, "bbbbbb", string(got.Data))
		assert.Equal(t, "image/png", got.ContentType)
		imported, err := m.games.GetImportedImage(ctx, m.game, story)
		require.NoError(t, err)
		assert.Equal(t, "dddddddd", string(imported.Data))
	})

	t.Run("there is nothing left to move", func(t *testing.T) {
		report, err := m.mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem})

		require.NoError(t, err)
		assert.Equal(t, storage.MoveReport{}, report)
	})
}

func TestMovingImagesFromOnePlaceToAnother(t *testing.T) {
	m := newMoving(t)
	ctx := context.Background()
	inDatabase := m.kept(t, "", "database bytes")
	inBucket := m.kept(t, storage.S3, "bucket bytes")
	importedInBucket := m.keptImported(t, storage.S3, "https://a.atlassian.net/2.png", "imported bucket bytes")
	assert.Equal(t, 2, m.s3.count())

	report, err := m.mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem, From: storage.S3})

	require.NoError(t, err)
	assert.Equal(t, 2, report.Moved, "only those in the bucket")
	assert.Equal(t, 2, m.fs.count())
	assert.Zero(t, m.s3.count(), "what was kept there is removed once nothing points to it")
	place, _, _ := m.where(t, "project_image", inDatabase)
	assert.Equal(t, "database", place, "the one in the database is left as it was")
	got, err := m.items.GetImage(ctx, m.project, inBucket)
	require.NoError(t, err)
	assert.Equal(t, "bucket bytes", string(got.Data))
	imported, err := m.games.GetImportedImage(ctx, m.game, importedInBucket)
	require.NoError(t, err)
	assert.Equal(t, "imported bucket bytes", string(imported.Data))

	// and the other way, all that is elsewhere, which now includes the one that was left
	report, err = m.mover.Move(ctx, storage.MoveOptions{To: storage.S3})
	require.NoError(t, err)
	assert.Equal(t, 3, report.Moved)
	assert.Zero(t, m.fs.count())
	assert.Equal(t, 3, m.s3.count())
}

func TestMovingImagesLeavesWhatCanNotBeMovedAndGoesOn(t *testing.T) {
	m := newMoving(t)
	ctx := context.Background()
	good := m.kept(t, "", "good")
	lost := m.kept(t, storage.S3, "lost")
	stranded := m.kept(t, storage.S3, "stranded")
	// one whose bytes are gone, and one kept where this site isn't set up to read
	for key := range m.s3.files {
		var id string
		require.NoError(t, m.d.DB.QueryRow(`SELECT id FROM thunderdome.project_image WHERE storage_key = $1`, key).Scan(&id))
		if id == lost {
			require.NoError(t, m.s3.Delete(ctx, key))
		}
	}
	_, err := m.d.DB.Exec(`UPDATE thunderdome.project_image SET storage = 'elsewhere' WHERE id = $1`, stranded)
	require.NoError(t, err)

	report, err := m.mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem})

	require.NoError(t, err)
	assert.Equal(t, 1, report.Moved)
	assert.Equal(t, 2, report.Failed)
	place, _, _ := m.where(t, "project_image", good)
	assert.Equal(t, "filesystem", place)
	// the ones that failed are as they were
	place, hasKey, _ := m.where(t, "project_image", lost)
	assert.Equal(t, "s3", place)
	assert.True(t, hasKey)
	place, _, _ = m.where(t, "project_image", stranded)
	assert.Equal(t, "elsewhere", place)
	assert.Equal(t, 1, m.fs.count(), "nothing left behind for them")
}

func TestMovingAnImageThatChangesWhileItMoves(t *testing.T) {
	m := newMoving(t)
	ctx := context.Background()
	id := m.kept(t, "", "being moved")
	// deleted just as its bytes are kept in the new place, as when its project is deleted
	m.fs.onPut = func(string) {
		_, err := m.d.DB.Exec(`DELETE FROM thunderdome.project_image WHERE id = $1`, id)
		require.NoError(t, err)
	}

	report, err := m.mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem})

	require.NoError(t, err)
	assert.Zero(t, report.Moved)
	assert.Zero(t, report.Failed, "an image that is gone isn't a failure")
	assert.Zero(t, m.fs.count(), "its bytes aren't left in the new place")
}

func TestMovingImagesRefusesWhatMakesNoSense(t *testing.T) {
	m := newMoving(t)
	ctx := context.Background()
	onlyFiles := &storage.Mover{DB: m.d.DB, Store: storage.NewWithBackends(storage.Filesystem, m.fs), Logger: m.d.Logger}

	tests := []struct {
		name    string
		mover   *storage.Mover
		opts    storage.MoveOptions
		wantErr string
	}{
		{name: "into the database", mover: m.mover, opts: storage.MoveOptions{To: storage.Database}, wantErr: "filesystem or s3"},
		{name: "nowhere", mover: m.mover, opts: storage.MoveOptions{}, wantErr: "filesystem or s3"},
		{name: "somewhere that isn't a place", mover: m.mover, opts: storage.MoveOptions{To: "tape"}, wantErr: "filesystem or s3"},
		{name: "to a place that isn't set up", mover: onlyFiles, opts: storage.MoveOptions{To: storage.S3}, wantErr: "isn't set up"},
		{name: "from a place that isn't set up", mover: onlyFiles,
			opts: storage.MoveOptions{To: storage.Filesystem, From: storage.S3}, wantErr: "isn't set up"},
		{name: "to where it is", mover: m.mover, opts: storage.MoveOptions{To: storage.S3, From: storage.S3}, wantErr: "from one place to another"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.mover.Move(ctx, tt.opts)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestMovingImagesStopsWhenCancelled(t *testing.T) {
	m := newMoving(t)
	for i := 0; i < 5; i++ {
		m.kept(t, "", fmt.Sprintf("image %d", i))
	}
	ctx, cancel := context.WithCancel(context.Background())
	moved := 0
	m.mover.Progress = func(string, storage.MoveReport) {
		moved++
		if moved == 2 {
			cancel()
		}
	}

	report, err := m.mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem})

	require.NoError(t, err)
	assert.True(t, report.Stopped)
	assert.Equal(t, 2, report.Moved, "each is moved or not, none halfway")
	assert.Equal(t, 2, m.fs.count())
}
