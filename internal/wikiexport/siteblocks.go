package wikiexport

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// BlockData reads what the live blocks of a page show, as the person exporting may see it, for a snapshot of them
type BlockData interface {
	Items(query thunderdome.WikiEmbedQuery) ([]*thunderdome.WikiEmbeddedItem, error)
	Report(query thunderdome.WikiReportQuery) ([]*thunderdome.WikiReportRow, error)
	Decisions(query thunderdome.WikiDecisionQuery) ([]*thunderdome.WikiDecisionRow, error)
	// Include reads a page shown within another
	Include(pageID string) (*thunderdome.WikiPage, error)
}

// The blocks are written as the UI reads them, see ui/src/components/wiki/wikiBlocks.ts and workItemEmbeds.ts

const (
	workItemsLanguage = "work-items"
	maxColumns        = 3
	unavailable       = "This content isn't available"
	// maxReadingBlocks is the most blocks of one page that read the wiki or its projects. Each is a query, and an
	// included page may be large, so a page of them repeated would otherwise take any amount of memory.
	maxReadingBlocks = 50
	dateLayout       = "Jan 2, 2006"
)

var (
	inlineToken = regexp.MustCompile(`\{\{(date|status):([^{}]{1,200})\}\}`)
	includeID   = regexp.MustCompile(`(?i)\{\{include:\s*(` + uuidPattern + `)\s*\}\}`)
	itemKey     = regexp.MustCompile(`^[A-Z0-9]{2,10}-[0-9]{1,9}$`)

	statusColors = []string{"gray", "blue", "green", "yellow", "red", "purple"}
	itemColumns  = []string{"key", "title", "status", "type", "priority", "assignee", "sprint", "release"}
	columnTitles = map[string]string{
		"key": "Key", "title": "Title", "status": "Status", "type": "Type", "priority": "Priority",
		"assignee": "Assignees", "sprint": "Sprint", "release": "Release",
	}
)

// IncludedPages gets the IDs of the pages that a page's body shows within itself
func IncludedPages(body string) []string {
	var ids []string
	for _, found := range includeID.FindAllStringSubmatch(body, -1) {
		if !slices.Contains(ids, found[1]) {
			ids = append(ids, found[1])
		}
	}

	return ids
}

// pageRender is a page being written
type pageRender struct {
	site  *Site
	entry Entry
	page  *thunderdome.WikiPage
	data  BlockData
	// included is set for the body of a page shown within another, whose blocks that read are left out
	included bool
	// read counts the blocks of the page that have read
	read int
}

// mayRead counts a block that reads, and says whether the page may still have it
func (r *pageRender) mayRead() bool {
	r.read++

	return r.read <= maxReadingBlocks
}

func tooMany() *xhtml.Node { return note("This page has too many live blocks to show them all") }

func parseBody(body string) (*xhtml.Node, error) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := xhtml.ParseFragment(strings.NewReader(body), root)
	if err != nil {
		return nil, err
	}
	for _, node := range nodes {
		root.AppendChild(node)
	}

	return root, nil
}

// renderBody writes a page's body with its links pointed into the zip and its blocks laid out as they read now
func (s *Site) renderBody(entry Entry, page *thunderdome.WikiPage, data BlockData) (string, error) {
	root, err := parseBody(page.BodyHTML)
	if err != nil {
		return "", err
	}
	render := &pageRender{site: s, entry: entry, page: page, data: data}
	render.layout(root)

	var out strings.Builder
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		if err := xhtml.Render(&out, child); err != nil {
			return "", err
		}
		out.WriteString("\n")
	}

	return out.String(), nil
}

// elements are those below a node that match, in the order of the document
func elements(n *xhtml.Node, match func(*xhtml.Node) bool) []*xhtml.Node {
	var found []*xhtml.Node
	for node := range n.Descendants() {
		if node.Type == xhtml.ElementNode && match(node) {
			found = append(found, node)
		}
	}

	return found
}

func inside(n *xhtml.Node, atoms ...atom.Atom) bool {
	for parent := n.Parent; parent != nil; parent = parent.Parent {
		if slices.Contains(atoms, parent.DataAtom) {
			return true
		}
	}

	return false
}

