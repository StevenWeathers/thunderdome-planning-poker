package wikiexport

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// What a wiki can be exported for. The Markdown one is the default, and keeps front matter for tools that read it.
const (
	TargetMarkdown   = ""
	TargetNotion     = "notion"
	TargetConfluence = "confluence"
)

// SummaryFile is what was left out of an export for Notion, which goes in the zip beside the pages
const SummaryFile = "_export-summary.md"

// summaryName is SummaryFile as a page of that name would be placed
const summaryName = "_export-summary"

// ConfluenceSummaryTitle is the page of an export for Confluence that says what was left out. Confluence's importer
// makes a page of each file, so it is one.
const ConfluenceSummaryTitle = "Export summary"

// ValidTarget says whether a wiki can be exported for it
func ValidTarget(target string) bool {
	return target == TargetMarkdown || target == TargetNotion || target == TargetConfluence || target == TargetHTML
}

// Ext is what the files of pages end in
func Ext(target string) string {
	if target == TargetConfluence || target == TargetHTML {
		return ".html"
	}

	return ".md"
}

// Properties are what a page says about itself apart from its body, which neither tool has a place for in a file
type Properties struct {
	Owner        string
	Labels       []string
	ReviewBy     string
	Verification string
}

func (p Properties) empty() bool {
	return len(p.rows()) == 0
}

func (p Properties) rows() [][2]string {
	var rows [][2]string
	if p.Owner != "" {
		rows = append(rows, [2]string{"Owner", p.Owner})
	}
	if len(p.Labels) > 0 {
		rows = append(rows, [2]string{"Labels", strings.Join(p.Labels, ", ")})
	}
	if p.ReviewBy != "" {
		rows = append(rows, [2]string{"Review by", p.ReviewBy})
	}
	if p.Verification != "" && p.Verification != "unverified" {
		rows = append(rows, [2]string{"Verification", p.Verification})
	}

	return rows
}

// NotionHeading begins a page's Markdown, as Notion takes the first heading for its title and reads no front matter.
// The properties follow it as a list.
func NotionHeading(title string, icon string, props Properties) string {
	var out strings.Builder
	out.WriteString("# ")
	if icon != "" {
		out.WriteString(icon + " ")
	}
	out.WriteString(strings.Join(strings.Fields(title), " ") + "\n\n")
	for _, row := range props.rows() {
		fmt.Fprintf(&out, "- **%s:** %s\n", row[0], strings.NewReplacer("\n", " ", "\r", " ").Replace(row[1]))
	}
	if !props.empty() {
		out.WriteString("\n")
	}

	return out.String()
}

// LayoutConfluence puts the pages of a wiki, or a page and those below it, in the folder Confluence's HTML importer
// reads as a space: a file for each page named by its title, with no folders for the tree, which the importer has no
// way to read. Pages come in the order of the tree, and the second of two sharing a title is numbered. The
// summary's title is kept free.
func LayoutConfluence(pages []*thunderdome.WikiPageSummary, rootID string, space string) []Entry {
	ordered := LayoutAs(pages, rootID, ".html")
	taken := map[string]bool{strings.ToLower(ConfluenceSummaryTitle): true}
	entries := make([]Entry, 0, len(ordered))
	for _, entry := range ordered {
		base := name(entry.Page.Title)
		unique := base
		for number := 2; taken[strings.ToLower(unique)]; number++ {
			unique = fmt.Sprintf("%s (%d)", base, number)
		}
		taken[strings.ToLower(unique)] = true
		entries = append(entries, Entry{Page: entry.Page, Path: space + "/" + unique + ".html"})
	}

	return entries
}

// SpaceName is the folder the pages of an export for Confluence are in, which becomes the name of its space
func SpaceName(title string) string {
	return name(title)
}

// MediaDir is the folder that holds the images of the page in the file at pagePath, as the importer looks for it
func MediaDir(pagePath string) string {
	return strings.TrimSuffix(pagePath, ".html")
}

