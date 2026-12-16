package wikiexport

import (
	"fmt"
	"html"
	"path"
	"regexp"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
)

// What a wiki can be exported for. The Markdown one is the default, and keeps front matter for tools that read it.
const (
	TargetMarkdown   = ""
	TargetNotion     = "notion"
	TargetConfluence = "confluence"
)

// SummaryFile is what was left out, which goes in the zip beside the pages
const SummaryFile = "_export-summary.md"

// summaryName is SummaryFile as a page of that name would be placed
const summaryName = "_export-summary"

// ValidTarget says whether a wiki can be exported for it
func ValidTarget(target string) bool {
	return target == TargetMarkdown || target == TargetNotion || target == TargetConfluence
}

// Ext is what the files of pages end in
func Ext(target string) string {
	if target == TargetConfluence {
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
	return p.Owner == "" && len(p.Labels) == 0 && p.ReviewBy == "" && (p.Verification == "" || p.Verification == "unverified")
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
		out.WriteString("- **" + row[0] + ":** " + strings.NewReplacer("\n", " ", "\r", " ").Replace(row[1]) + "\n")
	}
	if !props.empty() {
		out.WriteString("\n")
	}

	return out.String()
}

// confluenceKinds says which of Confluence's panels a kind of callout becomes
var confluenceKinds = map[string]string{
	"note": "note", "info": "info", "tip": "tip", "success": "tip", "warning": "warning", "danger": "warning",
	"error": "warning", "caution": "warning",
}

// ConfluencePage writes the body of a page in Confluence's storage format, with the pages it links to named by title
// and the images and files it shows named as attachments. Properties come first as the page properties macro.
func ConfluencePage(body string, props Properties, paths Paths) (string, error) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := xhtml.ParseFragment(strings.NewReader(body), root)
	if err != nil {
		return "", fmt.Errorf("read wiki page error: %w", err)
	}
	for _, node := range nodes {
		root.AppendChild(node)
	}
	storage(root, paths)

	var out strings.Builder
	if !props.empty() {
		out.WriteString(`<ac:structured-macro ac:name="details"><ac:rich-text-body><table><tbody>`)
		for _, row := range props.rows() {
			out.WriteString("<tr><th>" + html.EscapeString(row[0]) + "</th><td>" + html.EscapeString(row[1]) + "</td></tr>")
		}
		out.WriteString(`</tbody></table></ac:rich-text-body></ac:structured-macro>`)
		out.WriteString("\n")
	}
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		if err := xhtml.Render(&out, child); err != nil {
			return "", fmt.Errorf("write wiki page error: %w", err)
		}
		out.WriteString("\n")
	}

	return out.String(), nil
}

func element(name string, attrs ...string) *xhtml.Node {
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: name}
	for i := 0; i+1 < len(attrs); i += 2 {
		node.Attr = append(node.Attr, xhtml.Attribute{Key: attrs[i], Val: attrs[i+1]})
	}

	return node
}

func text(value string) *xhtml.Node { return &xhtml.Node{Type: xhtml.TextNode, Data: value} }

// cdata is text written as it is, which a macro's body is
func cdata(value string) *xhtml.Node {
	return &xhtml.Node{Type: xhtml.RawNode, Data: "<![CDATA[" + strings.ReplaceAll(value, "]]>", "]]]]><![CDATA[>") + "]]>"}
}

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

func moveChildren(from *xhtml.Node, to *xhtml.Node) {
	for child := from.FirstChild; child != nil; child = from.FirstChild {
		from.RemoveChild(child)
		to.AppendChild(child)
	}
}

var (
	pageHref = regexp.MustCompile(`/wiki/(` + uuidPattern + `)(?:[#?].*)?$`)
	fileSrc  = regexp.MustCompile(`/api/[^"'\s]*?/wiki/(?:files|attachments)/(` + uuidPattern + `)`)
)

// storage turns what the editor writes into what Confluence stores, below the node
func storage(n *xhtml.Node, paths Paths) {
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		if child.Type == xhtml.ElementNode {
			storage(child, paths)
			replaceElement(child, paths)
		}
		child = next
	}
}

