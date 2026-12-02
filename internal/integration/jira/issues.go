package jira

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira/download"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// keys are placed in a query, so nothing but a key is let through
var issueKey = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}-[0-9]{1,18}$`)

// Search returns a page of the issues matching a JQL query
func (c *client) Search(ctx context.Context, query string, cursor string) (thunderdome.IssuePage, error) {
	jira, err := c.open(ctx)
	if err != nil {
		return thunderdome.IssuePage{}, err
	}
	issues, next, err := jira.Issues(ctx, query, thunderdome.ImportMaxIssues, cursor, false)
	if err != nil {
		return thunderdome.IssuePage{}, translate(err)
	}
	for i := range issues {
		issues[i].URL = c.browseURL(issues[i].Key)
	}

	return thunderdome.IssuePage{Issues: issues, NextCursor: next}, nil
}

// Get fetches issues by key with their descriptions, in the order asked for
func (c *client) Get(ctx context.Context, keys []string) ([]thunderdome.ExternalIssue, error) {
	quoted := make([]string, 0, len(keys))
	for _, key := range keys {
		if !issueKey.MatchString(key) {
			return nil, thunderdome.ErrIssueSelectionInvalid
		}
		quoted = append(quoted, `"`+key+`"`)
	}

	jira, err := c.open(ctx)
	if err != nil {
		return nil, err
	}
	jql := fmt.Sprintf("key in (%s)", strings.Join(quoted, ","))

	issues := make([]thunderdome.ExternalIssue, 0, len(keys))
	cursor := ""
	// Jira may answer with fewer than asked for, though never with more pages than there are keys
	for range keys {
		page, next, err := jira.Issues(ctx, jql, len(keys), cursor, true)
		if err != nil {
			return nil, translate(err)
		}
		issues = append(issues, page...)
		if next == "" || next == cursor || len(page) == 0 {
			break
		}
		cursor = next
	}

	// a moved issue answers to its old key with a new one, so those go last
	position := func(issue thunderdome.ExternalIssue) int {
		i := slices.IndexFunc(keys, func(k string) bool { return strings.EqualFold(k, issue.Key) })
		if i < 0 {
			return len(keys)
		}
		return i
	}
	slices.SortStableFunc(issues, func(a, b thunderdome.ExternalIssue) int { return position(a) - position(b) })

	for i := range issues {
		issues[i].URL = c.browseURL(issues[i].Key)
		rendered := issues[i].DescriptionHTML
		issues[i].DescriptionHTML = portableHTML(rendered, c.conn.BaseURL)
		issues[i].ImageHTML = imageHTML(rendered, c.conn.BaseURL)
	}

	return issues, nil
}

func (c *client) browseURL(key string) string {
	return strings.TrimRight(c.conn.BaseURL, "/") + "/browse/" + url.PathEscape(key)
}

// Fetch gets a file from Jira's own site with the person's credentials, such as an image a description shows
func (c *client) Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error) {
	jira, err := c.open(ctx)
	if err != nil {
		return nil, err
	}

	return jira.Fetch(ctx, fileURL, maxBytes)
}

// IsTemporary reports whether asking for a file again later may work
func (c *client) IsTemporary(err error) bool {
	return download.IsTemporary(err)
}

// portableHTML makes Jira's rendered HTML work away from Jira. Links become absolute, and images, which need the
// person's token to load, become links to them.
func portableHTML(rendered string, baseURL string) string {
	html, _ := rewriteHTML(rendered, baseURL, false)

	return html
}

// imageHTML is portableHTML with the images that are Jira's own left in place, empty when there are none. Each has
// its address as src, and as data-full where it is shown as a link to a larger one.
func imageHTML(rendered string, baseURL string) string {
	html, kept := rewriteHTML(rendered, baseURL, true)
	if kept == 0 {
		return ""
	}

	return html
}

// imagesOf is imageHTML that says how many images it kept
func imagesOf(rendered string, baseURL string) (string, int) {
	html, kept := rewriteHTML(rendered, baseURL, true)
	if kept == 0 {
		return "", 0
	}

	return html, kept
}

func rewriteHTML(rendered string, baseURL string, keepImages bool) (string, int) {
	if rendered == "" {
		return "", 0
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", 0
	}
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(rendered), body)
	if err != nil {
		return "", 0
	}
	for _, node := range nodes {
		body.AppendChild(node)
	}
	w := rewriter{base: base, keepImages: keepImages}
	w.rewrite(body, "", false)

	var out strings.Builder
	for node := body.FirstChild; node != nil; node = node.NextSibling {
		if err := html.Render(&out, node); err != nil {
			return "", 0
		}
	}

	return out.String(), w.kept
}

type rewriter struct {
	base       *url.URL
	keepImages bool
	// kept counts the images left in place
	kept int
}

// rewrite goes through a node's children. linkHref is the address of the link they are in, if any.
func (w *rewriter) rewrite(node *html.Node, linkHref string, inLink bool) {
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		switch {
		case child.Type == html.ElementNode && child.DataAtom == atom.Img:
			w.replaceImage(node, child, linkHref, inLink)
		case child.Type == html.ElementNode && child.DataAtom == atom.A:
			href := ""
			for i, a := range child.Attr {
				if a.Key == "href" {
					href = absolute(w.base, a.Val)
					child.Attr[i].Val = href
				}
			}
			w.rewrite(child, href, true)
		default:
			w.rewrite(child, linkHref, inLink)
		}
		child = next
	}
}

func (w *rewriter) replaceImage(parent *html.Node, img *html.Node, linkHref string, inLink bool) {
	base := w.base
	// emoticons are decoration, not worth a link
	if strings.Contains(attribute(img, "class"), "emoticon") {
		parent.RemoveChild(img)
		return
	}
	source := absolute(base, attribute(img, "src"))
	// only Jira's own images can be copied, as it is Jira that the person's token is for
	if own := w.keepImages && source != "" && sameSite(base, source); own {
		kept := &html.Node{Type: html.ElementNode, Data: "img", DataAtom: atom.Img, Attr: []html.Attribute{
			{Key: "src", Val: source}, {Key: "alt", Val: attribute(img, "alt")},
		}}
		if linkHref != "" && sameSite(base, linkHref) {
			kept.Attr = append(kept.Attr, html.Attribute{Key: "data-full", Val: linkHref})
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
	text := &html.Node{Type: html.TextNode, Data: label}
	// links can't be nested
	if inLink || source == "" {
		parent.InsertBefore(text, img)
		return
	}
	link := &html.Node{
		Type: html.ElementNode, Data: "a", DataAtom: atom.A, Attr: []html.Attribute{{Key: "href", Val: source}},
	}
	link.AppendChild(text)
	parent.InsertBefore(link, img)
}

func attribute(node *html.Node, key string) string {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

// sameSite reports whether an address is on the site
func sameSite(base *url.URL, address string) bool {
	u, err := url.Parse(address)

	return err == nil && strings.EqualFold(u.Scheme, base.Scheme) && strings.EqualFold(u.Host, base.Host)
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
