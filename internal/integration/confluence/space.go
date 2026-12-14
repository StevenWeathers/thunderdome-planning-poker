package confluence

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira/download"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var _ integration.SpaceReader = (*client)(nil)

const (
	// how many pages are asked for at once, few as each comes with its content
	spaceBatch = 25
	// maxSpaceBytes is the most the content of a space's pages may hold together
	maxSpaceBytes = 200 << 20
)

// where a page's address says which it is, in Cloud and in Data Center
var (
	spacePagePath   = regexp.MustCompile(`/spaces/[^/]+/pages/([0-9]+)`)
	displayPagePath = regexp.MustCompile(`/display/[^/]+/([^/]+)$`)
	// the address of an attachment, or of its thumbnail, by the page it is on and its name
	attachmentPath = regexp.MustCompile(`/download/(?:attachments|thumbnails)/([0-9]+)/([^/]+)$`)
)

type spaceLinks struct {
	Next string `json:"next"`
}

type spaceAttachments struct {
	Results []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Links struct {
			Download string `json:"download"`
		} `json:"_links"`
	} `json:"results"`
	Links spaceLinks `json:"_links"`
}

type spaceContent struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Ancestors []struct {
		ID string `json:"id"`
	} `json:"ancestors"`
	Body struct {
		ExportView struct {
			Value string `json:"value"`
		} `json:"export_view"`
	} `json:"body"`
	Children struct {
		Attachment spaceAttachments `json:"attachment"`
	} `json:"children"`
}

// space is a space read over a connection, which gives its attachments as they are asked for
type space struct {
	ctx    context.Context
	client *client
	pages  []wikiimport.Page
	// downloads are the addresses of the attachments, by what the pages were made to refer to them as
	downloads map[string]string
	err       error
}

// ReadSpace reads the pages of a space, no more than max of them, to be imported
func (c *client) ReadSpace(ctx context.Context, spaceKey string, max int) (wikiimport.Source, error) {
	params := url.Values{
		"cql":    {"type = page AND space = " + cqlText(spaceKey) + " ORDER BY title"},
		"expand": {"body.export_view,ancestors,children.attachment"},
		"limit":  {"25"},
	}
	found := make([]spaceContent, 0, spaceBatch)
	path, size := "/content/search", 0
	for path != "" {
		var answer struct {
			Results []spaceContent `json:"results"`
			Links   spaceLinks     `json:"_links"`
		}
		if err := c.call(ctx, http.MethodGet, path, params, nil, &answer); err != nil {
			return nil, err
		}
		for _, page := range answer.Results {
			if size += len(page.Body.ExportView.Value); len(found) >= max || size > maxSpaceBytes {
				return nil, wikiimport.ErrTooLarge
			}
			found = append(found, page)
		}
		// an answer with nothing in it ends it, whatever it says is next
		var err error
		if path, params, err = next(answer.Links.Next); err != nil || len(answer.Results) == 0 {
			break
		}
	}

	s := &space{ctx: ctx, client: c, downloads: make(map[string]string)}
	if err := s.add(found); err != nil {
		return nil, err
	}

	return s, nil
}

// next is the path and query of the batch after, from the link an answer gives to it
func next(link string) (string, url.Values, error) {
	if link == "" {
		return "", nil, nil
	}
	address, err := url.Parse(link)
	if err != nil {
		return "", nil, err
	}
	// only ever a path of the same API, whatever site it names
	_, path, found := strings.Cut(address.Path, "/rest/api")
	if !found || !strings.HasPrefix(path, "/content/") {
		return "", nil, errors.New("confluence gave a next page that isn't of its content")
	}

	return path, address.Query(), nil
}

// add makes the pages of what was read, each after the one it is under
func (s *space) add(found []spaceContent) error {
	// those nearer the top have fewer above them
	slices.SortStableFunc(found, func(a, b spaceContent) int { return len(a.Ancestors) - len(b.Ancestors) })

	ids := make(map[string]bool, len(found))
	titles := make(map[string]string, len(found))
	for _, page := range found {
		ids[page.ID] = true
		titles[page.Title] = page.ID
	}
	// by the page and name an address gives, what the attachment is referred to as
	attached := make(map[string]string)
	files := make(map[string][]wikiimport.File, len(found))
	for _, page := range found {
		attachments := page.Children.Attachment
		for {
			for _, a := range attachments.Results {
				if a.Links.Download == "" {
					continue
				}
				ref := "attachment/" + a.ID
				s.downloads[ref] = s.client.web + "/" + strings.TrimLeft(a.Links.Download, "/")
				attached[page.ID+"/"+a.Title] = ref
				files[page.ID] = append(files[page.ID], wikiimport.File{Ref: ref, Name: a.Title})
			}
			path, params, err := next(attachments.Links.Next)
			if err != nil || path == "" || len(attachments.Results) == 0 {
				break
			}
			attachments = spaceAttachments{}
			if err := s.client.call(s.ctx, http.MethodGet, path, params, nil, &attachments); err != nil {
				return err
			}
		}
	}

	for _, page := range found {
		parent := ""
		if n := len(page.Ancestors); n > 0 && ids[page.Ancestors[n-1].ID] {
			parent = page.Ancestors[n-1].ID
		}
		body, err := s.pointWithin(page.Body.ExportView.Value, ids, titles, attached)
		if err != nil {
			return err
		}
		s.pages = append(s.pages, wikiimport.Page{
			Ref: page.ID, Parent: parent, Title: page.Title, Body: body, Files: files[page.ID],
		})
	}

	return nil
}

