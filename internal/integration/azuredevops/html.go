package azuredevops

import (
	"html"
	"net/url"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// plainHTML makes text that has no markup safe to show, as paragraphs
func plainHTML(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}

	return "<p>" + strings.ReplaceAll(html.EscapeString(text), "\n", "<br>") + "</p>"
}

// portableHTML makes the HTML of a work item work away from Azure DevOps and in the editor here. Links become
// absolute, markup that has no use is dropped, and images become links to them.
func portableHTML(rendered string, site *url.URL) string {
	out, _ := rewriteHTML(rendered, site, false)

	return out
}

// imagesOf is portableHTML with the images that can be copied left in place, empty when there are none, and how many
// of them there are
func imagesOf(rendered string, site *url.URL) (string, int) {
	out, kept := rewriteHTML(rendered, site, true)
	if kept == 0 {
		return "", 0
	}

	return out, kept
}

func rewriteHTML(rendered string, site *url.URL, keepImages bool) (string, int) {
	if strings.TrimSpace(rendered) == "" {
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
	w := rewriter{site: site, keepImages: keepImages}
	w.rewrite(body, false)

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
	// kept counts the images left in place
	kept int
}

// rewrite goes through a node's children, inLink being set within a link
func (w *rewriter) rewrite(node *xhtml.Node, inLink bool) {
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		switch {
		case child.Type != xhtml.ElementNode:
		case child.DataAtom == atom.Script, child.DataAtom == atom.Style:
			node.RemoveChild(child)
		case child.DataAtom == atom.Img:
			w.replaceImage(node, child, inLink)
		case child.DataAtom == atom.A:
			href := attribute(child, "href")
			if strings.HasPrefix(href, "#") {
				// a link to a place in the text it was written in, which the text no longer is
				next = unwrap(node, child)
				break
			}
			setAttribute(child, "href", absolute(w.site, href))
			w.rewrite(child, true)
		default:
			w.rewrite(child, inLink)
		}
		child = next
	}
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

func (w *rewriter) replaceImage(parent *xhtml.Node, img *xhtml.Node, inLink bool) {
	source := absolute(w.site, attribute(img, "src"))

	if w.keepImages && source != "" && attachment(w.site, source) != "" {
		kept := &xhtml.Node{Type: xhtml.ElementNode, Data: "img", DataAtom: atom.Img, Attr: []xhtml.Attribute{
			{Key: "src", Val: source}, {Key: "alt", Val: attribute(img, "alt")},
		}}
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

// text is what an HTML field says without its markup, for the fields that are shown as text
func text(rendered string) string {
	if !strings.Contains(rendered, "<") {
		return html.UnescapeString(rendered)
	}
	tokens := xhtml.NewTokenizer(strings.NewReader(rendered))
	var out strings.Builder
	for {
		switch tokens.Next() {
		case xhtml.ErrorToken:
			return strings.Join(strings.Fields(out.String()), " ")
		case xhtml.TextToken:
			out.Write(tokens.Text())
			out.WriteByte(' ')
		}
	}
}
