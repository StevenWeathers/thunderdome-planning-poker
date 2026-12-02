package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FilesystemConfig says which directory files are kept in
type FilesystemConfig struct {
	// Path is the directory, which is made when it isn't there. Every instance of the app that shares the database
	// has to share it too.
	Path string `mapstructure:"path"`
}

// filesystem keeps files in a directory
type filesystem struct {
	root string
}

// NewFilesystem keeps files in the directory, making it when it isn't there
func NewFilesystem(config FilesystemConfig) (Backend, error) {
	root, err := filepath.Abs(config.Path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, err
	}

	return &filesystem{root: root}, nil
}

func (f *filesystem) Name() string { return Filesystem }

// path is where a key is, which is always within the directory as a key has nothing in it that can leave it
func (f *filesystem) path(key string) (string, error) {
	if !validKey(key) {
		return "", ErrInvalidKey
	}

	return filepath.Join(f.root, filepath.FromSlash(key)), nil
}

func (f *filesystem) Put(_ context.Context, key string, _ string, data []byte) error {
	path, err := f.path(key)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	// written beside it and moved into place, so that a file is never read half written
	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return err
	}
	temporary := filepath.Join(dir, ".tmp-"+hex.EncodeToString(suffix))
	file, err := os.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(temporary)
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(temporary)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(temporary)
		return err
	}
	if err := os.Rename(temporary, path); err != nil {
		_ = os.Remove(temporary)
		return err
	}

	return nil
}

func (f *filesystem) Get(_ context.Context, key string, maxBytes int64) ([]byte, error) {
	path, err := f.path(key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrTooLarge
	}

	return data, nil
}

func (f *filesystem) Delete(_ context.Context, key string) error {
	path, err := f.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return nil
}

func (f *filesystem) List(ctx context.Context, prefix string, fn func(key string, modified time.Time) bool) error {
	base := filepath.Join(f.root, filepath.FromSlash(strings.TrimSuffix(prefix, "/")))
	err := filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		// a file being written has the name of a temporary one
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".tmp-") {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(f.root, path)
		if err != nil {
			return err
		}
		if !fn(filepath.ToSlash(relative), info.ModTime()) {
			return fs.SkipAll
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("list files: %w", err)
	}

	return nil
}
