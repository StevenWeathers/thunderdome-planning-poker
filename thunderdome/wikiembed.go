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
	Status         string `json:"status"`
	StatusCategory string `json:"statusCategory"`
	// The key and whether it is a global entry, which are shown translated rather than by name
	StatusKey      string   `json:"statusKey"`
	StatusGlobal   bool     `json:"statusGlobal"`
	Type           string   `json:"type"`
	TypeKey        string   `json:"typeKey"`
	TypeGlobal     bool     `json:"typeGlobal"`
	Priority       string   `json:"priority"`
	PriorityKey    string   `json:"priorityKey"`
	PriorityGlobal bool     `json:"priorityGlobal"`
	Assignees      []string `json:"assignees"`
	Sprint         string   `json:"sprint"`
	Release        string   `json:"release"`
	// Cycles is whether the item's project calls its sprints cycles, which exported headings follow
	Cycles bool `json:"-"`
}

// WikiEmbedLookup is a status or type a table can filter by. Name is what the table matches, and a global entry is
// shown by its key, translated.
type WikiEmbedLookup struct {
	Name     string `json:"name"`
	Key      string `json:"key"`
	IsGlobal bool   `json:"isGlobal"`
}

// WikiEmbedProject is a project a table of work items can ask for
type WikiEmbedProject struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// WikiEmbedOptions is what a person is offered when they build a table of work items in a page: the projects of the
// wiki's owner that they can open, and for one of them the names the filters take
type WikiEmbedOptions struct {
	Projects []*WikiEmbedProject `json:"projects"`
	// ProjectID is the project asked about, empty when none was or it can't be used. It isn't sent.
	ProjectID string `json:"-"`
	// The rest is of that project, by name
	Statuses  []*WikiEmbedLookup `json:"statuses"`
	Types     []*WikiEmbedLookup `json:"types"`
	Sprints   []string           `json:"sprints"`
	Releases  []string           `json:"releases"`
	Labels    []string           `json:"labels"`
	Assignees []string           `json:"assignees"`
}

// ErrWikiEmbedUnsupported is a link that isn't of a service the instance allows pages to embed
var ErrWikiEmbedUnsupported = errors.New("WIKI_EMBED_UNSUPPORTED")

// WikiEmbed is the link of a service a page embeds, along with the address it is shown from, which the server alone
// works out from the allowlist
type WikiEmbed struct {
	// Service is the key of the service, such as youtube
	Service string `json:"service"`
	// Name is what the service is called
	Name string `json:"name"`
	// URL is the link as the page holds it
	URL string `json:"url"`
	// EmbedURL is the address the frame loads
	EmbedURL string `json:"embedUrl"`
}

// WikiEmbedService is a service pages may embed, told to the app so that the editor knows a pasted link of it
type WikiEmbedService struct {
	Key  string
	Name string
	// Hosts are the names a link of the service has
	Hosts []string
}