// pointWithin rewrites the addresses of a page's content that are of the space's own pages and attachments into what
// the import knows them as
func (s *space) pointWithin(body string, ids map[string]bool, titles map[string]string, attached map[string]string,
) (string, error) {
	root := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(body), root)
	if err != nil {
		return "", err
	}
	for _, node := range nodes {
		root.AppendChild(node)
	}

	site, err := url.Parse(s.client.web)
	if err != nil {
		return "", err
	}
	// the ref of what an address is, empty for anything else
	within := func(address string) (ref string, ours bool) {
		u, err := url.Parse(address)
		if err != nil || (u.Host != "" && !strings.EqualFold(u.Host, site.Host)) || (u.Host == "" && u.Path == "") {
			return "", false
		}
		if m := attachmentPath.FindStringSubmatch(u.Path); m != nil {
			return attached[m[1]+"/"+m[2]], true
		}
		if m := spacePagePath.FindStringSubmatch(u.Path); m != nil && ids[m[1]] {
			return m[1], true
		}
		if id := u.Query().Get("pageId"); strings.HasSuffix(u.Path, "/pages/viewpage.action") && ids[id] {
			return id, true
		}
		if m := displayPagePath.FindStringSubmatch(u.Path); m != nil {
			// titles are written with plus for spaces
			title := strings.ReplaceAll(m[1], "+", " ")
			return titles[title], true
		}

		return "", true
	}

	emoticon := func(n *html.Node) bool {
		return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool {
			return a.Key == "class" && slices.Contains(strings.Fields(a.Val), "emoticon")
		})
	}
	drop := make([]*html.Node, 0)
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || (n.DataAtom != atom.A && n.DataAtom != atom.Img) {
			continue
		}
		for i, a := range n.Attr {
			if (n.DataAtom == atom.A && a.Key != "href") || (n.DataAtom == atom.Img && a.Key != "src") {
				continue
			}
			ref, ours := within(a.Val)
			switch {
			case ref != "":
				n.Attr[i].Val = ref
			// what else is on the site needs signing in to it, so an image of it would not show
			case ours && n.DataAtom == atom.Img && !emoticon(n):
				drop = append(drop, n)
			}
		}
	}
	for _, n := range drop {
		n.Parent.RemoveChild(n)
	}

	var out strings.Builder
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&out, child); err != nil {
			return "", err
		}
	}

	return out.String(), nil
}

// Pages gives the pages read, which ReadSpace already held to a number
func (s *space) Pages(max int) ([]wikiimport.Page, error) {
	if len(s.pages) > max {
		return nil, wikiimport.ErrTooLarge
	}

	return s.pages, nil
}

// Read downloads an attachment. One Confluence won't give is left out, while being unable to reach it stops the import,
// so that files aren't quietly missed.
func (s *space) Read(ref string, limit int64) ([]byte, bool) {
	address, ok := s.downloads[ref]
	if !ok || s.err != nil {
		return nil, false
	}
	data, err := s.client.file(s.ctx, address, limit)
	switch {
	case err == nil:
		return data, true
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
		s.err = err
	case download.IsTemporary(err):
		s.err = errors.Join(wikiimport.ErrUnavailable, err)
	}

	return nil, false
}

// Err is what stopped the reading of attachments
func (s *space) Err() error { return s.err }

// file downloads a file of the site with the person's token, which goes nowhere else
func (c *client) file(ctx context.Context, address string, limit int64) ([]byte, error) {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return nil, err
	}
	site, err := url.Parse(c.web)
	if err != nil {
		return nil, err
	}

	return download.Get(ctx, c.http, func(req *http.Request) {
		if c.account != "" {
			req.SetBasicAuth(c.account, token)
		} else {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("User-Agent", "Thunderdome")
	}, site, address, limit)
}
