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
		issues[i].DescriptionHTML = portableHTML(issues[i].DescriptionHTML, c.conn.BaseURL)
	}

	return issues, nil
}

func (c *client) browseURL(key string) string {
	return strings.TrimRight(c.conn.BaseURL, "/") + "/browse/" + url.PathEscape(key)
}

// portableHTML makes Jira's rendered HTML work away from Jira. Links become absolute, and images, which need the
// person's token to load, become links to them.
func portableHTML(rendered string, baseURL string) string {
	if rendered == "" {
		return ""
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(rendered), body)
	if err != nil {
		return ""
	}
	for _, node := range nodes {
		body.AppendChild(node)
	}
	rewrite(body, base, false)

	var out strings.Builder
	for node := body.FirstChild; node != nil; node = node.NextSibling {
		if err := html.Render(&out, node); err != nil {
			return ""
		}
	}

	return out.String()
}

func rewrite(node *html.Node, base *url.URL, inLink bool) {
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		switch {
		case child.Type == html.ElementNode && child.DataAtom == atom.Img:
			replaceImage(node, child, base, inLink)
		case child.Type == html.ElementNode && child.DataAtom == atom.A:
			for i, a := range child.Attr {
				if a.Key == "href" {
					child.Attr[i].Val = absolute(base, a.Val)
				}
			}
			rewrite(child, base, true)
		default:
			rewrite(child, base, inLink)
		}
		child = next
	}
}

func replaceImage(parent *html.Node, img *html.Node, base *url.URL, inLink bool) {
	defer parent.RemoveChild(img)

	// emoticons are decoration, not worth a link
	if strings.Contains(attribute(img, "class"), "emoticon") {
		return
	}
	source := absolute(base, attribute(img, "src"))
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
