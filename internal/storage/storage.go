// Package storage keeps the bytes of files, such as images, outside the database when asked to. Where they are kept is a
// setting: in the database, which needs nothing but Postgres, in a directory, or in an S3 compatible bucket. What
// describes a file stays in the database, with where its bytes are, so that files kept in different places can be read
// side by side.
package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// the places files are kept
const (
	// Database keeps the bytes in the row that describes the file, which is where they are when nothing else is asked
	Database   = "database"
	Filesystem = "filesystem"
	S3         = "s3"
)

var (
	// ErrNotFound is returned when there is no file by the key
	ErrNotFound = errors.New("storage: not found")
	// ErrTooLarge is returned when a file is larger than what was asked to be read
	ErrTooLarge = errors.New("storage: file too large")
	// ErrUnavailable is returned when a file is kept somewhere that isn't set up here
	ErrUnavailable = errors.New("storage: backend not configured")
	// ErrInvalidKey is returned for a key that isn't one that is made here
	ErrInvalidKey = errors.New("storage: invalid key")
)

// Backend keeps files by key
type Backend interface {
	// Name is where it keeps them: Filesystem or S3
	Name() string
	// Put keeps the bytes, replacing any by the same key
	Put(ctx context.Context, key string, contentType string, data []byte) error
	// Get returns the bytes, ErrNotFound when there are none and ErrTooLarge when there are more than maxBytes
	Get(ctx context.Context, key string, maxBytes int64) ([]byte, error)
	// Delete removes the bytes, which is no error when there are none
	Delete(ctx context.Context, key string) error
	// List calls fn with the key and age of each file whose key starts with the prefix, until it returns false
	List(ctx context.Context, prefix string, fn func(key string, modified time.Time) bool) error
}

// Config says where files are kept
type Config struct {
	// Backend is where new files go: Database, Filesystem or S3. Files already kept elsewhere are still read from there
	// while that place is set up.
	Backend    string           `mapstructure:"backend"`
	Filesystem FilesystemConfig `mapstructure:"filesystem"`
	S3         S3Config         `mapstructure:"s3"`
}

// Store keeps files where it is set to, and reads them from wherever they were kept
type Store struct {
	active   string
	backends map[string]Backend
}

// New sets up the places files can be kept. Where new ones go must be one of them, and a place that is set up must
// work, which is found out by keeping a file there and removing it.
func New(ctx context.Context, config Config, client *http.Client) (*Store, error) {
	store := &Store{active: config.Backend, backends: map[string]Backend{}}
	if store.active == "" {
		store.active = Database
	}

	if config.Filesystem.Path != "" {
		backend, err := NewFilesystem(config.Filesystem)
		if err != nil {
			return nil, fmt.Errorf("set up filesystem storage: %w", err)
		}
		store.backends[Filesystem] = backend
	}
	if config.S3.Bucket != "" {
		backend, err := NewS3(config.S3, client)
		if err != nil {
			return nil, fmt.Errorf("set up s3 storage: %w", err)
		}
		store.backends[S3] = backend
	}

	switch store.active {
	case Database:
	case Filesystem, S3:
		if store.backends[store.active] == nil {
			return nil, fmt.Errorf("storage backend %q needs its settings: %w", store.active, ErrUnavailable)
		}
	default:
		return nil, fmt.Errorf("storage backend %q is not database, filesystem or s3", store.active)
	}

	for name, backend := range store.backends {
		if err := probe(ctx, backend); err != nil {
			return nil, fmt.Errorf("storage backend %q doesn't work: %w", name, err)
		}
	}

	return store, nil
}

// probe keeps a file and reads and removes it, which shows the place is there and may be written to
func probe(ctx context.Context, backend Backend) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	key, err := NewKey(kindProbe)
	if err != nil {
		return err
	}
	if err := backend.Put(ctx, key, "text/plain", []byte("thunderdome")); err != nil {
		return err
	}
	got, err := backend.Get(ctx, key, 64)
	if err != nil {
		return err
	}
	if string(got) != "thunderdome" {
		return errors.New("what was read isn't what was written")
	}

	return backend.Delete(ctx, key)
}

// Active is where new files are kept, which is Database when it is the bytes in the row
func (s *Store) Active() string {
	if s == nil {
		return Database
	}

	return s.active
}

// ActiveBackend is the backend new files go to, nil when they stay in the database
func (s *Store) ActiveBackend() Backend {
	if s == nil || s.active == Database {
		return nil
	}

	return s.backends[s.active]
}

// Backend is the backend of a name, ErrUnavailable when it isn't set up
func (s *Store) Backend(name string) (Backend, error) {
	if s != nil {
		if backend, ok := s.backends[name]; ok {
			return backend, nil
		}
	}

	return nil, fmt.Errorf("%w: %s", ErrUnavailable, name)
}

// Backends are all the places set up
func (s *Store) Backends() []Backend {
	if s == nil {
		return nil
	}
	list := make([]Backend, 0, len(s.backends))
	for _, backend := range s.backends {
		list = append(list, backend)
	}

	return list
}

// NewKey makes a key for a kind of file, which names nothing about what it holds and can't be guessed. It is made of
// letters, numbers and slashes, with two of the letters to spread files across directories.
func NewKey(kind string) (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("make storage key: %w", err)
	}
	name := hex.EncodeToString(random)

	return kind + "/" + name[:2] + "/" + name, nil
}

// the longest key kept, which is well within what S3 allows and a file system does
const maxKeyLength = 200

// validKey says whether a key is made of what NewKey makes, nothing that can leave a directory or be read as a path
func validKey(key string) bool {
	if key == "" || len(key) > maxKeyLength || key[0] == '/' || key[len(key)-1] == '/' {
		return false
	}
	previous := byte('/')
	for i := 0; i < len(key); i++ {
		c := key[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		case c == '/':
			if previous == '/' {
				return false
			}
		default:
			return false
		}
		previous = c
	}

	return true
}

// NewWithBackends is a store that keeps new files in the active one of the backends it is given, which has to be one of
// them or Database. It is for tests, where a place is made up.
func NewWithBackends(active string, backends ...Backend) *Store {
	store := &Store{active: active, backends: map[string]Backend{}}
	if store.active == "" {
		store.active = Database
	}
	for _, backend := range backends {
		store.backends[backend.Name()] = backend
	}

	return store
}