func replace(old *xhtml.Node, with ...*xhtml.Node) {
	for _, node := range with {
		old.Parent.InsertBefore(node, old)
	}
	old.Parent.RemoveChild(old)
}

// with puts text and elements in an element
func with(n *xhtml.Node, children ...*xhtml.Node) *xhtml.Node {
	for _, child := range children {
		n.AppendChild(child)
	}

	return n
}

func textIn(name string, value string, attrs ...string) *xhtml.Node {
	return with(element(name, attrs...), text(value))
}

func marker(n *xhtml.Node) string {
	if n.Type != xhtml.ElementNode || n.DataAtom != atom.P {
		return ""
	}

	return strings.TrimSpace(textOf(n))
}

func (r *pageRender) layout(root *xhtml.Node) {
	// links come first, as those the blocks make already point into the zip
	r.links(root)
	// before the blocks, so that the titles they bring in are left as they are
	chips(root)
	columns(root)
	headings := r.headings(root)
	if !r.included {
		r.workItems(root)
	}
	for _, paragraph := range elements(root, func(n *xhtml.Node) bool { return n.DataAtom == atom.P }) {
		if block := r.block(marker(paragraph), headings); block != nil {
			replace(paragraph, block...)
		}
	}
	plainParts(root)
	captions(root)
}

// block is what stands for a paragraph that is a block, nil for any other paragraph
func (r *pageRender) block(written string, headings []*xhtml.Node) []*xhtml.Node {
	if !strings.HasPrefix(written, "{{") || !strings.HasSuffix(written, "}}") {
		return nil
	}
	name, args, colon := strings.Cut(written[2:len(written)-2], ":")
	switch written {
	case "{{toc}}":
		return contents(headings)
	case "{{children}}":
		return r.subpages()
	}

	var read func() []*xhtml.Node
	switch {
	case written == "{{properties}}":
		read = r.properties
	case name == "decisions":
		read = func() []*xhtml.Node { return r.decisions(pairs(args)) }
	case name == "report" && colon:
		read = func() []*xhtml.Node { return r.report(pairs(args)) }
	case name == "include" && colon:
		read = func() []*xhtml.Node { return r.include(strings.TrimSpace(args)) }
	default:
		return nil
	}
	switch {
	case r.included:
		return []*xhtml.Node{}
	case name != "properties" && !r.mayRead():
		return []*xhtml.Node{tooMany()}
	}

	return read()
}

// pairs reads name=value pairs between semicolons
func pairs(written string) map[string]string {
	found := make(map[string]string)
	for pair := range strings.SplitSeq(written, ";") {
		key, value, ok := strings.Cut(pair, "=")
		if value = strings.TrimSpace(value); ok && value != "" {
			found[strings.ToLower(strings.TrimSpace(key))] = value
		}
	}

	return found
}

func note(message string) *xhtml.Node { return textIn("p", message, "class", "muted") }

// tableOf is a table with a heading for each name, and the rows
func tableOf(class string, names []string, rows [][]*xhtml.Node) *xhtml.Node {
	head := element("tr")
	for _, name := range names {
		head.AppendChild(textIn("th", name))
	}
	body := element("tbody")
	for _, row := range rows {
		tr := element("tr")
		for _, cell := range row {
			tr.AppendChild(with(element("td"), cell))
		}
		body.AppendChild(tr)
	}

	return with(element("table", "class", class), with(element("thead"), head), body)
}

func orDash(value string) string {
	if value == "" {
		return "—"
	}

	return value
}

func date(written string) string {
	day, err := time.Parse(time.DateOnly, strings.TrimSpace(written))
	if err != nil {
		return written
	}

	return day.Format(dateLayout)
}

// reviewText is the day a page is to be reviewed by, as it is shown in a table
func reviewText(by string, overdue bool) string {
	if by == "" {
		return "—"
	}
	if overdue {
		return date(by) + " (overdue)"
	}

	return date(by)
}

