package wikiimport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// NotionAPIURL is where Notion's API is
	NotionAPIURL = "https://api.notion.com"
	// notionVersion is the version of the API that the pages are read as
	notionVersion = "2022-06-28"
	// notionSearchPages is the most pages that are listed to be chosen from, 100 to a request
	notionSearchPages = 1000
	// notionBlocksMax is the most blocks of one page that are read
	notionBlocksMax = 5000
	// notionDepthMax is how deeply blocks inside blocks are followed
	notionDepthMax = 8
	// notionResponseMax is the largest answer of the API that is read
	notionResponseMax = 16 << 20
	// notionRequestsMax is the most requests one import may make, so that a large workspace can't hold a worker
	notionRequestsMax = 5000
)

var (
	// ErrNotionToken is returned when Notion won't accept the integration's token
	ErrNotionToken = errors.New("NOTION_TOKEN_INVALID")
	// ErrNotionPage is returned for a page that the integration hasn't been given access to
	ErrNotionPage = errors.New("NOTION_PAGE_NOT_FOUND")

	notionHex = regexp.MustCompile(`[0-9a-fA-F]{32}`)
	notionRef = regexp.MustCompile(`href="notion-page:([0-9a-f-]{36})"`)
	// the hosts that Notion keeps the files it hosts on
	notionFileHosts = []string{".amazonaws.com", ".notion.so", ".notion-static.com", ".notionusercontent.com"}
)

// NotionPage is a page that an integration can read, to be chosen to import
type NotionPage struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// ParentID is the page that it is under, empty for one at the top or in a database
	ParentID string `json:"parentId"`
}

// NotionAPI reads pages from Notion with the token of an integration. It is a Source for the pages chosen.
type NotionAPI struct {
	ctx      context.Context
	token    string
	base     string
	client   *http.Client
	interval time.Duration
	roots    []string

	requests  int
	pages     []Page
	seen      map[string]bool
	files     map[string]string
	databases []string
	blocks    int
	err       error
}

// NewNotionAPI makes a reader of Notion's API at base, which sends its requests with httpClient and waits interval
// between them, as Notion limits them to an average of three a second
func NewNotionAPI(ctx context.Context, token string, base string, httpClient *http.Client, interval time.Duration,
) *NotionAPI {
	client := *httpClient
	client.Timeout = 30 * time.Second
	// the token is never sent anywhere else
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	return &NotionAPI{
		ctx: ctx, token: token, base: strings.TrimRight(base, "/"), interval: interval, client: &client,
		seen: make(map[string]bool), files: make(map[string]string),
	}
}

// Choose says which pages, and what is under them, are to be imported
func (n *NotionAPI) Choose(ids []string) { n.roots = ids }

// Err is what stopped the reading
func (n *NotionAPI) Err() error { return n.err }

// Skipped is what Notion has that a wiki has no place for
func (n *NotionAPI) Skipped() ([]string, int) { return n.databases, n.blocks }