// ConfluenceResult is a page written for Confluence's importer
type ConfluenceResult struct {
	HTML string
	// Images are the IDs of the images the page shows, which go in a folder named like the page
	Images []string
	// Files and PageLinks are how many links to files and to other pages were left as their text
	Files     int
	PageLinks int

	dir string
}

var (
	pageHref = regexp.MustCompile(`/wiki/(` + uuidPattern + `)(?:[#?].*)?$`)
	fileSrc  = regexp.MustCompile(`/api/[^"'\s]*?/wiki/(files|attachments)/(` + uuidPattern + `)`)
)

// ConfluencePage writes the body of a page as the plain HTML Confluence's importer reads, with what it can't read
// written as what it can: images point at the page's folder, task lists and toggles are text, and links to other
// pages and to files are left as their text, as it has nothing to link them to. images says the file name of each
// image, by ID, and dir the folder they are in. Properties come first as a table.
func ConfluencePage(body string, props Properties, dir string, images map[string]string) (ConfluenceResult, error) {
	result := ConfluenceResult{dir: url.PathEscape(dir)}
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := xhtml.ParseFragment(strings.NewReader(body), root)
	if err != nil {
		return result, fmt.Errorf("read wiki page error: %w", err)
	}
	for _, node := range nodes {
		root.AppendChild(node)
	}
	plain(root, images, &result, make(map[string]bool))

	var out strings.Builder
	if !props.empty() {
		out.WriteString("<table><tbody>")
		for _, row := range props.rows() {
			fmt.Fprintf(&out, "<tr><th>%s</th><td>%s</td></tr>", html.EscapeString(row[0]), html.EscapeString(row[1]))
		}
		out.WriteString("</tbody></table>\n")
	}
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		if err := xhtml.Render(&out, child); err != nil {
			return result, fmt.Errorf("write wiki page error: %w", err)
		}
		out.WriteString("\n")
	}
	result.HTML = out.String()

	return result, nil
}

func element(name string, attrs ...string) *xhtml.Node {
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: name, DataAtom: atom.Lookup([]byte(name))}
	for i := 0; i+1 < len(attrs); i += 2 {
		node.Attr = append(node.Attr, xhtml.Attribute{Key: attrs[i], Val: attrs[i+1]})
	}

	return node
}

func text(value string) *xhtml.Node { return &xhtml.Node{Type: xhtml.TextNode, Data: value} }

func attr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

func textOf(n *xhtml.Node) string {
	if n.Type == xhtml.TextNode {
		return n.Data
	}
	var out strings.Builder
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		out.WriteString(textOf(child))
	}

	return out.String()
}

func unwrapNode(n *xhtml.Node) {
	for child := n.FirstChild; child != nil; child = n.FirstChild {
		n.RemoveChild(child)
		n.Parent.InsertBefore(child, n)
	}
	n.Parent.RemoveChild(n)
}

// plain turns what the editor writes into what the importer reads, below the node
func plain(n *xhtml.Node, images map[string]string, result *ConfluenceResult, seen map[string]bool) {
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		if child.Type == xhtml.ElementNode {
			plain(child, images, result, seen)
			plainElement(child, images, result, seen)
		}
		child = next
	}
}