// pageName is a page as a link to it in the zip, or as its name when it isn't in it
func (r *pageRender) pageName(id string, icon string, title string) *xhtml.Node {
	if icon != "" {
		title = icon + " " + title
	}
	if to, ok := r.site.Paths.Pages[id]; ok {
		return textIn("a", title, "href", relative(r.entry.Path, to))
	}

	return text(title)
}

// headings gives each of the page's headings a name to link to
func (r *pageRender) headings(root *xhtml.Node) []*xhtml.Node {
	found := elements(root, func(n *xhtml.Node) bool {
		return len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6' &&
			strings.TrimSpace(textOf(n)) != ""
	})
	prefix := "section-"
	if r.included {
		prefix = "included-" + r.page.ID + "-"
	}
	for i, heading := range found {
		setAttr(heading, "id", prefix+strconv.Itoa(i+1))
	}

	return found
}

func setAttr(n *xhtml.Node, key string, value string) {
	for i := range n.Attr {
		if n.Attr[i].Key == key {
			n.Attr[i].Val = value
			return
		}
	}
	n.Attr = append(n.Attr, xhtml.Attribute{Key: key, Val: value})
}

func contents(headings []*xhtml.Node) []*xhtml.Node {
	if len(headings) == 0 {
		return []*xhtml.Node{}
	}
	top := 6
	for _, heading := range headings {
		top = min(top, int(heading.Data[1]-'0'))
	}
	list := element("ul")
	for _, heading := range headings {
		indent := strconv.Itoa(int(heading.Data[1]-'0')-top) + "rem"
		list.AppendChild(with(element("li", "style", "margin-inline-start: "+indent),
			textIn("a", strings.TrimSpace(textOf(heading)), "href", "#"+attr(heading, "id"))))
	}

	return []*xhtml.Node{with(element("nav", "class", "toc", "aria-label", "Contents"),
		textIn("p", "Contents"), list)}
}

func (r *pageRender) subpages() []*xhtml.Node {
	below := r.site.children[r.page.ID]
	if len(below) == 0 {
		return []*xhtml.Node{}
	}
	list := element("ul", "class", "subpages")
	for _, entry := range below {
		list.AppendChild(with(element("li"), r.pageName(entry.Page.ID, entry.Page.Icon, entry.Page.Title)))
	}

	return []*xhtml.Node{list}
}

func (r *pageRender) properties() []*xhtml.Node {
	names := make([]string, 0, len(r.page.Labels))
	for _, found := range r.page.Labels {
		names = append(names, found.Name)
	}
	rows := element("tbody")
	for _, row := range [][2]string{
		{"Labels", orDash(strings.Join(names, ", "))}, {"Owner", orDash(r.page.OwnerName)}, {"Review by", reviewText(r.page.ReviewBy, r.page.ReviewOverdue)},
	} {
		rows.AppendChild(with(element("tr"), textIn("th", row[0]), textIn("td", row[1])))
	}

	return []*xhtml.Node{with(element("table", "class", "properties"), rows)}
}

func (r *pageRender) report(query map[string]string) []*xhtml.Node {
	found, err := r.data.Report(thunderdome.WikiReportQuery{
		Label: query["label"], Review: query["review"], Owner: query["owner"],
	})
	if err != nil {
		return []*xhtml.Node{note(unavailable)}
	}
	if len(found) == 0 {
		return []*xhtml.Node{note("No pages match")}
	}
	rows := make([][]*xhtml.Node, 0, len(found))
	for _, row := range found {
		rows = append(rows, []*xhtml.Node{
			r.pageName(row.ID, row.Icon, row.Title), text(orDash(row.OwnerName)), text(reviewText(row.ReviewBy, row.ReviewOverdue)),
			text(strings.Join(row.Labels, ", ")),
		})
	}

	return []*xhtml.Node{tableOf("report", []string{"Page", "Owner", "Review by", "Labels"}, rows)}
}

