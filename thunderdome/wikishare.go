package thunderdome

import (
	"errors"
	"time"
)

// WikiShareTokenLength is the length of the token of a public wiki link
const WikiShareTokenLength = 43

// WikiShare is a page's public link
type WikiShare struct {
	// Token is empty when the page has no public link
	Token string `json:"token"`
	// Subpages is whether the link covers the pages below the page too
	Subpages bool `json:"subpages"`
	// Lock is set while an admin has locked public sharing of the page
	Lock *ShareLock `json:"-"`
}

// ErrWikiSharedAdminOnly is returned when someone who isn't an admin adds a page under one whose public link covers
// its sub pages, in a wiki that leaves that to admins
var ErrWikiSharedAdminOnly = errors.New("WIKI_SHARED_ADMIN_ONLY")

// WikiShareSettings are the settings of a wiki that decide how its public links work
type WikiShareSettings struct {
	// AdminOnly has only admins add pages under a page whose public link covers its sub pages, by making, moving or
	// copying them there, as such a page is public at once
	AdminOnly bool `json:"adminOnly"`
}

// SharedWikiPageSummary is a page's place in the pages a public link covers
type SharedWikiPageSummary struct {
	ID string `json:"id"`
	// ParentID is nil for the page the link is to, whatever is above it
	ParentID *string `json:"parentId"`
	Title    string  `json:"title"`
	Icon     string  `json:"icon"`
}

// SharedWikiPage is what anyone with a page's public link reads of it: nothing of who wrote it or what else there is
type SharedWikiPage struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
	// Cover is what is across the top of the page, as WikiPageLook has it
	Cover     string    `json:"cover"`
	BodyHTML  string    `json:"bodyHtml"`
	UpdatedAt time.Time `json:"updatedAt"`
	// Tree is the page the link is to and the pages below it, in the order they are shown, for a link that covers sub
	// pages. It is empty for one that doesn't.
	Tree []*SharedWikiPageSummary `json:"tree"`
	// Embeds say where each embed of content from another service is shown from, those the instance allows
	Embeds []*WikiEmbed `json:"embeds"`
	// RootID is the page the link is to
	RootID string `json:"rootId"`
	// WikiID and ProjectID say where the page's files are and what it belongs to, which readers aren't told
	WikiID    string `json:"-"`
	ProjectID string `json:"-"`
}
