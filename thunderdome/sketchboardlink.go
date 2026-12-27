package thunderdome

import "regexp"

// The kinds of things of the app a sketchboard's elements link to
const (
	SketchboardLinkWorkItem = "workItem"
	SketchboardLinkService  = "service"
	SketchboardLinkDiagram  = "diagram"
	SketchboardLinkBoard    = "sketchboard"
)

// SketchboardLinkTargetsMax is how many things of a kind are offered to link to at a time
const SketchboardLinkTargetsMax = 8

// SketchboardLinkTarget is something of the app an element can link to
type SketchboardLinkTarget struct {
	Type string `json:"type" enums:"workItem,service,diagram,sketchboard"`
	ID   string `json:"id"`
	// Label is what it is called, a work item by its key
	Label string `json:"label"`
	// Path is where it is opened in the app, without the app's path prefix, which the link of an element is
	Path string `json:"path"`
}

const sketchUUID = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`

// the pages of the app an element may link to by path, which are only opened by those the page lets in
var sketchAppPath = regexp.MustCompile(`^/(?:` +
	`projects/` + sketchUUID + `/(?:items|diagrams)/` + sketchUUID +
	`|(?:team/` + sketchUUID + `|organization/` + sketchUUID + `(?:/department/` + sketchUUID + `)?)/services/` + sketchUUID +
	`|(?:sketchboards|diagrams)/` + sketchUUID + `)$`)

// SketchboardAppLink reports whether a link is to a page of the app, rather than a web or mail address
func SketchboardAppLink(link string) bool {
	return sketchAppPath.MatchString(link)
}

// SketchboardLocation is where a sketchboard now is, found by its ID alone so that what names it still does after a move
type SketchboardLocation struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Path is the board's page in the app, without the app's path prefix
	Path string `json:"path"`
	// APIPath is the board in the API, without the app's path prefix
	APIPath string `json:"apiPath"`
}

// WikiSketchboard is a sketchboard a wiki page can show
type WikiSketchboard struct {
	ID string `json:"id"`
	// OwnerName is what the board belongs to
	OwnerName string `json:"ownerName"`
	Name      string `json:"name"`
	// Version is the newest published one, 0 when none has been and there is nothing to show yet
	Version int `json:"version"`
}

// UnlinkApp takes away the elements' links to pages of the app, and what those were called, for readers who have no
// way into the app. Web and mail addresses stay.
func (c *SketchboardContent) UnlinkApp() {
	for _, e := range c.Elements {
		if SketchboardAppLink(e.Link) {
			e.Link = ""
		}
		e.LinkLabel = ""
	}
}