func (r *pageRender) decisions(query map[string]string) []*xhtml.Node {
	found, err := r.data.Decisions(thunderdome.WikiDecisionQuery{Status: query["status"], Label: query["label"]})
	if err != nil {
		return []*xhtml.Node{note(unavailable)}
	}
	if len(found) == 0 {
		return []*xhtml.Node{note("No decisions yet")}
	}
	rows := make([][]*xhtml.Node, 0, len(found))
	for _, row := range found {
		rows = append(rows, []*xhtml.Node{
			text("ADR-" + strconv.Itoa(row.Number)), r.pageName(row.PageID, row.Icon, row.Title), text(capitalized(row.Status)),
			text(date(row.Date)), text(orDash(row.OwnerName)), text(strings.Join(row.Labels, ", ")),
		})
	}

	return []*xhtml.Node{tableOf("decisions",
		[]string{"Number", "Decision", "Status", "Date", "Owner", "Labels"}, rows)}
}

// include shows another page's body, which includes nothing in turn
func (r *pageRender) include(id string) []*xhtml.Node {
	missing := []*xhtml.Node{note(unavailable)}
	// a page that includes itself would never end
	if id == r.page.ID || !includeID.MatchString("{{include:"+id+"}}") {
		return missing
	}
	page, err := r.data.Include(id)
	if err != nil {
		return missing
	}
	root, err := parseBody(page.BodyHTML)
	if err != nil {
		return missing
	}
	nested := &pageRender{site: r.site, entry: r.entry, page: page, data: r.data, included: true}
	nested.layout(root)

	box := with(element("div", "class", "include"),
		with(element("p", "class", "include-title"), r.pageName(id, "", page.Title)))
	for child := root.FirstChild; child != nil; child = root.FirstChild {
		root.RemoveChild(child)
		box.AppendChild(child)
	}

	return []*xhtml.Node{box}
}

// itemTable reads a table's settings, one "name: value" to a line, none without a project
func itemTable(written string) (thunderdome.WikiEmbedQuery, []string, bool) {
	var query thunderdome.WikiEmbedQuery
	columns := []string{"key", "title", "status", "assignee"}
	fields := map[string]*string{
		"project": &query.Project, "status": &query.Status, "type": &query.Type, "sprint": &query.Sprint,
		"release": &query.Release, "assignee": &query.Assignee, "label": &query.Label,
	}
	for line := range strings.SplitSeq(written, "\n") {
		key, value, ok := strings.Cut(line, ":")
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		if !ok || value == "" {
			continue
		}
		switch {
		case key == "columns":
			chosen := make([]string, 0, len(itemColumns))
			for column := range strings.SplitSeq(value, ",") {
				column = strings.ToLower(strings.TrimSpace(column))
				if slices.Contains(itemColumns, column) && !slices.Contains(chosen, column) {
					chosen = append(chosen, column)
				}
			}
			if len(chosen) > 0 {
				columns = chosen
			}
		case key == "limit":
			query.Limit, _ = strconv.Atoi(value)
		case fields[key] != nil:
			*fields[key] = value
		}
	}

	return query, columns, query.Project != ""
}

func (r *pageRender) itemRows(query thunderdome.WikiEmbedQuery, columns []string) *xhtml.Node {
	found, err := r.data.Items(query)
	if err != nil {
		return note("These work items aren't available")
	}
	if len(found) == 0 {
		return note("No work items match")
	}
	titles := make([]string, 0, len(columns))
	for _, column := range columns {
		title := columnTitles[column]
		// a table is of one project, so any item tells what it calls its sprints
		if column == "sprint" && found[0].Cycles {
			title = "Cycle"
		}
		titles = append(titles, title)
	}
	rows := make([][]*xhtml.Node, 0, len(found))
	for _, item := range found {
		values := map[string]string{
			"key": item.Key, "title": item.Title, "status": item.Status, "type": item.Type, "priority": item.Priority,
			"assignee": strings.Join(item.Assignees, ", "), "sprint": item.Sprint, "release": item.Release,
		}
		row := make([]*xhtml.Node, 0, len(columns))
		for _, column := range columns {
			row = append(row, text(values[column]))
		}
		rows = append(rows, row)
	}

	return tableOf("work-items", titles, rows)
}

