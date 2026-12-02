package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeysMadeHereAreValidAndSpreadOut(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		key, err := NewKey(KindProjectImage)
		require.NoError(t, err)
		assert.True(t, validKey(key), key)
		assert.True(t, madeHere.MatchString(key), key)
		assert.Regexp(t, `^project-images/[0-9a-f]{2}/[0-9a-f]{32}$`, key)
		assert.False(t, seen[key], "no two alike")
		seen[key] = true
	}
}

func TestOnlyKeysThatCanNotLeaveADirectoryAreValid(t *testing.T) {
	tests := map[string]bool{
		"project-images/ab/0123456789abcdef0123456789abcdef": true,
		"a": true, "a/b-c_d/E9": true,
		"":                           false,
		"/a":                         false,
		"a/":                         false,
		"a//b":                       false,
		"../a":                       false,
		"a/../b":                     false,
		"a/./b":                      false,
		`a\b`:                        false,
		"a b":                        false,
		"a%2e%2e/b":                  false,
		"a?b":                        false,
		"a:b":                        false,
		"é":                          false,
		strings.Repeat("a", 201):     false,
		strings.Repeat("a", 200):     true,
		"C:/windows":                 false,
		"a\x00b":                     false,
		"project-images/ab/..hidden": false,
	}
	for key, valid := range tests {
		assert.Equal(t, valid, validKey(key), "%q", key)
	}
}

func TestFilesystemKeepsAndRemovesFiles(t *testing.T) {
	backend, err := NewFilesystem(FilesystemConfig{Path: t.TempDir()})
	require.NoError(t, err)
	ctx := context.Background()
	key := "project-images/ab/0123456789abcdef0123456789abcdef"

	_, err = backend.Get(ctx, key, 100)
	assert.ErrorIs(t, err, ErrNotFound)

	require.NoError(t, backend.Put(ctx, key, "image/png", []byte("pixels")))
	got, err := backend.Get(ctx, key, 100)
	require.NoError(t, err)
	assert.Equal(t, "pixels", string(got))

	// replacing it, with nothing half written left over
	require.NoError(t, backend.Put(ctx, key, "image/png", []byte("replaced")))
	got, err = backend.Get(ctx, key, 100)
	require.NoError(t, err)
	assert.Equal(t, "replaced", string(got))
	entries, err := os.ReadDir(filepath.Dir(filepath.Join(backend.(*filesystem).root, filepath.FromSlash(key))))
	require.NoError(t, err)
	assert.Len(t, entries, 1)

	_, err = backend.Get(ctx, key, 3)
	assert.ErrorIs(t, err, ErrTooLarge)

	require.NoError(t, backend.Delete(ctx, key))
	_, err = backend.Get(ctx, key, 100)
	assert.ErrorIs(t, err, ErrNotFound)
	require.NoError(t, backend.Delete(ctx, key), "removing it again is fine")
}

func TestFilesystemRefusesKeysThatLeaveItsDirectory(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "files")
	backend, err := NewFilesystem(FilesystemConfig{Path: root})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(parent, "secret.txt"), []byte("secret"), 0o600))
	ctx := context.Background()

	for _, key := range []string{"../secret.txt", "a/../../secret.txt", "/etc/passwd", `..\secret.txt`, "a/./b"} {
		assert.ErrorIs(t, backend.Put(ctx, key, "x/y", []byte("x")), ErrInvalidKey, key)
		_, err := backend.Get(ctx, key, 100)
		assert.ErrorIs(t, err, ErrInvalidKey, key)
		assert.ErrorIs(t, backend.Delete(ctx, key), ErrInvalidKey, key)
	}
	got, err := os.ReadFile(filepath.Join(parent, "secret.txt"))
	require.NoError(t, err)
	assert.Equal(t, "secret", string(got))
}

