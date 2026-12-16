// Package wikiimport reads pages written in other tools and writes their bodies as a wiki page's rich text
package wikiimport

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Links says where what a page points to has gone, which is asked as the page is converted
type Links struct {
	// Image gives the address an image now has, false when it couldn't be brought across
	Image func(src string) (string, bool)
	// Link gives the address a link now has, false when it leads nowhere that can be followed
	Link func(href string) (string, bool)
}

// maxDepth is how deeply elements are followed, deeper ones are kept as their text
const maxDepth = 60

var (
	// what Confluence's panels point out, by the class that names them, as the kinds of callout
	calloutKinds = map[string]string{
		"confluence-information-macro-information": "note",
		"confluence-information-macro-tip":         "tip",
		"confluence-information-macro-note":        "warning",
		"confluence-information-macro-warning":     "caution",
	}
	// what is Confluence's own furniture, and says nothing of the page
	furniture = []string{"page-metadata", "toc-macro", "confluence-information-macro-icon", "expand-control",
		"aui-icon", "hidden", "plugin_attachments_container"}
	// what the editor holds, which is kept with only the attributes it reads
	kept = map[atom.Atom]bool{
		atom.P: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
		atom.Ul: true, atom.Ol: true, atom.Li: true, atom.Blockquote: true, atom.Br: true, atom.Hr: true,
		atom.Table: true, atom.Thead: true, atom.Tbody: true, atom.Tr: true, atom.Th: true, atom.Td: true,
		atom.Strong: true, atom.B: true, atom.Em: true, atom.I: true, atom.U: true, atom.S: true, atom.Del: true,
		atom.Sub: true, atom.Sup: true, atom.Code: true, atom.Details: true, atom.Summary: true,
	}
)

// Convert writes the HTML of a page's content, as Confluence shows it, as the rich text of a wiki page. What it
// returns still has to be sanitized.
func Convert(source string, links Links) (string, error) {
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(source), body)
	if err != nil {
		return "", fmt.Errorf("read page error: %w", err)
	}

	converted := element(atom.Body)
	for _, node := range nodes {
		appendAll(converted, convert(node, links, 0))
	}
	paragraphs(converted)

	var out strings.Builder
	for child := converted.FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&out, child); err != nil {
			return "", fmt.Errorf("write page error: %w", err)
		}
	}

	return out.String(), nil
}

// convert gives what stands for an element in the wiki, which may be nothing, or what was inside it
func convert(n *html.Node, links Links, depth int) []*html.Node {
	if n.Type == html.TextNode {
		return []*html.Node{{Type: html.TextNode, Data: n.Data}}
	}
	if n.Type != html.ElementNode {
		return nil
	}
	classes := strings.Fields(attr(n, "class"))
	if n.DataAtom == atom.Script || n.DataAtom == atom.Style || n.DataAtom == atom.Colgroup ||
		slices.ContainsFunc(classes, func(c string) bool { return slices.Contains(furniture, c) }) {
		return nil
	}
	if depth >= maxDepth {
		return []*html.Node{{Type: html.TextNode, Data: text(n)}}
	}
	children := func(from *html.Node) []*html.Node {
		out := make([]*html.Node, 0)
		for child := from.FirstChild; child != nil; child = child.NextSibling {
			out = append(out, convert(child, links, depth+1)...)
		}
		return out
	}

	switch {
	case n.DataAtom == atom.Div && slices.Contains(classes, "confluence-information-macro"):
		return []*html.Node{callout(n, classes, children)}
	case n.DataAtom == atom.Div && slices.Contains(classes, "expand-container"):
		return []*html.Node{toggle(n, children)}
	case n.DataAtom == atom.Aside || (n.DataAtom == atom.Figure && slices.Contains(classes, "callout")):
		// Notion's callouts
		quote := with(element(atom.Blockquote, html.Attribute{Key: "data-callout", Val: "note"}), children(n))
		paragraphs(quote)
		alone(quote)
		return []*html.Node{quote}
	case n.DataAtom == atom.Pre:
		return []*html.Node{codeBlock(n)}
	case n.DataAtom == atom.Img:
		return image(n, links)
	case n.DataAtom == atom.A:
		if href, ok := links.Link(attr(n, "href")); ok {
			return []*html.Node{with(element(atom.A, html.Attribute{Key: "href", Val: href}), children(n))}
		}
		return children(n)
	case n.DataAtom == atom.Li && n.Parent != nil && slices.Contains(strings.Fields(attr(n.Parent, "class")),
		"inline-task-list"):
		ticked := "false"
		if slices.Contains(classes, "checked") {
			ticked = "true"
		}
		return []*html.Node{with(element(atom.Li, html.Attribute{Key: "role", Val: "checkbox"},
			html.Attribute{Key: "tabindex", Val: "-1"}, html.Attribute{Key: "aria-checked", Val: ticked}), children(n))}
	case n.DataAtom == atom.Div:
		// a box of its own, whose words are a paragraph once the box is gone
		box := with(element(atom.Div), children(n))
		paragraphs(box)
		return take(box)
	case kept[n.DataAtom]:
		out := element(n.DataAtom)
		for _, a := range n.Attr {
			if a.Key == "colspan" || a.Key == "rowspan" {
				out.Attr = append(out.Attr, a)
			}
		}
		return []*html.Node{with(out, children(n))}
	}

	return children(n)
}

