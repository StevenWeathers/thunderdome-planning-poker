package linear

import (
	"html"
	"net/url"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// bodyHTML is a text as HTML: the rendering of markdown, or the markdown as plain paragraphs where there is none
func bodyHTML(rendered string, markdown string) string {
	if strings.TrimSpace(rendered) != "" {
		return rendered
	}
	text := strings.TrimSpace(markdown)
	if text == "" {
		return ""
	}

	return "<p>" + strings.ReplaceAll(html.EscapeString(text), "\n", "<br>") + "</p>"
}

// portableHTML makes rendered HTML work away from Linear and in the editor here. Links become absolute,
// markup the editor has no use for is dropped, and images become links to them.
func portableHTML(rendered string, web string, copyOK func(string) bool) string {
	out, _ := rewriteHTML(rendered, web, false, copyOK)

	return out
}

// imagesOf is portableHTML with the images that can be copied left in place, empty when there are none, and how many
// of them there are
func imagesOf(rendered string, web string, copyOK func(string) bool) (string, int) {
	out, kept := rewriteHTML(rendered, web, true, copyOK)
	if kept == 0 {
		return "", 0
	}

	return out, kept
}

func rewriteHTML(rendered string, web string, keepImages bool, copyOK func(string) bool) (string, int) {
	if rendered == "" {
		return "", 0
	}
	site, err := url.Parse(web)
	if err != nil {
		return "", 0
	}
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := xhtml.ParseFragment(strings.NewReader(rendered), body)
	if err != nil {
		return "", 0
	}
	for _, node := range nodes {
		body.AppendChild(node)
	}
	w := rewriter{site: site, keepImages: keepImages, copyOK: copyOK}
	w.rewrite(body, "", false)

	var out strings.Builder
	for node := body.FirstChild; node != nil; node = node.NextSibling {
		if err := xhtml.Render(&out, node); err != nil {
			return "", 0
		}
	}

	return out.String(), w.kept
}

type rewriter struct {
	site       *url.URL
	keepImages bool
	// copyOK says whether an image is one that may be copied
	copyOK func(address string) bool
	// kept counts the images left in place
	kept int
}

// rewrite goes through a node's children. linkHref is the address of the link they are in, if any.
func (w *rewriter) rewrite(node *xhtml.Node, linkHref string, inLink bool) {
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		switch {
		case child.Type != xhtml.ElementNode:
		case isDecoration(child):
			node.RemoveChild(child)
		case child.DataAtom == atom.Img:
			w.replaceImage(node, child, linkHref, inLink)
		case child.Data == "gl-emoji" || child.DataAtom == atom.Details:
			// the emoji is the text inside it, and the rest only wrap what is worth keeping
			next = unwrap(node, child)
		case child.DataAtom == atom.Summary:
			next = headline(node, child)
		case child.DataAtom == atom.Input:
			node.InsertBefore(&xhtml.Node{Type: xhtml.TextNode, Data: checkbox(child)}, child)
			node.RemoveChild(child)
			// a space comes after the box, and so does the mark that takes its place
			if next != nil && next.Type == xhtml.TextNode {
				next.Data = strings.TrimLeft(next.Data, " \t\n")
			}
		case child.DataAtom == atom.A:
			href := attribute(child, "href")
			if strings.HasPrefix(href, "#") {
				// a link to a place in the text it was written in, which the text no longer is
				next = unwrap(node, child)
				break
			}
			href = absolute(w.site, href)
			setAttribute(child, "href", href)
			w.rewrite(child, href, true)
		default:
			w.rewrite(child, linkHref, inLink)
		}
		child = next
	}
}

// isDecoration is what markup adds around text for a page of its own: copy buttons, icons and the permalinks of headings
func isDecoration(node *xhtml.Node) bool {
	switch {
	case node.Data == "clipboard-copy", node.DataAtom == atom.Svg, node.DataAtom == atom.Script, node.DataAtom == atom.Style:
		return true
	case hasClass(node, "zeroclipboard-container"), hasClass(node, "anchor") && node.DataAtom == atom.A:
		return true
	}

	return false
}

