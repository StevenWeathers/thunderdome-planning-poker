package azuredevops

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/importfile"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// pageSize is how many work items a page has. Each takes a call for its comments, if it has any.
	pageSize = 50
	// the most pages of an item's comments that are read, which is more than are kept, and how many are on one
	commentPages = 4
	commentSize  = 200
	// the version of the API that has comments, which is still a preview there
	commentsVersion = "7.0-preview.3"
)

// the kinds of work item that are not work: test plans and the like, requests for feedback and for review
const skippedTypes = `'Test Case','Test Plan','Test Suite','Shared Steps','Shared Parameter','Code Review Request',` +
	`'Code Review Response','Feedback Request','Feedback Response'`

var (
	// a project's name, then the areas under it, each of which is a name Azure DevOps takes without any of what would
	// have to be escaped
	nameSegment = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} _.()&+-]{0,63}$`)
	cursorOK    = regexp.MustCompile(`^[0-9]{1,12}$`)
	// the work item an address is of, which is how relations name them
	workItemPath = regexp.MustCompile(`(?i)/workItems/([0-9]{1,12})$`)
	// who a field names, in the old form that has the person's address in angle brackets
	oldIdentity = regexp.MustCompile(`^(.*?)\s*<([^<>]*)>$`)
)

// ValidContainerKey reports whether a key is a project, or the area path of one with the project first
func (c *client) ValidContainerKey(key string) bool {
	segments := strings.Split(key, `\`)
	if len(key) > 256 || len(segments) > 14 {
		return false
	}
	for _, segment := range segments {
		if !nameSegment.MatchString(segment) {
			return false
		}
	}

	return true
}

type relation struct {
	Rel        string `json:"rel"`
	URL        string `json:"url"`
	Attributes struct {
		Name         string    `json:"name"`
		Comment      string    `json:"comment"`
		ResourceSize int64     `json:"resourceSize"`
		CreatedDate  time.Time `json:"resourceCreatedDate"`
	} `json:"attributes"`
}

type workItem struct {
	ID        int        `json:"id"`
	Fields    fields     `json:"fields"`
	Relations []relation `json:"relations"`
	Links     struct {
		HTML struct{ Href string } `json:"html"`
	} `json:"_links"`
}

// Export returns a page of a project's work items, or of the area's under it, with everything an import needs, in the
// order of their IDs, which is the order they were made in. The cursor is the last ID of the page before.
func (c *client) Export(ctx context.Context, key string, cursor string) (thunderdome.ImportPage, error) {
	if !c.ValidContainerKey(key) || (cursor != "" && !cursorOK.MatchString(cursor)) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}
	after, _ := strconv.Atoi(cursor)
	project, _, inArea := strings.Cut(key, `\`)

	query := fmt.Sprintf(`SELECT [System.Id] FROM WorkItems WHERE [System.TeamProject] = '%s' AND [System.Id] > %d `+
		`AND [System.WorkItemType] NOT IN (%s)`, project, after, skippedTypes)
	if inArea {
		query += fmt.Sprintf(` AND [System.AreaPath] UNDER '%s'`, key)
	}
	query += ` ORDER BY [System.Id] ASC`

	var found struct {
		WorkItems []struct {
			ID int `json:"id"`
		} `json:"workItems"`
	}
	if _, err := c.call(ctx, "POST", "/"+url.PathEscape(project)+"/_apis/wit/wiql",
		url.Values{"$top": {strconv.Itoa(pageSize)}}, map[string]string{"query": query}, &found); errors.Is(err, errNotFound) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	} else if err != nil {
		return thunderdome.ImportPage{}, err
	}
	if len(found.WorkItems) == 0 {
		return thunderdome.ImportPage{Items: []thunderdome.ImportItem{}}, nil
	}

	ids := make([]string, len(found.WorkItems))
	for i, w := range found.WorkItems {
		ids[i] = strconv.Itoa(w.ID)
	}
	var read struct {
		Value []*workItem `json:"value"`
	}
	if _, err := c.get(ctx, "/_apis/wit/workitems", url.Values{
		"ids": {strings.Join(ids, ",")}, "$expand": {"all"}, "errorPolicy": {"omit"},
	}, &read); err != nil {
		return thunderdome.ImportPage{}, err
	}
	// one deleted since it was listed is left out
	read.Value = slices.DeleteFunc(read.Value, func(w *workItem) bool { return w == nil })
	slices.SortFunc(read.Value, func(a, b *workItem) int { return a.ID - b.ID })

	items := make([]thunderdome.ImportItem, len(read.Value))
	err := inParallel(len(read.Value), func(i int) error {
		item, err := c.item(ctx, read.Value[i])
		items[i] = item

		return err
	})
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	page := thunderdome.ImportPage{Items: items}
	if len(found.WorkItems) >= pageSize {
		page.NextCursor = ids[len(ids)-1]
	}

	return page, nil
}

// item makes an issue of a work item, reading its comments
func (c *client) item(ctx context.Context, found *workItem) (thunderdome.ImportItem, error) {
	f := found.Fields
	project := f.text("System.TeamProject")
	kind := f.text("System.WorkItemType")

	category, err := c.stateCategory(ctx, project, kind, f.text("System.State"))
	if err != nil {
		return thunderdome.ImportItem{}, err
	}
	sprints, err := c.iterations(ctx, project)
	if err != nil {
		return thunderdome.ImportItem{}, err
	}
	names, err := c.fieldNames(ctx)
	if err != nil {
		return thunderdome.ImportItem{}, err
	}

	item := c.build(found, category, sprints, names)

	if count, _ := f.number("System.CommentCount"); count > 0 {
		comments, more, err := c.comments(ctx, project, found.ID)
		if err != nil {
			return thunderdome.ImportItem{}, err
		}
		c.addComments(&item, comments, more)
	}

	return item, nil
}

// build makes an issue of what a work item says of itself
func (c *client) build(found *workItem, category string, sprints map[string]thunderdome.ImportSprint,
	names map[string]string,
) thunderdome.ImportItem {
	f := found.Fields
	id := strconv.Itoa(found.ID)
	project := f.text("System.TeamProject")
	kind := strings.TrimSpace(f.text("System.WorkItemType"))
	state := strings.TrimSpace(f.text("System.State"))

	item := thunderdome.ImportItem{
		ID: id, Key: id, URL: c.link(found, project), Title: strings.TrimSpace(f.text("System.Title")), Type: kind,
		IsSubTask: isSubTask(kind), Status: state, StatusCategory: category, Labels: make([]string, 0),
		Assignee: f.person("System.AssignedTo"), Reporter: f.person("System.CreatedBy"),
		Links: make([]thunderdome.ImportLink, 0), Sprints: make([]thunderdome.ImportSprint, 0),
		Releases: make([]thunderdome.ImportRelease, 0), Comments: make([]thunderdome.ImportComment, 0),
		CommentAuthors: make([]thunderdome.ImportPerson, 0), Attachments: make([]thunderdome.ImportAttachment, 0),
		CreatedAt: f.date("System.CreatedDate"), UpdatedAt: f.date("System.ChangedDate"),
		StartDate: day(f.date("Microsoft.VSTS.Scheduling.StartDate")),
		DueDate:   day(cmp.Or(f.date("Microsoft.VSTS.Scheduling.TargetDate"), f.date("Microsoft.VSTS.Scheduling.DueDate"))),
	}
	if item.Title == "" {
		item.Title = id
	}
	if category == thunderdome.ItemCategoryDone {
		item.ResolvedAt = cmp.Or(f.date("Microsoft.VSTS.Common.ClosedDate"), f.date("Microsoft.VSTS.Common.StateChangeDate"),
			item.UpdatedAt)
	}

	if priority, ok := f.number("Microsoft.VSTS.Common.Priority"); ok && priority >= 1 && priority <= 4 {
		item.Priority, item.PriorityRank = "Priority "+strconv.Itoa(int(priority)), int(priority)
	}
	// the points are named for the process: stories have points, features effort, and some teams use sizes
	for _, name := range []string{"StoryPoints", "Effort", "Size"} {
		if points, ok := f.number("Microsoft.VSTS.Scheduling." + name); ok {
			item.StoryPoints = strconv.FormatFloat(points, 'f', -1, 64)
			break
		}
	}

	// what the description says, each part under a heading when there is more than one
	parts := []struct{ heading, html string }{
		{"Description", f.text("System.Description")},
		{"Acceptance Criteria", f.text("Microsoft.VSTS.Common.AcceptanceCriteria")},
		{"Repro Steps", f.text("Microsoft.VSTS.TCM.ReproSteps")},
	}
	parts = slices.DeleteFunc(parts, func(p struct{ heading, html string }) bool { return strings.TrimSpace(p.html) == "" })
	var description strings.Builder
	for _, part := range parts {
		if len(parts) > 1 {
			description.WriteString("<h3>")
			description.WriteString(part.heading)
			description.WriteString("</h3>")
		}
		description.WriteString(part.html)
	}
	rendered := description.String()
	if !strings.Contains(rendered, "<") {
		rendered = plainHTML(rendered)
	}
	item.DescriptionHTML = portableHTML(rendered, c.site)
	item.DescriptionImagesHTML, item.Pictures = imagesOf(rendered, c.site)

	seen := map[string]bool{}
	addLabel := func(label string) {
		if label = strings.TrimSpace(label); label != "" && !seen[strings.ToLower(label)] {
			seen[strings.ToLower(label)] = true
			item.Labels = append(item.Labels, label)
		}
	}
	for tag := range strings.SplitSeq(f.text("System.Tags"), ";") {
		addLabel(tag)
	}
	// there are no components, so where the work is, below the project's own area, is a label
	if area := strings.TrimPrefix(f.text("System.AreaPath"), project); strings.Trim(area, `\`) != "" {
		addLabel(strings.ReplaceAll(strings.Trim(area, `\`), `\`, "/"))
	}

	if sprint, ok := sprints[strings.ToLower(f.text("System.IterationPath"))]; ok {
		item.Sprints = append(item.Sprints, sprint)
	}

	c.addRelations(&item, found.Relations)
	c.addFields(&item, f, names)

	return item
}

// isSubTask is for the kinds of work item that are the smallest part of another
func isSubTask(kind string) bool {
	switch strings.ToLower(kind) {
	case "task", "sub-task", "subtask":
		return true
	}

	return false
}

// link is the work item's address, which Azure DevOps gives
func (c *client) link(found *workItem, project string) string {
	address := cmp.Or(found.Links.HTML.Href,
		strings.TrimRight(c.site.String(), "/")+"/"+url.PathEscape(project)+"/_workitems/edit/"+strconv.Itoa(found.ID))
	link, err := thunderdome.NewItemWebLinkInput(address, "")
	if err != nil {
		return ""
	}

	return link.URL
}

func day(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	t = t.UTC()

	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// addRelations puts what a work item is linked to on the issue: its parent, the work items it is related to, waits
// for, or duplicates, the pages it points to and the files attached to it. Pull requests, builds and the like are not
// imported.
func (c *client) addRelations(item *thunderdome.ImportItem, relations []relation) {
	linked := map[string]bool{}
	for _, r := range relations {
		other := ""
		if m := workItemPath.FindStringSubmatch(r.URL); m != nil {
			other = m[1]
		}

		switch r.Rel {
		case "System.LinkTypes.Hierarchy-Reverse":
			item.ParentKey = other
		case "System.LinkTypes.Related":
			item.Links = appendLink(item.Links, "Related", other, true)
		// the successor is what waits for this one, the predecessor is what this waits for
		case "System.LinkTypes.Dependency-Forward":
			item.Links = appendLink(item.Links, "Blocks", other, true)
		case "System.LinkTypes.Dependency-Reverse":
			item.Links = appendLink(item.Links, "Blocks", other, false)
		// a duplicate points at the work item it duplicates
		case "System.LinkTypes.Duplicate-Forward":
			item.Links = appendLink(item.Links, "Duplicate", other, true)
		case "System.LinkTypes.Duplicate-Reverse":
			item.Links = appendLink(item.Links, "Duplicate", other, false)

		case "AttachedFile":
			address := attachment(c.site, r.URL)
			if address == "" {
				continue
			}
			if len(item.Attachments) >= thunderdome.ImportMaxAttachmentsPerItem {
				item.AttachmentsOver++
				continue
			}
			item.Attachments = append(item.Attachments, thunderdome.ImportAttachment{
				ID: address[strings.LastIndex(address, "/")+1:], Name: r.Attributes.Name, Size: r.Attributes.ResourceSize,
				URL: address, CreatedAt: r.Attributes.CreatedDate,
			})

		case "Hyperlink":
			title := cmp.Or(strings.TrimSpace(r.Attributes.Comment), "Link")
			if len([]rune(title)) > thunderdome.ItemWebLinkMaxTitleLength {
				title = string([]rune(title)[:thunderdome.ItemWebLinkMaxTitleLength])
			}
			link, err := thunderdome.NewItemWebLinkInput(r.URL, title)
			if err == nil && linked[link.URL] {
				continue
			}
			if err != nil || len(item.WebLinks) >= thunderdome.ItemWebLinkMaxPerItem {
				item.WebLinksOver++
				continue
			}
			linked[link.URL] = true
			item.WebLinks = append(item.WebLinks, thunderdome.ImportWebLink(link))
		}
	}
}

func appendLink(links []thunderdome.ImportLink, kind string, other string, outward bool) []thunderdome.ImportLink {
	if other == "" {
		return links
	}

	return append(links, thunderdome.ImportLink{Kind: kind, Key: other, Outward: outward})
}

// the fields besides those an issue has a place for that are kept, if the work item has them, for the project's own
// custom fields: the ratings of a bug or feature, and the time tracked, which a work item can't hold yet
var keptFields = []string{
	"Microsoft.VSTS.Common.Severity", "Microsoft.VSTS.Common.Risk", "Microsoft.VSTS.Common.BusinessValue",
	"Microsoft.VSTS.Common.TimeCriticality", "Microsoft.VSTS.Common.ValueArea", "Microsoft.VSTS.Scheduling.OriginalEstimate",
	"Microsoft.VSTS.Scheduling.CompletedWork", "Microsoft.VSTS.Scheduling.RemainingWork",
}

// addFields puts the work item's custom fields, and those kept, on the issue to be matched to the project's
func (c *client) addFields(item *thunderdome.ImportItem, f fields, names map[string]string) {
	refs := slices.Clone(keptFields)
	custom := make([]string, 0)
	for ref := range f {
		if strings.HasPrefix(ref, "Custom.") {
			custom = append(custom, ref)
		}
	}
	slices.Sort(custom)
	refs = append(refs, custom...)

	for _, ref := range refs {
		name := cmp.Or(names[ref], ref[strings.LastIndex(ref, ".")+1:])
		item.Fields = importfile.AppendField(item.Fields, name, f.display(ref))
	}
}

type comment struct {
	ID           int       `json:"id"`
	Text         string    `json:"text"`
	CreatedBy    identity  `json:"createdBy"`
	CreatedDate  time.Time `json:"createdDate"`
	ModifiedDate time.Time `json:"modifiedDate"`
	IsDeleted    bool      `json:"isDeleted"`
}

// comments reads the first pages of a work item's comments, oldest first, and whether there are more
func (c *client) comments(ctx context.Context, project string, id int) ([]comment, bool, error) {
	var all []comment
	token := ""
	for range commentPages {
		query := url.Values{"$top": {strconv.Itoa(commentSize)}, "order": {"asc"}, "api-version": {commentsVersion}}
		if token != "" {
			query.Set("continuationToken", token)
		}
		var page struct {
			Comments          []comment `json:"comments"`
			ContinuationToken string    `json:"continuationToken"`
		}
		if _, err := c.get(ctx, "/"+url.PathEscape(project)+"/_apis/wit/workItems/"+strconv.Itoa(id)+"/comments", query,
			&page); errors.Is(err, errNotFound) {
			// taken away since the work item was read
			return all, false, nil
		} else if err != nil {
			return nil, false, err
		}
		all = append(all, page.Comments...)
		if token = page.ContinuationToken; token == "" {
			return all, false, nil
		}
	}

	return all, true, nil
}

// addComments puts the comments that can be imported on the issue, counting those that can't. unread is set when there
// were more than were read.
func (c *client) addComments(item *thunderdome.ImportItem, comments []comment, unread bool) {
	for _, found := range comments {
		if found.IsDeleted {
			continue
		}
		if len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem {
			item.CommentsOver++
			continue
		}
		rendered := found.Text
		if !strings.Contains(rendered, "<") {
			rendered = plainHTML(rendered)
		}
		body := portableHTML(rendered, c.site)
		if strings.TrimSpace(text(body)) == "" || len(body) > thunderdome.ImportCommentMaxBytes {
			item.CommentsOver++
			continue
		}

		imported := thunderdome.ImportComment{
			ID: strconv.Itoa(found.ID), BodyHTML: body, Author: found.CreatedBy.person(), CreatedAt: found.CreatedDate,
			UpdatedAt: cmp.Or(found.ModifiedDate, found.CreatedDate),
		}
		if pictures, n := imagesOf(rendered, c.site); n > 0 {
			imported.ImagesHTML = pictures
			item.Pictures += n
		}
		item.Comments = append(item.Comments, imported)
		if author := imported.Author; author != nil && !hasAuthor(item.CommentAuthors, *author) {
			item.CommentAuthors = append(item.CommentAuthors, *author)
		}
	}
	if unread {
		item.CommentsMissing = true
	}
	item.CommentCount = len(item.Comments)
}

func hasAuthor(authors []thunderdome.ImportPerson, author thunderdome.ImportPerson) bool {
	for _, known := range authors {
		if known.Key() == author.Key() {
			return true
		}
	}

	return false
}

// identity is a person as Azure DevOps names them, whose unique name is their sign in, which is their email for the
// accounts of an organization
type identity struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	UniqueName  string `json:"uniqueName"`
}

func (i identity) person() *thunderdome.ImportPerson {
	if i.ID == "" && i.DisplayName == "" && i.UniqueName == "" {
		return nil
	}
	person := &thunderdome.ImportPerson{ID: cmp.Or(i.ID, i.UniqueName), Name: cmp.Or(i.DisplayName, i.UniqueName)}
	if strings.Contains(i.UniqueName, "@") {
		person.Email = i.UniqueName
	}

	return person
}

// fields are the values of a work item by the reference names of their fields
type fields map[string]json.RawMessage

func (f fields) text(name string) string {
	var value string
	if err := json.Unmarshal(f[name], &value); err != nil {
		return ""
	}

	return value
}

func (f fields) number(name string) (float64, bool) {
	var value float64
	if err := json.Unmarshal(f[name], &value); err != nil {
		return 0, false
	}

	return value, true
}

func (f fields) date(name string) time.Time {
	var value time.Time
	if err := json.Unmarshal(f[name], &value); err != nil {
		return time.Time{}
	}

	return value
}

// person is who a field names. Servers of older versions say it as a name with the address in angle brackets.
func (f fields) person(name string) *thunderdome.ImportPerson {
	var who identity
	if err := json.Unmarshal(f[name], &who); err == nil {
		return who.person()
	}
	if m := oldIdentity.FindStringSubmatch(f.text(name)); m != nil {
		return identity{DisplayName: strings.TrimSpace(m[1]), UniqueName: m[2]}.person()
	}
	if value := strings.TrimSpace(f.text(name)); value != "" {
		return identity{DisplayName: value}.person()
	}

	return nil
}

// display is a value as it is shown, without markup, empty when it isn't something that is
func (f fields) display(name string) string {
	raw, ok := f[name]
	if !ok {
		return ""
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return ""
	}

	switch v := value.(type) {
	case string:
		return text(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		if v {
			return "Yes"
		}
		return "No"
	case map[string]any:
		if who := f.person(name); who != nil {
			return who.Name
		}
	}

	return ""
}
