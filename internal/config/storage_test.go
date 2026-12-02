package config

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
)

func TestStorageSettingsAreCheckedAtStartup(t *testing.T) {
	s3 := storage.S3Config{Bucket: "b", AccessKey: "a", SecretKey: "s"}

	tests := []struct {
		name    string
		storage storage.Config
		wantKey string
	}{
		{name: "nothing set means the database"},
		{name: "the database", storage: storage.Config{Backend: "database"}},
		{name: "a directory", storage: storage.Config{Backend: "filesystem", Filesystem: storage.FilesystemConfig{Path: "/data"}}},
		{name: "a directory that isn't named", storage: storage.Config{Backend: "filesystem"}, wantKey: "storage.filesystem.path"},
		{name: "a bucket", storage: storage.Config{Backend: "s3", S3: s3}},
		{name: "a bucket that isn't named", storage: storage.Config{Backend: "s3", S3: storage.S3Config{AccessKey: "a", SecretKey: "s"}},
			wantKey: "storage.s3.bucket"},
		{name: "a bucket without an access key", storage: storage.Config{Backend: "s3", S3: storage.S3Config{Bucket: "b", SecretKey: "s"}},
			wantKey: "storage.s3.access_key"},
		{name: "a bucket without a secret key", storage: storage.Config{Backend: "s3", S3: storage.S3Config{Bucket: "b", AccessKey: "a"}},
			wantKey: "storage.s3.secret_key"},
		{name: "somewhere else", storage: storage.Config{Backend: "tape"}, wantKey: "storage.backend"},
		// a place that is set up and not chosen is for reading what was kept there
		{name: "a bucket set up and not chosen", storage: storage.Config{Backend: "database", S3: s3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Config{Storage: tt.storage}.CheckStartup()

			if tt.wantKey == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantKey)
			}
		})
	}
}
