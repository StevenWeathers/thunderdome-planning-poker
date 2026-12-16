package wikiimport

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Rewrite follows the images and links of a page that is already written as the rich text editor holds it, and leaves
// the rest as it is. What it returns still has to be sanitized.
func Rewrite(source string, links Links) (string, error) {
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(source), body)
	if err != nil {
		return "", fmt.Errorf("read page error: %w", err)
	}
	for _, node := range nodes {
		body.AppendChild(node)
	}
	follow(body, links, 0)

	var out strings.Builder
	for child := body.FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&out, child); err != nil {
			return "", fmt.Errorf("write page error: %w", err)
		}
	}

	return out.String(), nil
}

func follow(n *html.Node, links Links, depth int) {
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		if depth < maxDepth {
			follow(child, links, depth+1)
		}
		switch child.DataAtom {
		case atom.Img:
			if src, ok := links.Image(attr(child, "src")); ok {
				setAttr(child, "src", src)
			} else {
				n.RemoveChild(child)
			}
		case atom.A:
			if href, ok := links.Link(attr(child, "href")); ok {
				setAttr(child, "href", href)
			} else {
				// what the link said stays, without leading anywhere
				for inner := child.FirstChild; inner != nil; inner = child.FirstChild {
					child.RemoveChild(inner)
					n.InsertBefore(inner, child)
				}
				n.RemoveChild(child)
			}
		}
		child = next
	}
	// what held only an image that was left out
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		if child.DataAtom == atom.P && child.FirstChild == nil {
			n.RemoveChild(child)
		}
		child = next
	}
}

func setAttr(n *html.Node, name string, value string) {
	for i := range n.Attr {
		if n.Attr[i].Key == name {
			n.Attr[i].Val = value
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: name, Val: value})
}
