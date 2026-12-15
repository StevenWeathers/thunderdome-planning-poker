package thunderdome

import "errors"

// ErrWikiEmbedProject is a project a table of work items asks for that isn't one of the wiki owner's, doesn't exist or
// can't be opened by the reader, which are not told apart
var ErrWikiEmbedProject = errors.New("WIKI_EMBED_PROJECT_NOT_FOUND")

// WikiMaxEmbedItems is the most rows a table of work items in a page shows
const WikiMaxEmbedItems = 100

// WikiEmbedQuery says which of a project's work items a table in a wiki page lists. Names are matched ignoring case.
type WikiEmbedQuery struct {
	// Project is the key of the project, such as TD
	Project string
	// Status is a status name, or open or done for every status of that kind
	Status string
	Type   string
	// Sprint is a sprint name, or current for the one running
	Sprint string
	// Release is a release name
	Release string
	// Assignee is a person's name, or me
	Assignee string
	Label    string
	// UserID is the reader, whom an assignee of me names
	UserID string
	// Limit is capped at WikiMaxEmbedItems
	Limit int
}

// WikiEmbeddedItem is a work item as a table or card in a wiki page shows it, read when the page is shown
type WikiEmbeddedItem struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Title     string `json:"title"`
	ProjectID string `json:"projectId"`
	// Status and Type are names, StatusCategory is todo, in_progress or done
	Status         string   `json:"status"`
	StatusCategory string   `json:"statusCategory"`
	Type           string   `json:"type"`
	Priority       string   `json:"priority"`
	Assignees      []string `json:"assignees"`
	Sprint         string   `json:"sprint"`
	Release        string   `json:"release"`
}
