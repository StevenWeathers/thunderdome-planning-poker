package wikiexport

import (
	_ "embed"
	"fmt"
	"html"
	"slices"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TargetHTML is a static site, one file of HTML for each page, that needs no app behind it
const TargetHTML = "html"

const (
	// IndexFile is where a static site is entered, which lists every page
	IndexFile = "index.html"
	// StyleFile is the one stylesheet of a static site
	StyleFile = AssetsDir + "/style.css"
	// fullNavPages is the most pages for which each page's navigation has the whole tree. Beyond it the navigation
	// would be most of the zip, so a page shows the top pages and the branch it is in, and the index has the rest.
	fullNavPages = 250
)

// SiteStyle is the content of StyleFile
//
//go:embed site.css
var SiteStyle []byte

// Site is a static site of the pages of a wiki
type Site struct {
	// Title heads the navigation and the index
	Title   string
	Entries []Entry
	// Paths is where in the zip the pages, images and files are, which may be filled after the site is made
	Paths Paths

	entries map[string]Entry
	// children are by parent ID, the top pages under an empty one, in the order the tree shows them
	children map[string][]Entry
}

// NewSite lays out a wiki, or a page and those below it, as a site. Siblings are in the order the tree shows them.
func NewSite(title string, pages []*thunderdome.WikiPageSummary, rootID string) *Site {
	site := &Site{
		Title:    title,
		Entries:  layout(treeSorted(pages), rootID, ".html", "index"),
		Paths:    Paths{Pages: map[string]string{}, Files: map[string]string{}},
		entries:  make(map[string]Entry, len(pages)),
		children: make(map[string][]Entry),
	}
	for _, entry := range site.Entries {
		site.entries[entry.Page.ID] = entry
		site.Paths.Pages[entry.Page.ID] = entry.Path
	}
	for _, entry := range site.Entries {
		parent := site.parentOf(entry.Page)
		site.children[parent] = append(site.children[parent], entry)
	}

	return site
}

// treeSorted is the pages with those under a page that orders them by title or by change in that order
func treeSorted(pages []*thunderdome.WikiPageSummary) []*thunderdome.WikiPageSummary {
	sorts := make(map[string]string, len(pages))
	for _, page := range pages {
		sorts[page.ID] = page.ChildrenSort
	}
	parent := func(page *thunderdome.WikiPageSummary) string {
		if page.ParentID == nil {
			return ""
		}
		return *page.ParentID
	}
	titles := collate.New(language.Und, collate.IgnoreCase, collate.Numeric)
	sorted := slices.Clone(pages)
	// by parent first, so that siblings are together and each group has one rule
	slices.SortStableFunc(sorted, func(a, b *thunderdome.WikiPageSummary) int {
		if by := strings.Compare(parent(a), parent(b)); by != 0 {
			return by
		}
		switch sorts[parent(a)] {
		case "title":
			return titles.CompareString(a.Title, b.Title)
		case "changed":
			return b.UpdatedAt.Compare(a.UpdatedAt)
		default:
			return 0
		}
	})

	return sorted
}

// parentOf is the ID of the page above one in the site, empty for a page at its top
func (s *Site) parentOf(page *thunderdome.WikiPageSummary) string {
	if page.ParentID == nil {
		return ""
	}
	if _, found := s.entries[*page.ParentID]; !found {
		return ""
	}

	return *page.ParentID
}

// ancestors are the pages above one in the site, the top one first
func (s *Site) ancestors(entry Entry) []Entry {
	var above []Entry
	seen := map[string]bool{entry.Page.ID: true}
	for id := s.parentOf(entry.Page); id != "" && !seen[id]; id = s.parentOf(s.entries[id].Page) {
		seen[id] = true
		above = append(above, s.entries[id])
	}
	slices.Reverse(above)

	return above
}

// label is a page as it is named in a list or link
func label(page *thunderdome.WikiPageSummary) string {
	if page.Icon == "" {
		return html.EscapeString(page.Title)
	}

	return `<span aria-hidden="true">` + html.EscapeString(page.Icon) + `</span> ` + html.EscapeString(page.Title)
}

func link(from string, to string, content string) string {
	return `<a href="` + html.EscapeString(relative(from, to)) + `">` + content + `</a>`
}

// tree writes the pages under a parent as nested lists. open says whose pages are listed below them, all when nil.
func (s *Site) tree(out *strings.Builder, from string, parent string, current string, open map[string]bool) {
	entries := s.children[parent]
	if len(entries) == 0 {
		return
	}
	out.WriteString("<ul>")
	for _, entry := range entries {
		out.WriteString("<li>")
		if entry.Page.ID == current {
			out.WriteString(`<a aria-current="page" href="` + html.EscapeString(relative(from, entry.Path)) + `">` +
				label(entry.Page) + `</a>`)
		} else {
			out.WriteString(link(from, entry.Path, label(entry.Page)))
		}
		if open == nil || open[entry.Page.ID] {
			s.tree(out, from, entry.Page.ID, current, open)
		}
		out.WriteString("</li>")
	}
	out.WriteString("</ul>")
}

// Nav is the navigation tree as the page of an entry has it
func (s *Site) Nav(entry Entry) string {
	var open map[string]bool
	if len(s.Entries) > fullNavPages {
		open = map[string]bool{entry.Page.ID: true}
		for _, above := range s.ancestors(entry) {
			open[above.Page.ID] = true
		}
	}
	var out strings.Builder
	out.WriteString(`<nav class="tree" aria-label="Pages"><p class="site-title">` +
		link(entry.Path, IndexFile, html.EscapeString(s.Title)) + `</p>`)
	s.tree(&out, entry.Path, "", entry.Page.ID, open)
	out.WriteString("</nav>")

	return out.String()
}

func (s *Site) breadcrumbs(entry Entry) string {
	var out strings.Builder
	out.WriteString(`<nav class="breadcrumbs" aria-label="Breadcrumbs"><ol><li>` +
		link(entry.Path, IndexFile, html.EscapeString(s.Title)) + `</li>`)
	for _, above := range s.ancestors(entry) {
		out.WriteString("<li>" + link(entry.Path, above.Path, label(above.Page)) + "</li>")
	}
	out.WriteString(`<li aria-current="page">` + label(entry.Page) + `</li></ol></nav>`)

	return out.String()
}

// document is a whole file of the site at path. Nothing in it may be fetched from anywhere but the zip.
func document(path string, title string, body string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src 'self' file: data:; style-src 'self' file: 'unsafe-inline'">
<title>` + html.EscapeString(title) + `</title>
<link rel="stylesheet" href="` + relative(path, StyleFile) + `">
</head>
<body>
` + body + `
</body>
</html>
`
}

// Index is the page a site is entered by
func (s *Site) Index() string {
	var out strings.Builder
	out.WriteString(`<main class="index"><h1>` + html.EscapeString(s.Title) + `</h1><nav class="tree" aria-label="Pages">`)
	s.tree(&out, IndexFile, "", "", nil)
	out.WriteString("</nav></main>")

	return document(IndexFile, s.Title, out.String())
}

// Document is the file of a page
func (s *Site) Document(entry Entry, page *thunderdome.WikiPage, data BlockData) (string, error) {
	body, err := s.renderBody(entry, page, data)
	if err != nil {
		return "", fmt.Errorf("render wiki page error: %w", err)
	}

	// the app lists the pages under a page below it when asked to, unless the page places the list itself
	if page.ShowChildren && !strings.Contains(page.BodyHTML, "{{children}}") {
		if below := (&pageRender{site: s, entry: entry, page: page}).subpages(); len(below) > 0 {
			var list strings.Builder
			if err := xhtml.Render(&list, below[0]); err != nil {
				return "", fmt.Errorf("render wiki subpages error: %w", err)
			}
			body += list.String() + "\n"
		}
	}

	var out strings.Builder
	out.WriteString(s.Nav(entry))
	out.WriteString("\n<main>\n" + s.breadcrumbs(entry) + "\n<article>\n" + s.cover(entry, page.Cover) + "<h1>")
	if page.Icon != "" {
		out.WriteString(`<span aria-hidden="true">` + html.EscapeString(page.Icon) + `</span> `)
	}
	out.WriteString(html.EscapeString(page.Title) + "</h1>\n")
	writeProperties(&out, page)
	out.WriteString(`<div class="body" dir="auto">` + "\n" + body + "</div>\n</article>\n</main>")

	return document(entry.Path, page.Title, out.String()), nil
}

// cover is what is across the top of a page: a colour, or an image of the wiki
func (s *Site) cover(entry Entry, cover string) string {
	if color, found := strings.CutPrefix(cover, "color:"); found {
		return `<div class="cover cover-` + html.EscapeString(color) + `"></div>` + "\n"
	}
	if found := fileSrc.FindStringSubmatch(cover); found != nil {
		if to, ok := s.Paths.Files[found[2]]; ok {
			return `<img class="cover" alt="" src="` + html.EscapeString(relative(entry.Path, to)) + `">` + "\n"
		}
	}

	return ""
}

// writeProperties writes what a page says about itself apart from its body
func writeProperties(out *strings.Builder, page *thunderdome.WikiPage) {
	props := Properties{Owner: page.OwnerName, ReviewBy: date(page.ReviewBy), Verification: page.Verification.Status}
	for _, wikiLabel := range page.Labels {
		props.Labels = append(props.Labels, wikiLabel.Name)
	}
	rows := props.rows()
	if decision := page.Decision; decision != nil {
		rows = append(rows, [2]string{"Decision", fmt.Sprintf("ADR-%d", decision.Number)},
			[2]string{"Decision status", capitalized(decision.Status)})
		if decision.DecidedOn != "" {
			rows = append(rows, [2]string{"Decided on", date(decision.DecidedOn)})
		}
	}
	if len(rows) == 0 {
		return
	}
	out.WriteString(`<table class="properties"><tbody>`)
	for _, row := range rows {
		fmt.Fprintf(out, "<tr><th>%s</th><td>%s</td></tr>", html.EscapeString(row[0]), html.EscapeString(row[1]))
	}
	out.WriteString("</tbody></table>\n")
}