func replaceElement(n *xhtml.Node, paths Paths) {
	swap := func(with *xhtml.Node) {
		n.Parent.InsertBefore(with, n)
		n.Parent.RemoveChild(n)
	}
	switch n.DataAtom {
	case atom.Img:
		if found := fileSrc.FindStringSubmatch(attr(n, "src")); found != nil {
			if to, ok := paths.Files[found[1]]; ok {
				image := element("ac:image")
				image.AppendChild(element("ri:attachment", "ri:filename", path.Base(to)))
				swap(image)
			}
		}
	case atom.A:
		href := attr(n, "href")
		if found := pageHref.FindStringSubmatch(href); found != nil && !strings.Contains(href, "/wiki/files/") {
			title, ok := paths.Titles[found[1]]
			if !ok {
				// a page that isn't in the zip is left as the text it showed
				unwrapNode(n)
				return
			}
			link := element("ac:link")
			link.AppendChild(element("ri:page", "ri:content-title", title))
			label := element("ac:plain-text-link-body")
			label.AppendChild(cdata(textOf(n)))
			link.AppendChild(label)
			swap(link)

			return
		}
		if found := fileSrc.FindStringSubmatch(href); found != nil {
			if to, ok := paths.Files[found[1]]; ok {
				link := element("ac:link")
				link.AppendChild(element("ri:attachment", "ri:filename", path.Base(to)))
				label := element("ac:plain-text-link-body")
				label.AppendChild(cdata(textOf(n)))
				link.AppendChild(label)
				swap(link)
			}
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
			swap(paragraph)

			return
		}
		macro := element("ac:structured-macro", "ac:name", "code")
		if language := attr(n, "data-language"); language != "" {
			parameter := element("ac:parameter", "ac:name", "language")
			parameter.AppendChild(text(language))
			macro.AppendChild(parameter)
		}
		body := element("ac:plain-text-body")
		body.AppendChild(cdata(textOf(n)))
		macro.AppendChild(body)
		swap(macro)
	case atom.Blockquote:
		kind := attr(n, "data-callout")
		if kind == "" {
			return
		}
		name, ok := confluenceKinds[strings.ToLower(kind)]
		if !ok {
			name = "info"
		}
		macro := element("ac:structured-macro", "ac:name", name)
		body := element("ac:rich-text-body")
		moveChildren(n, body)
		macro.AppendChild(body)
		swap(macro)
	case atom.Details:
		macro := element("ac:structured-macro", "ac:name", "expand")
		body := element("ac:rich-text-body")
		for child := n.FirstChild; child != nil; child = n.FirstChild {
			n.RemoveChild(child)
			if child.DataAtom == atom.Summary {
				title := element("ac:parameter", "ac:name", "title")
				title.AppendChild(text(strings.TrimSpace(textOf(child))))
				macro.AppendChild(title)
				continue
			}
			body.AppendChild(child)
		}
		macro.AppendChild(body)
		swap(macro)
	case atom.Ul:
		if !isTaskList(n) {
			return
		}
		list := element("ac:task-list")
		for item := n.FirstChild; item != nil; item = item.NextSibling {
			if item.DataAtom != atom.Li {
				continue
			}
			status := "incomplete"
			if attr(item, "aria-checked") == "true" {
				status = "complete"
			}
			task := element("ac:task")
			state := element("ac:task-status")
			state.AppendChild(text(status))
			body := element("ac:task-body")
			moveChildren(item, body)
			task.AppendChild(state)
			task.AppendChild(body)
			list.AppendChild(task)
		}
		swap(list)
	}
}

func isTaskList(list *xhtml.Node) bool {
	found := false
	for item := list.FirstChild; item != nil; item = item.NextSibling {
		if item.DataAtom != atom.Li {
			continue
		}
		if attr(item, "role") != "checkbox" {
			return false
		}
		found = true
	}

	return found
}

func unwrapNode(n *xhtml.Node) {
	for child := n.FirstChild; child != nil; child = n.FirstChild {
		n.RemoveChild(child)
		n.Parent.InsertBefore(child, n)
	}
	n.Parent.RemoveChild(n)
}

// Note is something a page had that the export doesn't carry
type Note struct {
	Page string
	What string
}

// Summary says in Markdown what the export carries and what it leaves out, by page where it is by page
func Summary(target string, notes []Note) string {
	var out strings.Builder
	tool := "Notion"
	if target == TargetConfluence {
		tool = "Confluence"
	}
	out.WriteString("# Export for " + tool + "\n\n## Carried over\n\n")
	if target == TargetConfluence {
		out.WriteString("- Each page's body as Confluence storage format, in folders that follow the page tree\n" +
			"- Tables, task lists, code blocks, callouts and toggles as the Confluence macros that match them\n" +
			"- Links between pages by title, and images and files as attachments (in the `_assets` folder)\n" +
			"- Owner, labels, review date and verification as a page properties table at the top of each page\n")
	} else {
		out.WriteString("- Each page as Markdown, in folders that follow the page tree, its title as the first heading\n" +
			"- Tables, task lists, code blocks and links between pages, and images and files in the `_assets` folder\n" +
			"- Owner, labels, review date and verification as a list under each title\n")
	}
	out.WriteString("\n## Left out\n\n" +
		"- Comments, version history, watchers and public links\n" +
		"- Page restrictions, and any page the person exporting couldn't read\n" +
		"- Covers, and the look of each page\n" +
		"- Embeds, which are kept as their links\n")
	if len(notes) == 0 {
		return out.String()
	}
	out.WriteString("\n## Pages with something left out\n\n")
	for _, note := range notes {
		out.WriteString("- " + strings.Join(strings.Fields(note.Page), " ") + ": " + note.What + "\n")
	}

	return out.String()
}
