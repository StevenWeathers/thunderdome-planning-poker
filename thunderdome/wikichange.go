package thunderdome

import "time"

// What last happened to a wiki page
const (
	WikiChangeCreated  = "created"
	WikiChangeEdited   = "edited"
	WikiChangeMoved    = "moved"
	WikiChangeRestored = "restored"
	WikiChangeDeleted  = "deleted"
)

// WikiChangesMax is the most recent changes one request gets
const WikiChangesMax = 100

// WikiChange is the last thing that happened to a wiki page
type WikiChange struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Icon is an emoji shown with the title, empty for none
	Icon string `json:"icon"`
	// Kind is created, edited, moved, restored or deleted
	Kind string `json:"kind"`
	// Version is the page's latest save, which for an edited page is what to compare with the one before
	Version int `json:"version"`
	// UserName is who made the change, empty when their account is gone
	UserName  string    `json:"userName"`
	ChangedAt time.Time `json:"changedAt"`
}

// WikiChangeFilter narrows a wiki's recent changes
type WikiChangeFilter struct {
	// UserID is who made the changes, anyone when empty
	UserID string
	// From and To bound when the changes were made, To not included. Either may be nil.
	From *time.Time
	To   *time.Time
	// Deleted includes pages in the trash, which only those who can see the trash may ask for
	Deleted bool
	Limit   int
	Offset  int
}

// WikiChangeAuthor is someone whose changes are among a wiki's recent changes
type WikiChangeAuthor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