// itemCard is a work item whose key stands alone in the page
func itemCard(item *thunderdome.WikiLinkedItem) *xhtml.Node {
	card := with(element("p", "class", "item-card"),
		textIn("strong", item.Key), text(" "+item.Title+" · "+item.Status))
	if item.Priority != "" {
		card.AppendChild(text(" · Priority: " + item.Priority))
	}
	if len(item.Assignees) > 0 {
		card.AppendChild(text(" · " + strings.Join(item.Assignees, ", ")))
	}

	return card
}

func (r *pageRender) workItems(root *xhtml.Node) {
	for _, block := range elements(root, func(n *xhtml.Node) bool {
		return n.DataAtom == atom.Pre && attr(n, "data-language") == workItemsLanguage
	}) {
		query, columns, ok := itemTable(textOf(block))
		switch {
		case !ok:
		case r.mayRead():
			replace(block, r.itemRows(query, columns))
		default:
			replace(block, tooMany())
		}
	}

	byKey := make(map[string]*thunderdome.WikiLinkedItem, len(r.page.Items))
	for _, item := range r.page.Items {
		byKey[item.Key] = item
	}
	if len(byKey) == 0 {
		return
	}
	for _, paragraph := range elements(root, func(n *xhtml.Node) bool { return n.DataAtom == atom.P }) {
		item := byKey[marker(paragraph)]
		if item == nil || !itemKey.MatchString(item.Key) || inside(paragraph, atom.Table, atom.Li, atom.Blockquote) {
			continue
		}
		alone := true
		for child := paragraph.FirstChild; child != nil; child = child.NextSibling {
			alone = alone && (child.Type == xhtml.TextNode || child.DataAtom == atom.A)
		}
		if alone {
			replace(paragraph, itemCard(item))
		}
	}
}

// columns sets side by side what lies between {{columns}} and {{/columns}}
func columns(root *xhtml.Node) {
	openings := elements(root, func(n *xhtml.Node) bool { return marker(n) == "{{columns}}" })
	for _, opening := range openings {
		var between []*xhtml.Node
		var closing *xhtml.Node
		for next := opening.NextSibling; next != nil; next = next.NextSibling {
			written := marker(next)
			if written == "{{/columns}}" {
				closing = next
				break
			}
			if written == "{{columns}}" {
				break
			}
			between = append(between, next)
		}
		if closing == nil {
			continue
		}
		count := 1
		for _, node := range between {
			if marker(node) == "{{column}}" {
				count++
			}
		}
		if count < 2 || count > maxColumns {
			continue
		}
		row := element("div", "class", "columns")
		column := element("div", "class", "column")
		row.AppendChild(column)
		for _, node := range between {
			node.Parent.RemoveChild(node)
			if marker(node) == "{{column}}" {
				column = element("div", "class", "column")
				row.AppendChild(column)
				continue
			}
			column.AppendChild(node)
		}
		closing.Parent.RemoveChild(closing)
		replace(opening, row)
	}
}

// chips lays out the dates and coloured labels written among words
func chips(root *xhtml.Node) {
	var found []*xhtml.Node
	for node := range root.Descendants() {
		if node.Type == xhtml.TextNode && strings.Contains(node.Data, "{{") && !inside(node, atom.Pre, atom.Code) {
			found = append(found, node)
		}
	}
	for _, node := range found {
		var parts []*xhtml.Node
		last := 0
		for _, at := range inlineToken.FindAllStringSubmatchIndex(node.Data, -1) {
			chip := chipFor(node.Data[at[2]:at[3]], node.Data[at[4]:at[5]])
			if chip == nil {
				continue
			}
			parts = append(parts, text(node.Data[last:at[0]]), chip)
			last = at[1]
		}
		if parts != nil {
			replace(node, append(parts, text(node.Data[last:]))...)
		}
	}
}