func plainElement(n *xhtml.Node, images map[string]string, result *ConfluenceResult, seen map[string]bool) {
	switch n.DataAtom {
	case atom.Img:
		found := fileSrc.FindStringSubmatch(attr(n, "src"))
		if found == nil {
			return
		}
		id := found[2]
		file, ok := images[id]
		if !ok {
			return
		}
		if !seen[id] {
			seen[id] = true
			result.Images = append(result.Images, id)
		}
		n.Attr = []xhtml.Attribute{{Key: "src", Val: result.dir + "/" + url.PathEscape(file)}, {Key: "alt", Val: attr(n, "alt")}}
	case atom.A:
		href := attr(n, "href")
		switch {
		case fileSrc.MatchString(href):
			result.Files++
			unwrapNode(n)
		case pageHref.MatchString(href):
			result.PageLinks++
			unwrapNode(n)
		}
	case atom.Span:
		if attr(n, "data-mention") != "" {
			unwrapNode(n)
		}
	case atom.Pre:
		if attr(n, "data-language") == embed.Language {
			link := strings.TrimSpace(strings.SplitN(strings.TrimSpace(textOf(n)), "\n", 2)[0])
			paragraph := element("p")
			if link != "" {
				anchor := element("a", "href", link)
				anchor.AppendChild(text(link))
				paragraph.AppendChild(anchor)
			}
			n.Parent.InsertBefore(paragraph, n)
			n.Parent.RemoveChild(n)
		}
	case atom.Li:
		if attr(n, "role") == "checkbox" {
			box := "☐ "
			if attr(n, "aria-checked") == "true" {
				box = "☑ "
			}
			n.InsertBefore(text(box), n.FirstChild)
		}
	case atom.Details:
		// a toggle has no equivalent, so its title is a line above what it holds
		for child := n.FirstChild; child != nil; child = n.FirstChild {
			n.RemoveChild(child)
			if child.DataAtom == atom.Summary {
				title := element("p")
				strong := element("strong")
				strong.AppendChild(text(strings.TrimSpace(textOf(child))))
				title.AppendChild(strong)
				child = title
			}
			n.Parent.InsertBefore(child, n)
		}
		n.Parent.RemoveChild(n)
	}
}

// Note is something a page had that the export doesn't carry
type Note struct {
	Page string
	What string
}

func summaryText(target string, notes []Note) (carried []string, left []string, pages []string) {
	if target == TargetConfluence {
		carried = []string{
			"Each page as a file of HTML named by its title, in one folder, which Confluence's HTML importer makes a space of",
			"Headings, lists, tables, quotes, code, links and images, with each page's images in a folder named like it",
			"Owner, labels, review date and verification as a table at the top of each page",
		}
		left = []string{
			"The page tree: the importer reads no folders, so every page is at the top of the space",
			"Links between pages, and links to files, which are left as their text",
			"Files, which the importer ignores",
			"Task lists and toggles, which are text, and callouts, which are quotes",
			"Comments, version history, watchers and public links",
			"Page restrictions, and any page the person exporting couldn't read",
			"Covers, and the look of each page",
			"Embeds, which are kept as their links",
		}
	} else {
		carried = []string{
			"Each page as Markdown, in folders that follow the page tree, its title as the first heading",
			"Tables, task lists, code blocks and links between pages, and images and files in the `_assets` folder",
			"Owner, labels, review date and verification as a list under each title",
		}
		left = []string{
			"Comments, version history, watchers and public links",
			"Page restrictions, and any page the person exporting couldn't read",
			"Covers, and the look of each page",
			"Embeds, which are kept as their links",
		}
	}
	for _, note := range notes {
		pages = append(pages, strings.Join(strings.Fields(note.Page), " ")+": "+note.What)
	}

	return carried, left, pages
}

// Summary says in Markdown what the export for Notion carries and what it leaves out, by page where it is by page
func Summary(target string, notes []Note) string {
	carried, left, pages := summaryText(target, notes)
	var out strings.Builder
	out.WriteString("# Export for Notion\n\n## Carried over\n\n")
	for _, line := range carried {
		out.WriteString("- " + line + "\n")
	}
	out.WriteString("\n## Left out\n\n")
	for _, line := range left {
		out.WriteString("- " + line + "\n")
	}
	if len(pages) > 0 {
		out.WriteString("\n## Pages with something left out\n\n")
		for _, line := range pages {
			out.WriteString("- " + line + "\n")
		}
	}

	return out.String()
}

// SummaryHTML is Summary for Confluence, a page of the space
func SummaryHTML(notes []Note) string {
	carried, left, pages := summaryText(TargetConfluence, notes)
	var out strings.Builder
	list := func(heading string, lines []string) {
		fmt.Fprintf(&out, "<h2>%s</h2>\n<ul>\n", html.EscapeString(heading))
		for _, line := range lines {
			fmt.Fprintf(&out, "<li>%s</li>\n", html.EscapeString(line))
		}
		out.WriteString("</ul>\n")
	}
	list("Carried over", carried)
	list("Left out", left)
	if len(pages) > 0 {
		list("Pages with something left out", pages)
	}

	return out.String()
}