// unwrap puts a node's children in its place, returning where to go on from: the first of them, which still need
// rewriting
func unwrap(parent *xhtml.Node, node *xhtml.Node) *xhtml.Node {
	next := node.NextSibling
	first := node.FirstChild
	for node.FirstChild != nil {
		child := node.FirstChild
		node.RemoveChild(child)
		parent.InsertBefore(child, node)
	}
	parent.RemoveChild(node)
	if first != nil {
		return first
	}

	return next
}

// headline turns the summary of a details element into a bold paragraph, as the editor has nothing to fold
func headline(parent *xhtml.Node, summary *xhtml.Node) *xhtml.Node {
	next := summary.NextSibling
	bold := &xhtml.Node{Type: xhtml.ElementNode, Data: "strong", DataAtom: atom.Strong}
	for summary.FirstChild != nil {
		child := summary.FirstChild
		summary.RemoveChild(child)
		bold.AppendChild(child)
	}
	paragraph := &xhtml.Node{Type: xhtml.ElementNode, Data: "p", DataAtom: atom.P}
	paragraph.AppendChild(bold)
	parent.InsertBefore(paragraph, summary)
	parent.RemoveChild(summary)

	return next
}

// checkbox says whether a task list item is done, as text
func checkbox(input *xhtml.Node) string {
	if attribute(input, "type") != "checkbox" {
		return ""
	}
	for _, a := range input.Attr {
		if a.Key == "checked" {
			return "☑ "
		}
	}

	return "☐ "
}

func (w *rewriter) replaceImage(parent *xhtml.Node, img *xhtml.Node, linkHref string, inLink bool) {
	// emoji and the like are decoration, not worth a link
	if hasClass(img, "emoji") {
		parent.RemoveChild(img)
		return
	}
	// images of other sites may be shown through a proxy, where the address they have is on the
	// side, and loads its own lazily, with a placeholder as the source
	source := attribute(img, "data-canonical-src")
	if source == "" {
		source = attribute(img, "data-src")
	}
	if source == "" || strings.HasPrefix(source, "data:") {
		source = attribute(img, "src")
	}
	source = absolute(w.site, source)

	if w.keepImages && source != "" && w.canCopy(source) {
		kept := &xhtml.Node{Type: xhtml.ElementNode, Data: "img", DataAtom: atom.Img, Attr: []xhtml.Attribute{
			{Key: "src", Val: source}, {Key: "alt", Val: attribute(img, "alt")},
		}}
		if linkHref != "" && w.canCopy(linkHref) {
			kept.Attr = append(kept.Attr, xhtml.Attribute{Key: "data-full", Val: linkHref})
		}
		parent.InsertBefore(kept, img)
		parent.RemoveChild(img)
		w.kept++
		return
	}

	defer parent.RemoveChild(img)
	label := attribute(img, "alt")
	if label == "" {
		label = attribute(img, "title")
	}
	if label == "" {
		label = "image"
	}
	text := &xhtml.Node{Type: xhtml.TextNode, Data: label}
	// links can't be nested
	if inLink || source == "" {
		parent.InsertBefore(text, img)
		return
	}
	link := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "a", DataAtom: atom.A, Attr: []xhtml.Attribute{{Key: "href", Val: source}},
	}
	link.AppendChild(text)
	parent.InsertBefore(link, img)
}

func attribute(node *xhtml.Node, key string) string {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

func setAttribute(node *xhtml.Node, key string, value string) {
	for i, a := range node.Attr {
		if a.Key == key {
			node.Attr[i].Val = value
			return
		}
	}
}

func hasClass(node *xhtml.Node, class string) bool {
	for _, c := range strings.Fields(attribute(node, "class")) {
		if c == class {
			return true
		}
	}

	return false
}

// absolute resolves an address against the site's, empty when it isn't a web or mail address
func absolute(base *url.URL, address string) string {
	if address == "" {
		return ""
	}
	ref, err := url.Parse(address)
	if err != nil {
		return ""
	}
	resolved := base.ResolveReference(ref)
	if resolved.Scheme != "http" && resolved.Scheme != "https" && resolved.Scheme != "mailto" {
		return ""
	}

	return resolved.String()
}

func (w *rewriter) canCopy(address string) bool {
	return w.copyOK != nil && w.copyOK(address)
}
