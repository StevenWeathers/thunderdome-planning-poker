package thunderdome

import "errors"

// LinkOriginCreated marks an issue made in another tool from something here
const LinkOriginCreated = "created"

// what an issue can be made from
const (
	IssueTargetRetroAction     = "retro_action"
	IssueTargetStoryboardStory = "storyboard_story"
	// IssueTargetSprintReviewFeedback is feedback given in a Sprint Review
	IssueTargetSprintReviewFeedback = "sprint_review_feedback"
)

// where making an issue has got to
const (
	// LinkStateLinked is a record with an issue
	LinkStateLinked = "linked"
	// LinkStatePending is an issue being made
	LinkStatePending = "pending"
	// LinkStateUnknown is an issue that may or may not have been made, which a person has to check
	LinkStateUnknown = "unknown"
)

const (
	IssueTitleMaxLength       = 255
	IssueDescriptionMaxLength = 30000
	// IssueRefusedCode starts the error for a tool turning down an issue, followed by its explanation
	IssueRefusedCode = "ISSUE_REFUSED"
)

var (
	ErrIssueInvalid         = errors.New("ISSUE_INVALID")
	ErrIssueTargetNotFound  = errors.New("ISSUE_TARGET_NOT_FOUND")
	ErrIssueExists          = errors.New("ISSUE_ALREADY_LINKED")
	ErrIssueCreationPending = errors.New("ISSUE_CREATION_PENDING")
	ErrIssueOutcomeUnknown  = errors.New("ISSUE_OUTCOME_UNKNOWN")
	ErrIssueLinkNotFound    = errors.New("ISSUE_LINK_NOT_FOUND")
)

// Container is where issues live in another tool, such as a Jira project
type Container struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// IssueType is a kind of issue a container takes
type IssueType struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// NewIssue is what is sent to make an issue, and nothing else is
type NewIssue struct {
	ContainerKey string
	TypeID       string
	Title        string
	// Description is plain text
	Description string
}

// IssueTarget is the record an issue is made from, and the session it belongs to
type IssueTarget struct {
	Kind      string
	SessionID string
	RecordID  string
	// TechDebt flags a work item made from the record as tech debt
	TechDebt bool
}

// IssueLink is an issue made from a record of a session, as shown to those in it
type IssueLink struct {
	ID       string `json:"id"`
	RecordID string `json:"recordId"`
	Provider string `json:"provider"`
	Key      string `json:"key"`
	URL      string `json:"url"`
	Title    string `json:"title"`
	State    string `json:"state"`
}
