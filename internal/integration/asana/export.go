package asana

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/importfile"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// pageSize is how many tasks of a section a page has, with their subtasks. A task takes a few calls, so a page stays
	// within what Asana lets a token make in a minute, or waits.
	pageSize = 20
	// the most subtasks read for one task, and how deep they are followed, which is more than a work item has
	maxSubtasks = 100
	maxDepth    = 5
	// the most pages of stories read for a task, which is more than are kept
	storyPages = 6
	storySize  = 100
	// what a task becomes when it has no section, and when it is done, whatever its section
	noSection = "No section"
	doneName  = "Completed"
)

// what the tasks of a section are asked for, which is everything an import needs besides their stories and files
const taskFields = "name,notes,html_notes,completed,completed_at,created_at,modified_at,start_on,due_on,due_at," +
	"permalink_url,resource_subtype,num_subtasks,parent.gid,assignee.gid,assignee.name,assignee.email," +
	"created_by.gid,created_by.name,created_by.email,tags.name,dependencies.gid,memberships.project.gid," +
	"custom_fields.name,custom_fields.resource_subtype,custom_fields.display_value,custom_fields.number_value," +
	"custom_fields.enum_value.name,custom_fields.enum_options.name"

var (
	projectGID = regexp.MustCompile(`^[0-9]{1,32}$`)
	// a section's place in the project, a colon, and the offset into the section that Asana gave, which is its own text
	cursorOK = regexp.MustCompile(`^[0-9]{1,4}:[^\s"\\]{0,1000}$`)
)

// ValidContainerKey reports whether a key is a project's ID
func (c *client) ValidContainerKey(key string) bool { return projectGID.MatchString(key) }