// callout writes one of Confluence's information panels as a quote that says what kind it is
func callout(n *html.Node, classes []string, children func(*html.Node) []*html.Node) *html.Node {
	kind := "note"
	for _, class := range classes {
		if found, ok := calloutKinds[class]; ok {
			kind = found
		}
	}
	quote := element(atom.Blockquote, html.Attribute{Key: "data-callout", Val: kind})
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != html.ElementNode {
			continue
		}
		if hasClass(child, "title") {
			title := with(element(atom.Strong), children(child))
			quote.AppendChild(with(element(atom.P), []*html.Node{title}))
			continue
		}
		if hasClass(child, "confluence-information-macro-body") {
			appendAll(quote, children(child))
		}
	}
	paragraphs(quote)
	alone(quote)

	return quote
}

// toggle writes a section that folds away as one of the editor's
func toggle(n *html.Node, children func(*html.Node) []*html.Node) *html.Node {
	title := find(n, "expand-control-text")
	summary := element(atom.Summary)
	if title != nil {
		appendAll(summary, []*html.Node{{Type: html.TextNode, Data: strings.TrimSpace(text(title))}})
	}
	details := with(element(atom.Details), []*html.Node{summary})
	if content := find(n, "expand-content"); content != nil {
		body := with(element(atom.Div), children(content))
		paragraphs(body)
		appendAll(details, take(body))
	}

	return details
}

// codeBlock keeps a block of code as its text alone, naming the language it was highlighted as
func codeBlock(n *html.Node) *html.Node {
	pre := element(atom.Pre)
	for setting := range strings.SplitSeq(attr(n, "data-syntaxhighlighter-params"), ";") {
		name, value, _ := strings.Cut(setting, ":")
		if strings.TrimSpace(name) == "brush" {
			pre.Attr = []html.Attribute{{Key: "data-language", Val: strings.TrimSpace(value)}}
		}
	}
	content := text(n)
	// reading HTML drops a line break that opens a pre
	if strings.HasPrefix(content, "\n") {
		content = "\n" + content
	}
	pre.AppendChild(&html.Node{Type: html.TextNode, Data: content})

	return pre
}

func image(n *html.Node, links Links) []*html.Node {
	// an emoticon is a picture of a character, which is kept as the character
	if hasClass(n, "emoticon") {
		if fallback := attr(n, "data-emoji-fallback"); fallback != "" && !strings.HasPrefix(fallback, ":") {
			return []*html.Node{{Type: html.TextNode, Data: fallback}}
		}
		return []*html.Node{{Type: html.TextNode, Data: attr(n, "alt")}}
	}
	src, ok := links.Image(attr(n, "src"))
	if !ok {
		return nil
	}
	out := element(atom.Img, html.Attribute{Key: "src", Val: src}, html.Attribute{Key: "alt", Val: attr(n, "alt")})
	if width := attr(n, "width"); width != "" {
		out.Attr = append(out.Attr, html.Attribute{Key: "width", Val: width})
	}

	return []*html.Node{out}
}

// paragraphs puts the words and formatting that stand among blocks into paragraphs of their own
func paragraphs(parent *html.Node) {
	var open *html.Node
	for child := parent.FirstChild; child != nil; {
		next := child.NextSibling
		switch {
		case isBlock(child):
			open = nil
		case open == nil && child.Type == html.TextNode && strings.TrimSpace(child.Data) == "":
			parent.RemoveChild(child)
		default:
			if open == nil {
				open = element(atom.P)
				parent.InsertBefore(open, child)
			}
			parent.RemoveChild(child)
			open.AppendChild(child)
		}
		child = next
	}
}

// alone takes the paragraph from around a quote's only words, which the editor holds as the quote's own
func alone(quote *html.Node) {
	only := quote.FirstChild
	if only != nil && only.NextSibling == nil && only.DataAtom == atom.P {
		quote.RemoveChild(only)
		appendAll(quote, take(only))
	}
}

func isBlock(n *html.Node) bool {
	switch n.DataAtom {
	case atom.P, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Ul, atom.Ol, atom.Blockquote, atom.Pre,
		atom.Table, atom.Hr, atom.Details:
		return true
	}

	return false
}

func element(tag atom.Atom, attrs ...html.Attribute) *html.Node {
	return &html.Node{Type: html.ElementNode, DataAtom: tag, Data: tag.String(), Attr: attrs}
}

func with(parent *html.Node, children []*html.Node) *html.Node {
	appendAll(parent, children)
	return parent
}

func appendAll(parent *html.Node, children []*html.Node) {
	for _, child := range children {
		parent.AppendChild(child)
	}
}

// take removes what is inside an element, and gives it
func take(parent *html.Node) []*html.Node {
	out := make([]*html.Node, 0)
	for parent.FirstChild != nil {
		child := parent.FirstChild
		parent.RemoveChild(child)
		out = append(out, child)
	}

	return out
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}

	return ""
}

func hasClass(n *html.Node, class string) bool {
	return slices.Contains(strings.Fields(attr(n, "class")), class)
}

// find gets the first element inside with the class
func find(n *html.Node, class string) *html.Node {
	for child := range n.Descendants() {
		if child.Type == html.ElementNode && hasClass(child, class) {
			return child
		}
	}

	return nil
}

// text is the words of an element and those inside it
func text(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var out strings.Builder
	for child := range n.Descendants() {
		switch {
		case child.Type == html.TextNode:
			out.WriteString(child.Data)
		case child.DataAtom == atom.Br:
			out.WriteByte('\n')
		}
	}

	return out.String()
}