func chipFor(kind string, value string) *xhtml.Node {
	if kind == "date" {
		day, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
		if err != nil {
			return nil
		}

		return textIn("time", day.Format(dateLayout), "datetime", day.Format(time.DateOnly), "class", "chip")
	}
	color, name, _ := strings.Cut(value, ":")
	if name = strings.TrimSpace(name); name == "" || !slices.Contains(statusColors, color) {
		return nil
	}

	return textIn("span", name, "class", "chip status-"+color)
}

// links points links and images into the zip, and leaves what would need the app, or a request, as text
func (r *pageRender) links(root *xhtml.Node) {
	for _, anchor := range elements(root, func(n *xhtml.Node) bool { return n.DataAtom == atom.A }) {
		href := attr(anchor, "href")
		to, inZip := "", false
		if found := fileSrc.FindStringSubmatch(href); found != nil {
			to, inZip = r.site.Paths.Files[found[2]]
		} else if found := pageHref.FindStringSubmatch(href); found != nil {
			to, inZip = r.site.Paths.Pages[found[1]]
		}
		if !inZip {
			// an address in full is a link wherever it is read, such as a page of another wiki
			if parsed, err := url.Parse(href); strings.HasPrefix(href, "#") || (err == nil && parsed.Scheme != "") {
				continue
			}
			unwrapNode(anchor)
			continue
		}
		anchor.Attr = []xhtml.Attribute{{Key: "href", Val: relative(r.entry.Path, to)}}
	}

	for _, image := range elements(root, func(n *xhtml.Node) bool { return n.DataAtom == atom.Img }) {
		src := attr(image, "src")
		if strings.HasPrefix(src, "data:") {
			continue
		}
		if found := fileSrc.FindStringSubmatch(src); found != nil {
			if to, ok := r.site.Paths.Files[found[2]]; ok {
				setAttr(image, "src", relative(r.entry.Path, to))
				continue
			}
		}
		// showing it would ask another server for it, so it is a link to it
		shown := attr(image, "alt")
		if parsed, err := url.Parse(src); err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") {
			if shown == "" {
				shown = src
			}
			if inside(image, atom.A) {
				replace(image, text(shown))
			} else {
				replace(image, textIn("a", shown, "href", src))
			}
			continue
		}
		replace(image, text(shown))
	}
}

// captions puts an image's caption, which is its title, under it
func captions(root *xhtml.Node) {
	for _, image := range elements(root, func(n *xhtml.Node) bool { return n.DataAtom == atom.Img }) {
		if caption := attr(image, "title"); caption != "" {
			frame := element("span", "class", "image-figure")
			image.Parent.InsertBefore(frame, image)
			image.Parent.RemoveChild(image)
			with(frame, image, textIn("span", caption, "class", "image-caption"))
		}
	}
}

// plainParts writes what only the app can act on as what a reader can read
func plainParts(root *xhtml.Node) {
	for _, node := range elements(root, func(*xhtml.Node) bool { return true }) {
		switch node.DataAtom {
		case atom.Span:
			if attr(node, "data-mention") != "" {
				unwrapNode(node)
			}
		case atom.Li:
			if attr(node, "role") == "checkbox" {
				box, class := "☐ ", "task"
				if attr(node, "aria-checked") == "true" {
					box, class = "☑ ", "task done"
				}
				node.Attr = []xhtml.Attribute{{Key: "class", Val: class}}
				node.InsertBefore(text(box), node.FirstChild)
			}
		case atom.Details:
			// paper can't open it
			setAttr(node, "open", "")
		case atom.Pre:
			if attr(node, "data-language") == embed.Language {
				address := strings.TrimSpace(strings.SplitN(strings.TrimSpace(textOf(node)), "\n", 2)[0])
				paragraph := element("p")
				if parsed, err := url.Parse(address); err == nil && parsed.Scheme == "https" {
					paragraph.AppendChild(textIn("a", address, "href", address))
				} else if address != "" {
					paragraph.AppendChild(text(fmt.Sprintf("Embed: %s", address)))
				}
				replace(node, paragraph)
			}
		}
	}
}

// capitalized is a status as it is read, from how it is stored
func capitalized(status string) string {
	if status == "" {
		return ""
	}

	return strings.ToUpper(status[:1]) + status[1:]
}
