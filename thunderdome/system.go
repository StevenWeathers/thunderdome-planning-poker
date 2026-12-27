package thunderdome

import "time"

// JobErrorMaxLength is how much of a background job's error is kept
const JobErrorMaxLength = 500

// why a background job isn't run on an instance
const (
	JobOffSMTP            = "smtp_disabled"
	JobOffItemEmail       = "item_email_disabled"
	JobOffFeedbackPortal  = "feedback_portal_disabled"
	JobOffProjectWebhooks = "project_webhooks_disabled"
	JobOffOrgSSO          = "org_sso_disabled"
	JobOffSCIM            = "scim_disabled"
	JobOffWiki            = "wiki_disabled"
	JobOffExternalStorage = "external_storage_not_configured"
	JobOffRisks           = "risks_disabled"
)

// JobRun is the latest run of a background job, from whichever instance ran it last
type JobRun struct {
	Name           string
	LastStartedAt  *time.Time
	LastFinishedAt *time.Time
	LastError      string
	LastErrorAt    *time.Time
}

// JobStatus is a background job as this instance runs it, with its latest run
type JobStatus struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	// DisabledReason is why it isn't run, one of the JobOff codes
	DisabledReason string     `json:"disabledReason"`
	LastStartedAt  *time.Time `json:"lastStartedAt"`
	LastFinishedAt *time.Time `json:"lastFinishedAt"`
	// LastError is the latest error of any run, which may be older than the latest run
	LastError   string     `json:"lastError"`
	LastErrorAt *time.Time `json:"lastErrorAt"`
	// Late is set when it hasn't run within a few of its intervals
	Late bool `json:"late"`
}

// SystemStatus is how an instance is doing
type SystemStatus struct {
	Version           string `json:"version"`
	DatabaseReachable bool   `json:"databaseReachable"`
	// MigrationVersion is 0 when it couldn't be read
	MigrationVersion int64 `json:"migrationVersion"`
	// WebsocketBus is the driver websocket rooms are shared with: memory, postgres, nats or redis
	WebsocketBus string `json:"websocketBus"`
	// StorageBackend is where new files are kept: database, filesystem or s3
	StorageBackend string       `json:"storageBackend"`
	SMTPEnabled    bool         `json:"smtpEnabled"`
	Jobs           []*JobStatus `json:"jobs"`
	// JobRunsRead is false when the jobs' runs couldn't be read, leaving their times unknown
	JobRunsRead bool `json:"jobRunsRead"`
}
