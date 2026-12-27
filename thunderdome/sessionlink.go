package thunderdome

import "errors"

// What can be linked to a retro, a storyboard or a Planning Poker story
const (
	SessionLinkWikiPage    = "wiki_page"
	SessionLinkDiagram     = "diagram"
	SessionLinkSketchboard = "sketchboard"
)

// SessionLinkKinds are all of what can be linked
var SessionLinkKinds = []string{SessionLinkWikiPage, SessionLinkDiagram, SessionLinkSketchboard}

// SessionLinksMax is the most of a retro, a storyboard or a Planning Poker story, and SessionLinkTargetsMax the
// most a picker is given
const (
	SessionLinksMax       = 20
	SessionLinkTargetsMax = 20
	// SessionLinkSearchMax is the most characters of a search for targets that are used
	SessionLinkSearchMax = 100
)

var (
	// ErrSessionLinkLimit is returned when a session has all the links it can have
	ErrSessionLinkLimit = errors.New("SESSION_LINK_LIMIT")
	// ErrSessionLinkNotFound is returned when the link, or the session it would be on, isn't there
	ErrSessionLinkNotFound = errors.New("SESSION_LINK_NOT_FOUND")
	// ErrSessionLinkTarget is returned when what would be linked isn't there for the person to open
	ErrSessionLinkTarget = errors.New("SESSION_LINK_TARGET_NOT_FOUND")
)

// LinkSession is what links are on. ID is that of the retro, storyboard or Planning Poker game, and StoryID
// that of the game's story, which a Planning Poker link is on.
type LinkSession struct {
	Type    SessionType
	ID      string
	StoryID string
}

// SessionLinkViewer is who looks at links. An empty UserID is a global admin, who can open them all, and Kinds
// are those the instance has turned on.
type SessionLinkViewer struct {
	UserID string
	Kinds  []string
}

// SessionLink is a wiki page, diagram or sketchboard a viewer can open, as listed on a session
type SessionLink struct {
	// ID is that of the link, to take it off with
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	TargetID string `json:"targetId"`
	Title    string `json:"title"`
	// OwnerName is the project, team, department or organization it belongs to
	OwnerName string `json:"ownerName"`
	// Path is where it is in the app
	Path string `json:"path"`
}

// SessionLinkList is what a viewer is told of a session's links
type SessionLinkList struct {
	Links []*SessionLink `json:"links"`
	// Restricted is how many the viewer can't open, of which nothing else is told
	Restricted int `json:"restricted"`
}

// SessionLinkTarget is something a picker offers to link
type SessionLinkTarget struct {
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	OwnerName string `json:"ownerName"`
	// Near is set for those of the session's team or project, which are listed first
	Near bool `json:"near"`
}

// SessionLinkUsesMax is the most sessions listed as using one thing
const SessionLinkUsesMax = 100

// SessionLinkUse is a session which something is linked to
type SessionLinkUse struct {
	Type SessionType `json:"type"`
	ID   string      `json:"id"`
	Name string      `json:"name"`
	// StoryID and StoryName are those of the Planning Poker story it is on
	StoryID   string `json:"storyId,omitempty"`
	StoryName string `json:"storyName,omitempty"`
	// Path is where the session is, without the path prefix
	Path string `json:"path"`
}