// request makes one request, answering with what Notion says in out
func (n *NotionAPI) request(method string, endpoint string, body any, out any) error {
	if n.requests++; n.requests > notionRequestsMax {
		return ErrTooLarge
	}
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("write notion request error: %w", err)
		}
		payload = bytes.NewReader(encoded)
	}

	for attempt := 0; ; attempt++ {
		if err := n.pause(n.interval); err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(n.ctx, method, n.base+endpoint, payload)
		if err != nil {
			return fmt.Errorf("make notion request error: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+n.token)
		req.Header.Set("Notion-Version", notionVersion)
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := n.client.Do(req)
		if err != nil {
			// the error holds the address, which has no secret, and not the token
			if n.ctx.Err() != nil {
				return n.ctx.Err()
			}
			return ErrUnavailable
		}
		data, readErr := io.ReadAll(io.LimitReader(res.Body, notionResponseMax+1))
		_ = res.Body.Close()

		switch {
		case res.StatusCode == http.StatusTooManyRequests && attempt < 3:
			wait, _ := strconv.Atoi(res.Header.Get("Retry-After"))
			if payload != nil {
				_, _ = payload.(*bytes.Reader).Seek(0, io.SeekStart)
			}
			if err := n.pause(time.Duration(min(max(wait, 1), 30)) * time.Second); err != nil {
				return err
			}
			continue
		case res.StatusCode == http.StatusUnauthorized:
			return ErrNotionToken
		case res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusNotFound:
			return ErrNotionPage
		case res.StatusCode != http.StatusOK || readErr != nil:
			return ErrUnavailable
		case len(data) > notionResponseMax:
			return ErrTooLarge
		}
		if err := json.Unmarshal(data, out); err != nil {
			return ErrUnavailable
		}

		return nil
	}
}

func (n *NotionAPI) pause(wait time.Duration) error {
	if wait <= 0 {
		return n.ctx.Err()
	}
	select {
	case <-n.ctx.Done():
		return n.ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

type notionRich struct {
	Type        string `json:"type"`
	PlainText   string `json:"plain_text"`
	Href        string `json:"href"`
	Annotations struct {
		Bold, Italic, Strikethrough, Underline, Code bool
	} `json:"annotations"`
	Mention struct {
		Type string `json:"type"`
		Page struct {
			ID string `json:"id"`
		} `json:"page"`
	} `json:"mention"`
}

type notionParent struct {
	Type       string `json:"type"`
	PageID     string `json:"page_id"`
	DatabaseID string `json:"database_id"`
}

type notionPageObject struct {
	ID         string                     `json:"id"`
	Parent     notionParent               `json:"parent"`
	Archived   bool                       `json:"archived"`
	Properties map[string]json.RawMessage `json:"properties"`
}

func (p notionPageObject) title() string {
	for _, raw := range p.Properties {
		var property struct {
			Type  string       `json:"type"`
			Title []notionRich `json:"title"`
		}
		if json.Unmarshal(raw, &property) == nil && property.Type == "title" {
			return plain(property.Title)
		}
	}

	return ""
}

func plain(text []notionRich) string {
	var out strings.Builder
	for _, part := range text {
		out.WriteString(part.PlainText)
	}

	return strings.TrimSpace(out.String())
}

// Search lists the pages the integration can read
func (n *NotionAPI) Search() ([]NotionPage, error) {
	pages := make([]NotionPage, 0)
	cursor := ""
	for len(pages) < notionSearchPages {
		request := map[string]any{
			"filter":    map[string]string{"property": "object", "value": "page"},
			"page_size": 100,
		}
		if cursor != "" {
			request["start_cursor"] = cursor
		}
		var answer struct {
			Results    []notionPageObject `json:"results"`
			HasMore    bool               `json:"has_more"`
			NextCursor string             `json:"next_cursor"`
		}
		if err := n.request(http.MethodPost, "/v1/search", request, &answer); err != nil {
			return nil, err
		}
		for _, found := range answer.Results {
			if found.Archived {
				continue
			}
			parent := ""
			if found.Parent.Type == "page_id" {
				parent = found.Parent.PageID
			}
			pages = append(pages, NotionPage{ID: found.ID, Title: found.title(), ParentID: parent})
		}
		if !answer.HasMore || answer.NextCursor == "" {
			break
		}
		cursor = answer.NextCursor
	}

	return pages, nil
}

// Pages reads the chosen pages and the pages under them, each after the one it is under, and no more than max
func (n *NotionAPI) Pages(max int) ([]Page, error) {
	for _, id := range n.roots {
		if err := n.walk(id, "", max, true); err != nil {
			n.err = err
			return nil, err
		}
	}
	// a link to a page that came across leads to it, and any other to Notion
	for i := range n.pages {
		n.pages[i].Body = notionRef.ReplaceAllStringFunc(n.pages[i].Body, func(match string) string {
			id := notionRef.FindStringSubmatch(match)[1]
			if n.seen[id] {
				return `href="` + id + `"`
			}
			return `href="https://www.notion.so/` + strings.ReplaceAll(id, "-", "") + `"`
		})
	}

	return n.pages, nil
}

// walk reads a page, then the pages under it
func (n *NotionAPI) walk(id string, parent string, max int, root bool) error {
	if n.seen[id] {
		return nil
	}
	var object notionPageObject
	if err := n.request(http.MethodGet, "/v1/pages/"+url.PathEscape(id), nil, &object); err != nil {
		if errors.Is(err, ErrNotionPage) && !root {
			n.blocks++
			return nil
		}
		return err
	}
	if object.Archived {
		return nil
	}
	if len(n.pages) >= max {
		return ErrTooLarge
	}
	n.seen[id] = true

	page := &pageReader{n: n, files: make([]File, 0), children: make([]string, 0)}
	body := page.properties(object)
	content, err := page.blocks(object.ID, 0)
	if err != nil {
		return err
	}
	n.seen[object.ID] = true
	n.pages = append(n.pages, Page{
		Ref: object.ID, Parent: parent, Title: object.title(), Body: body + content, Files: page.files, Editor: true,
	})
	for _, child := range page.children {
		if err := n.walk(child, object.ID, max, false); err != nil {
			return err
		}
	}

	return nil
}

// Read gets a file that Notion keeps, by what its page calls it, unless it is larger than limit
func (n *NotionAPI) Read(ref string, limit int64) ([]byte, bool) {
	address, err := url.Parse(n.files[ref])
	if err != nil || address.Scheme != "https" || !notionFileHost(address.Hostname()) {
		return nil, false
	}
	req, err := http.NewRequestWithContext(n.ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return nil, false
	}
	// the address is signed, and the token isn't sent to where the file is kept
	res, err := n.client.Do(req)
	if err != nil {
		return nil, false
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, false
	}

	return data, true
}

func notionFileHost(host string) bool {
	host = strings.ToLower(host)
	for _, suffix := range notionFileHosts {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}

	return false
}

// pageReader writes the blocks of one page as the editor holds them
type pageReader struct {
	n        *NotionAPI
	files    []File
	children []string
}

type notionBlock struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	HasChildren bool   `json:"has_children"`
	Archived    bool   `json:"archived"`
	Raw         map[string]json.RawMessage
}

func (b *notionBlock) UnmarshalJSON(data []byte) error {
	type plainBlock notionBlock
	if err := json.Unmarshal(data, (*plainBlock)(b)); err != nil {
		return err
	}

	return json.Unmarshal(data, &b.Raw)
}

// content reads what the block holds under its type
func (b *notionBlock) content(out any) {
	if raw, ok := b.Raw[b.Type]; ok {
		_ = json.Unmarshal(raw, out)
	}
}

// properties writes what a page of a database has, other than its title, as a table
func (p *pageReader) properties(object notionPageObject) string {
	if object.Parent.Type != "database_id" {
		return ""
	}
	var rows strings.Builder
	names := make([]string, 0, len(object.Properties))
	for name := range object.Properties {
		names = append(names, name)
	}
	sortStrings(names)
	for _, name := range names {
		value := propertyText(object.Properties[name])
		if value == "" {
			continue
		}
		rows.WriteString("<tr><td><strong>" + html.EscapeString(name) + "</strong></td><td>" +
			html.EscapeString(value) + "</td></tr>")
	}
	if rows.Len() == 0 {
		return ""
	}

	return "<table><tbody>" + rows.String() + "</tbody></table>"
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// propertyText is a property of a database's page as words, empty for a title, which the page has, and for those
// that can't be
func propertyText(raw json.RawMessage) string {
	var property struct {
		Type        string                       `json:"type"`
		RichText    []notionRich                 `json:"rich_text"`
		Number      *float64                     `json:"number"`
		Select      *struct{ Name string }       `json:"select"`
		Status      *struct{ Name string }       `json:"status"`
		MultiSelect []struct{ Name string }      `json:"multi_select"`
		Date        *struct{ Start, End string } `json:"date"`
		Checkbox    bool                         `json:"checkbox"`
		URL         string                       `json:"url"`
		Email       string                       `json:"email"`
		Phone       string                       `json:"phone_number"`
		People      []struct{ Name string }      `json:"people"`
	}
	if json.Unmarshal(raw, &property) != nil {
		return ""
	}
	switch property.Type {
	case "rich_text":
		return plain(property.RichText)
	case "number":
		if property.Number != nil {
			return strconv.FormatFloat(*property.Number, 'f', -1, 64)
		}
	case "select":
		if property.Select != nil {
			return property.Select.Name
		}
	case "status":
		if property.Status != nil {
			return property.Status.Name
		}
	case "multi_select":
		names := make([]string, 0, len(property.MultiSelect))
		for _, option := range property.MultiSelect {
			names = append(names, option.Name)
		}
		return strings.Join(names, ", ")
	case "date":
		if property.Date != nil && property.Date.End != "" {
			return property.Date.Start + " – " + property.Date.End
		} else if property.Date != nil {
			return property.Date.Start
		}
	case "checkbox":
		if property.Checkbox {
			return "✓"
		}
	case "url":
		return property.URL
	case "email":
		return property.Email
	case "phone_number":
		return property.Phone
	case "people":
		names := make([]string, 0, len(property.People))
		for _, person := range property.People {
			names = append(names, person.Name)
		}
		return strings.Join(names, ", ")
	}

	return ""
}

// blocks writes the blocks under a page or another block
func (p *pageReader) blocks(id string, depth int) (string, error) {
	list := make([]*notionBlock, 0)
	cursor := ""
	for len(list) < notionBlocksMax {
		endpoint := "/v1/blocks/" + url.PathEscape(id) + "/children?page_size=100"
		if cursor != "" {
			endpoint += "&start_cursor=" + url.QueryEscape(cursor)
		}
		var answer struct {
			Results    []*notionBlock `json:"results"`
			HasMore    bool           `json:"has_more"`
			NextCursor string         `json:"next_cursor"`
		}
		if err := p.n.request(http.MethodGet, endpoint, nil, &answer); err != nil {
			return "", err
		}
		list = append(list, answer.Results...)
		if !answer.HasMore || answer.NextCursor == "" {
			break
		}
		cursor = answer.NextCursor
	}

	var out strings.Builder
	for i := 0; i < len(list); i++ {
		block := list[i]
		if block.Archived {
			continue
		}
		// consecutive items are one list
		tag := map[string]string{"bulleted_list_item": "ul", "numbered_list_item": "ol", "to_do": "ul"}[block.Type]
		if tag == "" {
			written, err := p.block(block, depth)
			if err != nil {
				return "", err
			}
			out.WriteString(written)
			continue
		}
		out.WriteString("<" + tag + ">")
		for ; i < len(list) && list[i].Type == block.Type; i++ {
			item, err := p.item(list[i], depth)
			if err != nil {
				return "", err
			}
			out.WriteString(item)
		}
		i--
		out.WriteString("</" + tag + ">")
	}

	return out.String(), nil
}

// inside writes what is nested in a block
func (p *pageReader) inside(block *notionBlock, depth int) (string, error) {
	if !block.HasChildren || depth >= notionDepthMax {
		return "", nil
	}

	return p.blocks(block.ID, depth+1)
}

type notionText struct {
	RichText []notionRich `json:"rich_text"`
	Checked  bool         `json:"checked"`
	Language string       `json:"language"`
	Caption  []notionRich `json:"caption"`
	Color    string       `json:"color"`
	Icon     struct {
		Type  string `json:"type"`
		Emoji string `json:"emoji"`
	} `json:"icon"`
}

// item writes an item of a list
func (p *pageReader) item(block *notionBlock, depth int) (string, error) {
	var text notionText
	block.content(&text)
	nested, err := p.inside(block, depth)
	if err != nil {
		return "", err
	}
	attrs := ""
	if block.Type == "to_do" {
		attrs = ` role="checkbox" tabindex="-1" aria-checked="` + strconv.FormatBool(text.Checked) + `"`
	}

	return "<li" + attrs + ">" + p.rich(text.RichText) + nested + "</li>", nil
}

// block writes one block that isn't an item of a list
func (p *pageReader) block(block *notionBlock, depth int) (string, error) {
	var text notionText
	block.content(&text)
	words := p.rich(text.RichText)
	nested, err := p.inside(block, depth)
	if err != nil {
		return "", err
	}

	switch block.Type {
	case "paragraph":
		if words == "" {
			return nested, nil
		}
		return "<p>" + words + "</p>" + nested, nil
	case "heading_1", "heading_2", "heading_3":
		return "<h" + block.Type[len(block.Type)-1:] + ">" + words + "</h" + block.Type[len(block.Type)-1:] + ">" + nested, nil
	case "quote":
		return "<blockquote>" + words + nested + "</blockquote>", nil
	case "callout":
		return `<blockquote data-callout="note">` + html.EscapeString(text.Icon.Emoji) + " " + words + nested +
			"</blockquote>", nil
	case "toggle":
		return "<details><summary>" + words + "</summary>" + nested + "</details>", nil
	case "code":
		language := ""
		if text.Language != "" && text.Language != "plain text" {
			language = ` data-language="` + html.EscapeString(strings.ToLower(text.Language)) + `"`
		}
		return "<pre" + language + ">" + html.EscapeString(plain(text.RichText)) + "</pre>", nil
	case "equation":
		var equation struct {
			Expression string `json:"expression"`
		}
		block.content(&equation)
		return "<p><code>" + html.EscapeString(equation.Expression) + "</code></p>", nil
	case "divider":
		return "<hr>", nil
	case "column_list", "column", "synced_block":
		if block.Type == "synced_block" {
			var synced struct {
				From *struct{} `json:"synced_from"`
			}
			block.content(&synced)
			if synced.From != nil {
				p.n.blocks++
				return "", nil
			}
		}
		return nested, nil
	case "table":
		return p.table(block)
	case "child_page":
		p.children = append(p.children, block.ID)
		return "", nil
	case "child_database":
		var database struct {
			Title string `json:"title"`
		}
		block.content(&database)
		if name := strings.TrimSpace(database.Title); name != "" && len(p.n.databases) < maxSkippedNames {
			p.n.databases = append(p.n.databases, name)
		} else {
			p.n.blocks++
		}
		return "", nil
	case "image":
		return p.image(block, text.Caption), nil
	case "file", "pdf", "audio", "video":
		return p.file(block, text.Caption), nil
	case "bookmark", "embed", "link_preview":
		var link struct {
			URL string `json:"url"`
		}
		block.content(&link)
		address := safeLink(link.URL)
		if address == "" {
			return "", nil
		}
		label := plain(text.Caption)
		if label == "" {
			label = link.URL
		}
		return `<p><a href="` + html.EscapeString(address) + `">` + html.EscapeString(label) + "</a></p>", nil
	case "link_to_page":
		var link struct {
			PageID string `json:"page_id"`
		}
		block.content(&link)
		if link.PageID == "" {
			p.n.blocks++
			return "", nil
		}
		return `<p><a href="notion-page:` + html.EscapeString(link.PageID) + `">` + html.EscapeString(link.PageID) +
			"</a></p>", nil
	case "table_of_contents", "breadcrumb", "table_row":
		return "", nil
	}
	p.n.blocks++

	return "", nil
}

// table writes a table from its rows
func (p *pageReader) table(block *notionBlock) (string, error) {
	var table struct {
		HeaderRow bool `json:"has_column_header"`
	}
	block.content(&table)
	var rows struct {
		Results []*notionBlock `json:"results"`
	}
	if err := p.n.request(http.MethodGet, "/v1/blocks/"+url.PathEscape(block.ID)+"/children?page_size=100", nil,
		&rows); err != nil {
		return "", err
	}
	var out strings.Builder
	out.WriteString("<table><tbody>")
	for i, row := range rows.Results {
		var cells struct {
			Cells [][]notionRich `json:"cells"`
		}
		row.content(&cells)
		cell := "td"
		if i == 0 && table.HeaderRow {
			cell = "th"
		}
		out.WriteString("<tr>")
		for _, content := range cells.Cells {
			out.WriteString("<" + cell + ">" + p.rich(content) + "</" + cell + ">")
		}
		out.WriteString("</tr>")
	}
	out.WriteString("</tbody></table>")

	return out.String(), nil
}

type notionAsset struct {
	Type string `json:"type"`
	Name string `json:"name"`
	File struct {
		URL string `json:"url"`
	} `json:"file"`
	External struct {
		URL string `json:"url"`
	} `json:"external"`
}

// kept is what the page calls a file that Notion keeps, and the address of the file
func (p *pageReader) kept(address string) string {
	ref := "notion-file:" + strconv.Itoa(len(p.n.files)+1)
	p.n.files[ref] = address

	return ref
}

func (p *pageReader) image(block *notionBlock, caption []notionRich) string {
	var image notionAsset
	block.content(&image)
	address := image.External.URL
	if image.Type == "file" {
		address = p.kept(image.File.URL)
	} else if safeLink(address) == "" {
		p.n.blocks++
		return ""
	}

	return `<p><img src="` + html.EscapeString(address) + `" alt="` + html.EscapeString(plain(caption)) + `"></p>`
}

func (p *pageReader) file(block *notionBlock, caption []notionRich) string {
	var file notionAsset
	block.content(&file)
	name := file.Name
	if name == "" {
		name = plain(caption)
	}
	if file.Type == "external" {
		address := safeLink(file.External.URL)
		if address == "" {
			p.n.blocks++
			return ""
		}
		if name == "" {
			name = address
		}
		return `<p><a href="` + html.EscapeString(address) + `">` + html.EscapeString(name) + "</a></p>"
	}
	if parsed, err := url.Parse(file.File.URL); name == "" && err == nil {
		name = path.Base(parsed.Path)
	}
	ref := p.kept(file.File.URL)
	p.files = append(p.files, File{Ref: ref, Name: name})

	return `<p><a href="` + ref + `">` + html.EscapeString(name) + "</a></p>"
}

// rich writes text with its formatting and links
func (p *pageReader) rich(text []notionRich) string {
	var out strings.Builder
	for _, part := range text {
		words := strings.ReplaceAll(html.EscapeString(part.PlainText), "\n", "<br>")
		if part.Type == "equation" {
			words = "<code>" + words + "</code>"
		}
		a := part.Annotations
		for _, wrap := range []struct {
			on  bool
			tag string
		}{{a.Code, "code"}, {a.Bold, "strong"}, {a.Italic, "em"}, {a.Strikethrough, "s"}, {a.Underline, "u"}} {
			if wrap.on && words != "" {
				words = "<" + wrap.tag + ">" + words + "</" + wrap.tag + ">"
			}
		}
		href := part.Href
		if part.Mention.Type == "page" && part.Mention.Page.ID != "" {
			href = "notion-page:" + part.Mention.Page.ID
		} else if found := notionPageLink(href); found != "" {
			href = "notion-page:" + found
		} else {
			href = safeLink(href)
		}
		if href != "" && words != "" {
			words = `<a href="` + html.EscapeString(href) + `">` + words + "</a>"
		}
		out.WriteString(words)
	}

	return out.String()
}

// notionPageLink is the ID of the page that a link to Notion is to, in the form pages are given as
func notionPageLink(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		if strings.HasPrefix(address, "/") {
			parsed = &url.URL{Path: address}
		} else {
			return ""
		}
	}
	if parsed.Host != "" && parsed.Host != "www.notion.so" && parsed.Host != "notion.so" {
		return ""
	}
	if parsed.Host == "" && !strings.HasPrefix(address, "/") {
		return ""
	}
	found := notionHex.FindAllString(parsed.Path, -1)
	if len(found) == 0 {
		return ""
	}
	id := strings.ToLower(found[len(found)-1])

	return id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
}

// safeLink is an address that can be linked to, empty for anything but the web and email
func safeLink(address string) string {
	if external(address) {
		return address
	}

	return ""
}

// Me says whose the token is, which Notion refuses with ErrNotionToken when it isn't one of an integration
func (n *NotionAPI) Me() (name string, id string, err error) {
	var me struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := n.request(http.MethodGet, "/v1/users/me", nil, &me); err != nil {
		return "", "", err
	}

	return me.Name, me.ID, nil
}