func TestFilesystemListsFilesWithTheirAge(t *testing.T) {
	backend, err := NewFilesystem(FilesystemConfig{Path: t.TempDir()})
	require.NoError(t, err)
	ctx := context.Background()
	for _, key := range []string{"project-images/aa/one", "project-images/bb/two", "story-images/cc/three"} {
		require.NoError(t, backend.Put(ctx, key, "x/y", []byte("x")))
	}
	// one being written is not a file yet
	require.NoError(t, os.WriteFile(filepath.Join(backend.(*filesystem).root, "project-images", "aa", ".tmp-123"), []byte("x"), 0o600))

	listed := map[string]time.Time{}
	require.NoError(t, backend.List(ctx, "project-images/", func(key string, modified time.Time) bool {
		listed[key] = modified
		return true
	}))

	assert.Len(t, listed, 2)
	assert.Contains(t, listed, "project-images/aa/one")
	assert.Contains(t, listed, "project-images/bb/two")
	for _, modified := range listed {
		assert.WithinDuration(t, time.Now(), modified, time.Minute)
	}

	// everything, and stopping early
	count := 0
	require.NoError(t, backend.List(ctx, "", func(string, time.Time) bool {
		count++
		return false
	}))
	assert.Equal(t, 1, count)

	// a place with no files
	require.NoError(t, backend.List(ctx, "nothing/", func(string, time.Time) bool {
		t.Fatal("nothing is there")
		return true
	}))
}

func TestStoreKeepsFilesInTheDatabaseUnlessAskedNotTo(t *testing.T) {
	store, err := New(context.Background(), Config{}, nil)
	require.NoError(t, err)

	assert.Equal(t, Database, store.Active())
	assert.Nil(t, store.ActiveBackend())
	assert.Empty(t, store.Backends())
	_, err = store.Backend(Filesystem)
	assert.ErrorIs(t, err, ErrUnavailable)

	// no store at all is the same
	var none *Store
	assert.Equal(t, Database, none.Active())
	assert.Nil(t, none.ActiveBackend())
	_, err = none.Backend(S3)
	assert.ErrorIs(t, err, ErrUnavailable)
}

func TestStoreKeepsNewFilesWhereItIsToldAndReadsFromAllPlaces(t *testing.T) {
	dir := t.TempDir()
	store, err := New(context.Background(), Config{Backend: Filesystem, Filesystem: FilesystemConfig{Path: dir}}, nil)
	require.NoError(t, err)

	assert.Equal(t, Filesystem, store.Active())
	require.NotNil(t, store.ActiveBackend())
	assert.Equal(t, Filesystem, store.ActiveBackend().Name())
	backend, err := store.Backend(Filesystem)
	require.NoError(t, err)
	assert.Equal(t, store.ActiveBackend(), backend)
	// the probe left nothing behind
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		sub, err := os.ReadDir(filepath.Join(dir, entry.Name()))
		require.NoError(t, err)
		for _, s := range sub {
			files, err := os.ReadDir(filepath.Join(dir, entry.Name(), s.Name()))
			require.NoError(t, err)
			assert.Empty(t, files)
		}
	}

	// a place that isn't where new files go is still there to read from
	both, err := New(context.Background(), Config{
		Filesystem: FilesystemConfig{Path: dir}, S3: S3Config{},
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, Database, both.Active())
	_, err = both.Backend(Filesystem)
	assert.NoError(t, err)
}

func TestStoreRefusesWhatIsNotSetUp(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a-file")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))

	tests := []struct {
		name    string
		config  Config
		wantErr string
	}{
		{name: "an unknown place", config: Config{Backend: "tape"}, wantErr: "not database, filesystem or s3"},
		{name: "a directory that isn't named", config: Config{Backend: Filesystem}, wantErr: "needs its settings"},
		{name: "a bucket that isn't named", config: Config{Backend: S3}, wantErr: "needs its settings"},
		{name: "a directory that can't be made", config: Config{Backend: Filesystem, Filesystem: FilesystemConfig{Path: file}},
			wantErr: "filesystem"},
		{name: "a bucket with no keys", config: Config{Backend: S3, S3: S3Config{Bucket: "b"}}, wantErr: "access key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(context.Background(), tt.config, nil)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestStoreFindsOutAtStartThatABucketDoesNotWork(t *testing.T) {
	// nothing answers there
	config := Config{Backend: S3, S3: S3Config{Endpoint: "http://127.0.0.1:1", Bucket: "b", AccessKey: "a", SecretKey: "s", PathStyle: true}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := New(ctx, config, nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), `"s3" doesn't work`)
	assert.NotContains(t, err.Error(), "secret")
}
