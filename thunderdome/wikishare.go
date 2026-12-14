package thunderdome

import "time"

// WikiShareTokenLength is the length of the token of a public wiki link
const WikiShareTokenLength = 43

// SharedWikiPage is what anyone with a page's public link reads of it: nothing of who wrote it or what else there is
type SharedWikiPage struct {
	Title string `json:"title"`
	Icon  string `json:"icon"`
	// Cover is what is across the top of the page, as WikiPageLook has it
	Cover     string    `json:"cover"`
	BodyHTML  string    `json:"bodyHtml"`
	UpdatedAt time.Time `json:"updatedAt"`
	// WikiID and ProjectID say where the page's files are and what it belongs to, which readers aren't told
	WikiID    string `json:"-"`
	ProjectID string `json:"-"`
}