type person struct {
	GID   string `json:"gid"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type customField struct {
	Name            string       `json:"name"`
	ResourceSubtype string       `json:"resource_subtype"`
	DisplayValue    string       `json:"display_value"`
	NumberValue     *float64     `json:"number_value"`
	EnumValue       *namedThing  `json:"enum_value"`
	EnumOptions     []namedThing `json:"enum_options"`
}

type task struct {
	GID             string        `json:"gid"`
	Name            string        `json:"name"`
	Notes           string        `json:"notes"`
	HTMLNotes       string        `json:"html_notes"`
	Completed       bool          `json:"completed"`
	CompletedAt     *time.Time    `json:"completed_at"`
	CreatedAt       time.Time     `json:"created_at"`
	ModifiedAt      time.Time     `json:"modified_at"`
	StartOn         string        `json:"start_on"`
	DueOn           string        `json:"due_on"`
	DueAt           *time.Time    `json:"due_at"`
	PermalinkURL    string        `json:"permalink_url"`
	ResourceSubtype string        `json:"resource_subtype"`
	NumSubtasks     int           `json:"num_subtasks"`
	Parent          *person       `json:"parent"`
	Assignee        *person       `json:"assignee"`
	CreatedBy       *person       `json:"created_by"`
	Tags            []namedThing  `json:"tags"`
	Dependencies    []namedThing  `json:"dependencies"`
	Memberships     []membership  `json:"memberships"`
	CustomFields    []customField `json:"custom_fields"`
}

type membership struct {
	Project *namedThing `json:"project"`
}

// inProject reports whether a task is one of those a project lists itself
func (t task) inProject(project string) bool {
	for _, m := range t.Memberships {
		if m.Project != nil && m.Project.GID == project {
			return true
		}
	}

	return false
}

// Export returns a page of a project's tasks with everything an import needs, in the order of the project's sections
// and of the tasks within them, which is what ranks them. A task is followed by its subtasks. The cursor says which
// section the next page is of and where in it.
func (c *client) Export(ctx context.Context, key string, cursor string) (thunderdome.ImportPage, error) {
	if !c.ValidContainerKey(key) || (cursor != "" && !cursorOK.MatchString(cursor)) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}
	at, offset := 0, ""
	if cursor != "" {
		n, rest, _ := strings.Cut(cursor, ":")
		at, _ = strconv.Atoi(n)
		offset = rest
	}

	var sections []namedThing
	if _, err := c.get(ctx, "/projects/"+key+"/sections", url.Values{"opt_fields": {"name"}, "limit": {"100"}},
		&sections); errors.Is(err, errNotFound) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	} else if err != nil {
		return thunderdome.ImportPage{}, err
	}
	if at >= len(sections) {
		return thunderdome.ImportPage{Items: []thunderdome.ImportItem{}}, nil
	}
	section := sections[at]

	query := url.Values{"opt_fields": {taskFields}, "limit": {strconv.Itoa(pageSize)}}
	if offset != "" {
		query.Set("offset", offset)
	}
	var tasks []task
	next, err := c.get(ctx, "/sections/"+url.PathEscape(section.GID)+"/tasks", query, &tasks)
	if errors.Is(err, errNotFound) {
		// taken away since the sections were listed
		tasks, next = nil, ""
	} else if err != nil {
		return thunderdome.ImportPage{}, err
	}

	status := cmp.Or(strings.TrimSpace(section.Name), noSection)
	found := make([][]thunderdome.ImportItem, len(tasks))
	err = inParallel(len(tasks), func(i int) error {
		items, err := c.tree(ctx, key, tasks[i], status, 1)
		if errors.Is(err, errNotFound) {
			// deleted since it was listed
			return nil
		}
		found[i] = items

		return err
	})
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	page := thunderdome.ImportPage{Items: make([]thunderdome.ImportItem, 0, len(tasks))}
	for _, items := range found {
		page.Items = append(page.Items, items...)
	}
	switch {
	case next != "":
		page.NextCursor = strconv.Itoa(at) + ":" + next
	case at+1 < len(sections):
		page.NextCursor = strconv.Itoa(at+1) + ":"
	}

	return page, nil
}

// tree makes an issue of a task and of its subtasks after it, those the project lists itself being left to be read where
// it lists them
func (c *client) tree(ctx context.Context, project string, found task, status string, depth int) ([]thunderdome.ImportItem, error) {
	item, err := c.item(ctx, found, status)
	if err != nil {
		return nil, err
	}
	items := []thunderdome.ImportItem{item}
	if found.NumSubtasks == 0 || depth >= maxDepth {
		return items, nil
	}

	var subtasks []task
	if _, err := c.get(ctx, "/tasks/"+url.PathEscape(found.GID)+"/subtasks", url.Values{
		"opt_fields": {taskFields}, "limit": {strconv.Itoa(maxSubtasks)},
	}, &subtasks); errors.Is(err, errNotFound) {
		return items, nil
	} else if err != nil {
		return nil, err
	}
	for _, sub := range subtasks {
		if sub.inProject(project) {
			continue
		}
		below, err := c.tree(ctx, project, sub, status, depth+1)
		if errors.Is(err, errNotFound) {
			continue
		} else if err != nil {
			return nil, err
		}
		items = append(items, below...)
	}

	return items, nil
}

type story struct {
	GID             string    `json:"gid"`
	CreatedAt       time.Time `json:"created_at"`
	CreatedBy       *person   `json:"created_by"`
	ResourceSubtype string    `json:"resource_subtype"`
	Text            string    `json:"text"`
	HTMLText        string    `json:"html_text"`
}

type attachment struct {
	GID             string    `json:"gid"`
	Name            string    `json:"name"`
	Host            string    `json:"host"`
	ResourceSubtype string    `json:"resource_subtype"`
	Size            int64     `json:"size"`
	CreatedAt       time.Time `json:"created_at"`
	CreatedBy       *person   `json:"created_by"`
	ViewURL         string    `json:"view_url"`
	PermanentURL    string    `json:"permanent_url"`
}

// item reads the rest of a task, its comments and files, and makes an issue of it
func (c *client) item(ctx context.Context, found task, status string) (thunderdome.ImportItem, error) {
	var stories []story
	more := false
	offset := ""
	for range storyPages {
		query := url.Values{
			"opt_fields": {"created_at,created_by.gid,created_by.name,created_by.email,resource_subtype,text,html_text"},
			"limit":      {strconv.Itoa(storySize)},
		}
		if offset != "" {
			query.Set("offset", offset)
		}
		var page []story
		next, err := c.get(ctx, "/tasks/"+url.PathEscape(found.GID)+"/stories", query, &page)
		if err != nil {
			return thunderdome.ImportItem{}, err
		}
		stories = append(stories, page...)
		if more = next != ""; !more {
			break
		}
		offset = next
	}

	var files []attachment
	if _, err := c.get(ctx, "/attachments", url.Values{
		"parent": {found.GID}, "limit": {"100"},
		"opt_fields": {"name,host,resource_subtype,size,created_at,created_by.gid,created_by.name,view_url,permanent_url"},
	}, &files); err != nil {
		return thunderdome.ImportItem{}, err
	}

	item := c.build(found, status)
	c.addComments(&item, stories, more)
	c.addFiles(&item, files)

	return item, nil
}

func personOf(p *person) *thunderdome.ImportPerson {
	if p == nil || (p.GID == "" && p.Name == "") {
		return nil
	}

	return &thunderdome.ImportPerson{ID: p.GID, Name: p.Name, Email: p.Email}
}

// build makes an issue of what a task says of itself
func (c *client) build(found task, status string) thunderdome.ImportItem {
	item := thunderdome.ImportItem{
		ID: found.GID, Key: found.GID, URL: c.link(found), Title: strings.TrimSpace(found.Name),
		DescriptionHTML: textHTML(found.HTMLNotes, found.Notes), Type: "Task", Status: status,
		StatusCategory: importfile.StatusCategory(status), Labels: make([]string, 0, len(found.Tags)),
		Assignee: personOf(found.Assignee), Reporter: personOf(found.CreatedBy),
		Links: make([]thunderdome.ImportLink, 0), Sprints: make([]thunderdome.ImportSprint, 0),
		Releases: make([]thunderdome.ImportRelease, 0), Comments: make([]thunderdome.ImportComment, 0),
		CommentAuthors: make([]thunderdome.ImportPerson, 0), Attachments: make([]thunderdome.ImportAttachment, 0),
		StartDate: day(found.StartOn), DueDate: day(found.DueOn), CreatedAt: found.CreatedAt, UpdatedAt: found.ModifiedAt,
	}
	if item.DueDate.IsZero() && found.DueAt != nil {
		item.DueDate = found.DueAt.UTC().Truncate(24 * time.Hour)
	}
	if item.Title == "" {
		item.Title = found.GID
	}

	// the type is what Asana says the task is, and a subtask is one whatever else it is
	switch found.ResourceSubtype {
	case "milestone":
		item.Type = "Milestone"
	case "approval":
		item.Type = "Approval"
	}
	if found.Parent != nil && found.Parent.GID != "" {
		item.ParentKey = found.Parent.GID
		if item.Type == "Task" {
			item.Type, item.IsSubTask = "Subtask", true
		}
	}

	// a task that is done is so whatever its section, in a status of its own for the import to match
	if found.Completed {
		item.Status, item.StatusCategory = doneName, thunderdome.ItemCategoryDone
		if found.CompletedAt != nil {
			item.ResolvedAt = *found.CompletedAt
		}
	}

	seen := map[string]bool{}
	for _, tag := range found.Tags {
		if name := strings.TrimSpace(tag.Name); name != "" && !seen[name] {
			seen[name] = true
			item.Labels = append(item.Labels, name)
		}
	}
	// the dependencies are the tasks this one waits for, and each pair is said from this end only
	for _, dependency := range found.Dependencies {
		if dependency.GID != "" {
			item.Links = append(item.Links, thunderdome.ImportLink{Kind: "Blocks", Key: dependency.GID})
		}
	}

	c.addFields(&item, found.CustomFields)

	return item
}

// addFields puts the task's custom fields on the issue: the one that says how urgent it is as its priority, one that
// estimates it as its points, and the others to be matched to the project's custom fields
func (c *client) addFields(item *thunderdome.ImportItem, fields []customField) {
	for _, field := range fields {
		name := strings.ToLower(strings.TrimSpace(field.Name))
		switch {
		case field.ResourceSubtype == "enum" && name == "priority":
			if field.EnumValue != nil && strings.TrimSpace(field.EnumValue.Name) != "" && item.Priority == "" {
				item.Priority = strings.TrimSpace(field.EnumValue.Name)
				// the options are listed from the most urgent, as Asana's own priority field has them
				for i, option := range field.EnumOptions {
					if option.GID == field.EnumValue.GID {
						item.PriorityRank = i + 1
					}
				}
			}
		case field.ResourceSubtype == "number" && estimateName(name):
			if field.NumberValue != nil && item.StoryPoints == "" {
				item.StoryPoints = strconv.FormatFloat(*field.NumberValue, 'f', -1, 64)
			}
		default:
			item.Fields = importfile.AppendField(item.Fields, field.Name, field.DisplayValue)
		}
	}
}

// estimateName is whether a number field is the usual name of an estimate
func estimateName(name string) bool {
	switch name {
	case "story points", "story point", "points", "estimate", "story point estimate", "estimate (points)", "effort":
		return true
	}

	return false
}

func day(value string) time.Time {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}
	}

	return date
}

// link is the task's address, which Asana gives
func (c *client) link(found task) string {
	address, err := thunderdome.NewItemWebLinkInput(found.PermalinkURL, "")
	if err != nil {
		return ""
	}

	return address.URL
}

// addComments puts the comments among a task's stories on the issue, the others being what Asana says happened
func (c *client) addComments(item *thunderdome.ImportItem, stories []story, unread bool) {
	for _, found := range stories {
		if found.ResourceSubtype != "comment_added" {
			continue
		}
		if len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem {
			item.CommentsOver++
			continue
		}
		body := textHTML(found.HTMLText, found.Text)
		if body == "" || len(body) > thunderdome.ImportCommentMaxBytes {
			item.CommentsOver++
			continue
		}

		imported := thunderdome.ImportComment{
			ID: found.GID, BodyHTML: body, Author: personOf(found.CreatedBy), CreatedAt: found.CreatedAt,
			UpdatedAt: found.CreatedAt,
		}
		item.Comments = append(item.Comments, imported)
		if author := imported.Author; author != nil && !hasAuthor(item.CommentAuthors, *author) {
			item.CommentAuthors = append(item.CommentAuthors, *author)
		}
	}
	// there were stories that weren't read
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

// addFiles puts what is attached to a task on the issue: the files Asana holds are kept to be copied when the import is
// asked to, and what is only linked from elsewhere is a web link
func (c *client) addFiles(item *thunderdome.ImportItem, files []attachment) {
	linked := map[string]bool{}
	for _, file := range files {
		if file.Host == "asana" || (file.Host == "" && file.ResourceSubtype == "asana") {
			if file.GID == "" {
				continue
			}
			if len(item.Attachments) >= thunderdome.ImportMaxAttachmentsPerItem {
				item.AttachmentsOver++
				continue
			}
			held := thunderdome.ImportAttachment{
				ID: file.GID, Name: file.Name, Size: file.Size, CreatedAt: file.CreatedAt,
				// the file is asked for by this, as the address Asana gives to download from stops working
				URL: c.api + "/attachments/" + file.GID, Author: personOf(file.CreatedBy),
			}
			item.Attachments = append(item.Attachments, held)
			continue
		}

		title := cmp.Or(strings.TrimSpace(file.Name), "Attachment")
		if len([]rune(title)) > thunderdome.ItemWebLinkMaxTitleLength {
			title = string([]rune(title)[:thunderdome.ItemWebLinkMaxTitleLength])
		}
		link, err := thunderdome.NewItemWebLinkInput(cmp.Or(file.PermanentURL, file.ViewURL), title)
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
