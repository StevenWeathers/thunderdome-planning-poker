package thunderdome

import "errors"

// What can be attached to a retro, a storyboard or a Planning Poker story
const (
	AttachmentWikiPage    = "wiki_page"
	AttachmentDiagram     = "diagram"
	AttachmentSketchboard = "sketchboard"
)

// AttachmentKinds are all of what can be attached
var AttachmentKinds = []string{AttachmentWikiPage, AttachmentDiagram, AttachmentSketchboard}

// SessionAttachmentsMax is the most of a retro, a storyboard or a Planning Poker story, and AttachmentTargetsMax the
// most a picker is given
const (
	SessionAttachmentsMax = 20
	AttachmentTargetsMax  = 20
	// AttachmentSearchMax is the most characters of a search for targets that are used
	AttachmentSearchMax = 100
)

var (
	// ErrSessionAttachmentLimit is returned when a session has all the attachments it can have
	ErrSessionAttachmentLimit = errors.New("SESSION_ATTACHMENT_LIMIT")
	// ErrSessionAttachmentNotFound is returned when the attachment, or the session it would be on, isn't there
	ErrSessionAttachmentNotFound = errors.New("SESSION_ATTACHMENT_NOT_FOUND")
	// ErrSessionAttachmentTarget is returned when what would be attached isn't there for the person to open
	ErrSessionAttachmentTarget = errors.New("SESSION_ATTACHMENT_TARGET_NOT_FOUND")
)

// AttachmentSession is what attachments are on. ID is that of the retro, storyboard or Planning Poker game, and StoryID
// that of the game's story, which a Planning Poker attachment is on.
type AttachmentSession struct {
	Type    SessionType
	ID      string
	StoryID string
}

// AttachmentViewer is who looks at attachments. An empty UserID is a global admin, who can open them all, and Kinds
// are those the instance has turned on.
type AttachmentViewer struct {
	UserID string
	Kinds  []string
}

// SessionAttachment is a wiki page, diagram or sketchboard a viewer can open, as listed on a session
type SessionAttachment struct {
	// ID is that of the attachment, to take it off with
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	TargetID string `json:"targetId"`
	Title    string `json:"title"`
	// OwnerName is the project, team, department or organization it belongs to
	OwnerName string `json:"ownerName"`
	// Path is where it is in the app
	Path string `json:"path"`
}

// SessionAttachmentList is what a viewer is told of a session's attachments
type SessionAttachmentList struct {
	Attachments []*SessionAttachment `json:"attachments"`
	// Restricted is how many the viewer can't open, of which nothing else is told
	Restricted int `json:"restricted"`
}

// AttachmentTarget is something a picker offers to attach
type AttachmentTarget struct {
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	OwnerName string `json:"ownerName"`
	// Near is set for those of the session's team or project, which are listed first
	Near bool `json:"near"`
}

// AttachmentUsesMax is the most sessions listed as using one thing
const AttachmentUsesMax = 100

// AttachmentUse is a session which something is attached to
type AttachmentUse struct {
	Type SessionType `json:"type"`
	ID   string      `json:"id"`
	Name string      `json:"name"`
	// StoryID and StoryName are those of the Planning Poker story it is on
	StoryID   string `json:"storyId,omitempty"`
	StoryName string `json:"storyName,omitempty"`
	// Path is where the session is, without the path prefix
	Path string `json:"path"`
}
