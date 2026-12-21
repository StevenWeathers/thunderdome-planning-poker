package thunderdome

import (
	"encoding/json"
	"errors"
	"time"
)

// what a connection may be used for
const (
	// ConnectionAccessRead only reads from the tool
	ConnectionAccessRead = "read"
	// ConnectionAccessWrite may also change things in the tool, which its owner has to allow
	ConnectionAccessWrite = "write"
)

// JobKindEstimate sends a Planning Poker story's estimate to the issue it came from
const JobKindEstimate = "poker_estimate"

// where sending something to another tool has got to
const (
	JobStatePending = "pending"
	JobStateRunning = "running"
	JobStateSent    = "sent"
	JobStateFailed  = "failed"
	JobStateSkipped = "skipped"
)

// why something wasn't sent, kept as codes for the UI to describe
const (
	SendReasonNoConnection      = "no_connection"
	SendReasonReadOnly          = "read_only"
	SendReasonReconnect         = "reconnect"
	SendReasonSubscription      = "subscription"
	SendReasonUnsupportedTool   = "unsupported_tool"
	SendReasonUnsupportedValue  = "unsupported_value"
	SendReasonNeedsField        = "needs_field"
	SendReasonNoField           = "no_field"
	SendReasonRefused           = "refused"
	SendReasonFailed            = "failed"
	SendReasonDisabled          = "disabled"
	SendReasonAddressNotAllowed = "address_not_allowed"
	// SendReasonDiscarded is an app admin having stopped it from being sent
	SendReasonDiscarded = "discarded"
)

var (
	ErrConnectionReadOnly       = errors.New("CONNECTION_READ_ONLY")
	ErrEstimateValueUnsupported = errors.New("ESTIMATE_VALUE_UNSUPPORTED")
	ErrEstimateFieldInvalid     = errors.New("ESTIMATE_FIELD_INVALID")
	ErrEstimateStoryNotLinked   = errors.New("ESTIMATE_STORY_NOT_LINKED")
)

// WriteRefusedError is a tool turning down a change, which trying again won't help
type WriteRefusedError struct {
	// Message is the tool's explanation, safe to show, and may be empty
	Message string
}

func (e *WriteRefusedError) Error() string { return "WRITE_REFUSED: " + e.Message }

// RateLimitedError is a tool asking to be called later
type RateLimitedError struct {
	After time.Duration
}

func (e *RateLimitedError) Error() string { return "RATE_LIMITED" }

// EstimateField is somewhere in another tool an estimate could be written
type EstimateField struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Recommended marks a field the tool itself uses for estimates
	Recommended bool `json:"recommended"`
}

// StoryEstimate is a story that came from another tool, and whether its estimate has been sent back
type StoryEstimate struct {
	StoryID     string `json:"storyId"`
	Provider    string `json:"provider"`
	ExternalKey string `json:"externalKey"`
	URL         string `json:"url"`
	// State is empty while nothing has been sent or tried
	State     string     `json:"state"`
	Reason    string     `json:"reason"`
	Detail    string     `json:"detail"`
	Value     string     `json:"value"`
	UpdatedAt *time.Time `json:"updatedAt"`
}

// GameEstimates is a game's sending of estimates to the tools its stories came from
type GameEstimates struct {
	Enabled bool             `json:"enabled"`
	Stories []*StoryEstimate `json:"stories"`
}

// EstimatePayload is what an estimate job sends
type EstimatePayload struct {
	PokerID string `json:"pokerId"`
	Value   string `json:"value"`
}

// Job is something to send to another tool in the background
type Job struct {
	ID      string
	Kind    string
	StoryID string
	// UserID is who asked, and whose connection is used
	UserID       string
	ConnectionID string
	// Payload is what the kind of job works from, as JSON
	Payload  json.RawMessage
	State    string
	Reason   string
	Detail   string
	Attempts int
	// Generation changes each time the job is asked for again, so an older run can't mark a newer request done
	Generation int64
}
