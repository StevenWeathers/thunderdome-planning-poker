package config

import (
	"testing"
	"time"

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

func TestAttachmentLimits(t *testing.T) {
	withLimits := func(file int, project int) Config {
		return Config{Config: AppConfig{AttachmentMaxMB: file, ProjectAttachmentsMaxMB: project}}
	}

	tests := []struct {
		name        string
		config      Config
		wantKey     string
		wantFile    int64
		wantProject int64
	}{
		{name: "nothing set is the defaults", config: withLimits(0, 0), wantFile: 10 << 20, wantProject: 500 << 20},
		{name: "both set", config: withLimits(25, 2000), wantFile: 25 << 20, wantProject: 2000 << 20},
		{name: "only the file", config: withLimits(50, 0), wantFile: 50 << 20, wantProject: 500 << 20},
		{name: "a file larger than can be held", config: withLimits(101, 0), wantKey: "config.attachment_max_mb"},
		{name: "less than nothing", config: withLimits(-1, 0), wantKey: "config.attachment_max_mb"},
		{name: "a project smaller than a file", config: withLimits(50, 20), wantKey: "config.project_attachments_max_mb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.CheckStartup()

			if tt.wantKey != "" {
				var issue ValidationIssue
				assert.ErrorAs(t, err, &issue)
				assert.Equal(t, tt.wantKey, issue.Key)
				return
			}
			assert.NoError(t, err)
			file, project := tt.config.AttachmentLimits()
			assert.Equal(t, tt.wantFile, file)
			assert.Equal(t, tt.wantProject, project)
		})
	}
}

func TestInviteResendLimits(t *testing.T) {
	with := func(attempts int, minutes int, batch int) Config {
		return Config{Config: AppConfig{
			InviteResendMaxAttempts: attempts, InviteResendRetryMinutes: minutes, InviteResendBatchSize: batch,
		}}
	}

	tests := []struct {
		name         string
		config       Config
		wantKey      string
		wantAttempts int
		wantDelay    time.Duration
		wantBatch    int
	}{
		{name: "nothing set is the defaults", config: with(0, 0, 0), wantAttempts: 5, wantDelay: 15 * time.Minute, wantBatch: 10},
		{name: "all set", config: with(3, 60, 50), wantAttempts: 3, wantDelay: time.Hour, wantBatch: 50},
		{name: "only the batch", config: with(0, 0, 100), wantAttempts: 5, wantDelay: 15 * time.Minute, wantBatch: 100},
		{name: "too many attempts", config: with(21, 0, 0), wantKey: "config.invite_resend_max_attempts"},
		{name: "a delay longer than a day", config: with(0, 1441, 0), wantKey: "config.invite_resend_retry_minutes"},
		{name: "less than nothing", config: with(0, 0, -1), wantKey: "config.invite_resend_batch_size"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.CheckStartup()

			if tt.wantKey != "" {
				var issue ValidationIssue
				assert.ErrorAs(t, err, &issue)
				assert.Equal(t, tt.wantKey, issue.Key)
				return
			}
			assert.NoError(t, err)
			attempts, delay, batch := tt.config.InviteResendLimits()
			assert.Equal(t, tt.wantAttempts, attempts)
			assert.Equal(t, tt.wantDelay, delay)
			assert.Equal(t, tt.wantBatch, batch)
		})
	}
}
