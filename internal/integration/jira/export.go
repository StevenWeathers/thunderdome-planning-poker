package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// a project key is placed in a query, so nothing but a key is let through
var projectKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_]{0,99}$`)

// the most issues one page of an export holds
const exportPageSize = 100

// the custom field Jira Data Center links an issue to its epic with
const epicLinkType = "com.pyxis.greenhopper.jira:gh-epic-link"

// the custom field that lists the sprints an issue has been in
const sprintType = "com.pyxis.greenhopper.jira:gh-sprint"

// jiraTime is how Jira writes a moment, with an offset that has no colon
const jiraTime = "2006-01-02T15:04:05.000-0700"

type jiraPerson struct {
	AccountID    string `json:"accountId"`
	Key          string `json:"key"`
	Name         string `json:"name"`
	DisplayName  string `json:"displayName"`
	EmailAddress string `json:"emailAddress"`
}

type jiraIssue struct {
	ID     string                     `json:"id"`
	Key    string                     `json:"key"`
	Fields map[string]json.RawMessage `json:"fields"`
	// RenderedFields has the descriptions, and the comments, as HTML
	RenderedFields struct {
		Description string `json:"description"`
		Comment     struct {
			Comments []struct {
				ID   string `json:"id"`
				Body string `json:"body"`
			} `json:"comments"`
		} `json:"comment"`
	} `json:"renderedFields"`
}

// jiraComment is a comment as Jira gives it, whose body is in its own markup or document format
type jiraComment struct {
	ID           string          `json:"id"`
	Author       *jiraPerson     `json:"author"`
	Body         json.RawMessage `json:"body"`
	RenderedBody string          `json:"renderedBody"`
	Created      string          `json:"created"`
	Updated      string          `json:"updated"`
	// Visibility is set for a comment that only some groups or roles can see
	Visibility *struct {
		Type string `json:"type"`
	} `json:"visibility"`
	// JSDPublic is false for an internal comment of a service project, which the customer can't see
	JSDPublic *bool `json:"jsdPublic"`
}

type jiraComments struct {
	Comments   []jiraComment `json:"comments"`
	Total      int           `json:"total"`
	StartAt    int           `json:"startAt"`
	MaxResults int           `json:"maxResults"`
}

// the most comments of one issue that are read, which is more than are kept to have the kept ones come first
const commentReadLimit = 1000

type jiraField struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Schema struct {
		Type   string `json:"type"`
		Custom string `json:"custom"`
	} `json:"schema"`
}

// exportFields are the fields of this site that the standard ones don't cover, which differ between sites
type exportFields struct {
	storyPoints string
	epicLink    string
	sprint      string
	// other are the custom fields nothing else reads
	other []jiraField
	// priorities are the places priorities have in the site's own order, 1 being the highest
	priorities map[string]int
}

// Export returns a page of the issues of a project with everything an import needs, oldest first
func (c *client) Export(ctx context.Context, projectKey string, cursor string) (thunderdome.ImportPage, error) {
	if !projectKeyPattern.MatchString(projectKey) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}
	jira, err := c.open(ctx)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}
	custom, err := c.exportFields(ctx, jira)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	fields := []string{
		"summary", "description", "issuetype", "status", "priority", "labels", "parent", "assignee", "reporter",
		"issuelinks", "created", "updated", "comment", "fixVersions", "resolutiondate", "attachment",
	}
	for _, id := range []string{custom.storyPoints, custom.epicLink, custom.sprint} {
		if id != "" {
			fields = append(fields, id)
		}
	}
	for _, field := range custom.other {
		fields = append(fields, field.ID)
	}
	query := url.Values{
		"jql":        {fmt.Sprintf(`project = "%s" ORDER BY created ASC, key ASC`, projectKey)},
		"fields":     {strings.Join(fields, ",")},
		"expand":     {"renderedFields"},
		"maxResults": {strconv.Itoa(exportPageSize)},
	}

	var issues []jiraIssue
	next := ""
	if c.conn.Provider == thunderdome.ProviderJiraCloud {
		if cursor != "" {
			query.Set("nextPageToken", cursor)
		}
		var page struct {
			Issues        []jiraIssue `json:"issues"`
			NextPageToken string      `json:"nextPageToken"`
		}
		if err := jira.Call(ctx, http.MethodGet, "search/jql?"+query.Encode(), nil, &page); err != nil {
			return thunderdome.ImportPage{}, translate(err)
		}
		issues, next = page.Issues, page.NextPageToken
	} else {
		start := 0
		if cursor != "" {
			if start, err = strconv.Atoi(cursor); err != nil || start < 0 {
				return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
			}
		}
		query.Set("startAt", strconv.Itoa(start))
		var page struct {
			Issues []jiraIssue `json:"issues"`
			Total  int         `json:"total"`
		}
		if err := jira.Call(ctx, http.MethodGet, "search?"+query.Encode(), nil, &page); err != nil {
			return thunderdome.ImportPage{}, translate(err)
		}
		issues = page.Issues
		if end := start + len(issues); len(issues) > 0 && end < page.Total {
			next = strconv.Itoa(end)
		}
	}

	items := make([]thunderdome.ImportItem, 0, len(issues))
	for _, issue := range issues {
		item := c.importItem(issue, custom)
		comments, err := c.comments(ctx, jira, issue)
		if err != nil {
			return thunderdome.ImportPage{}, err
		}
		c.setComments(&item, comments)
		items = append(items, item)
	}

	return thunderdome.ImportPage{Items: items, NextCursor: next}, nil
}

// exportFields finds this site's story points and epic link fields, whose ids differ between sites
func (c *client) exportFields(ctx context.Context, jira api) (exportFields, error) {
	var all []jiraField
	if err := jira.Call(ctx, http.MethodGet, "field", nil, &all); err != nil {
		return exportFields{}, translate(err)
	}

	var found exportFields
	found.priorities = c.priorityOrder(ctx, jira)
	for _, field := range all {
		if !customField.MatchString(field.ID) {
			continue
		}
		name := strings.ToLower(field.Name)
		switch {
		case field.Schema.Custom == epicLinkType:
			found.epicLink = field.ID
		case field.Schema.Custom == sprintType:
			found.sprint = field.ID
		case field.Schema.Type == "number" &&
			(field.Schema.Custom == storyPointsType || name == "story points" || name == "story point estimate"):
			// the one Jira's own boards use wins over another that is named alike
			if found.storyPoints == "" || field.Schema.Custom == storyPointsType {
				found.storyPoints = field.ID
			}
		}
	}

	found.other = otherFields(all, map[string]bool{found.storyPoints: true, found.epicLink: true, found.sprint: true})

	return found, nil
}

func (c *client) importItem(issue jiraIssue, custom exportFields) thunderdome.ImportItem {
	item := thunderdome.ImportItem{
		ID: issue.ID, Key: issue.Key, URL: c.browseURL(issue.Key), Labels: []string{}, Links: []thunderdome.ImportLink{},
		Sprints: []thunderdome.ImportSprint{}, Releases: []thunderdome.ImportRelease{},
	}
	read := func(name string, out any) bool {
		raw, ok := issue.Fields[name]
		return ok && string(raw) != "null" && json.Unmarshal(raw, out) == nil
	}

	read("summary", &item.Title)
	item.DescriptionHTML = portableHTML(issue.RenderedFields.Description, c.conn.BaseURL)
	item.DescriptionImagesHTML, item.Pictures = imagesOf(issue.RenderedFields.Description, c.conn.BaseURL)
	read("labels", &item.Labels)
	if item.Labels == nil {
		item.Labels = []string{}
	}

	var named struct {
		Name     string `json:"name"`
		Subtask  bool   `json:"subtask"`
		Category struct {
			Key string `json:"key"`
		} `json:"statusCategory"`
	}
	if read("issuetype", &named) {
		item.Type, item.IsSubTask = named.Name, named.Subtask
	}
	named.Category.Key = ""
	if read("status", &named) {
		item.Status = named.Name
		// Jira calls the categories new, indeterminate and done
		switch named.Category.Key {
		case "new":
			item.StatusCategory = thunderdome.ItemCategoryToDo
		case "done":
			item.StatusCategory = thunderdome.ItemCategoryDone
		default:
			item.StatusCategory = thunderdome.ItemCategoryInProgress
		}
	}
	named.Name = ""
	if read("priority", &named) {
		item.Priority = named.Name
		item.PriorityRank = custom.priorities[named.Name]
	}

	var parent struct {
		Key string `json:"key"`
	}
	if read("parent", &parent) {
		item.ParentKey = parent.Key
	}
	if custom.epicLink != "" && item.ParentKey == "" {
		read(custom.epicLink, &item.ParentKey)
	}
	if custom.storyPoints != "" {
		var points float64
		if read(custom.storyPoints, &points) && points >= 0 {
			item.StoryPoints = strconv.FormatFloat(points, 'f', -1, 64)
		}
	}

	if custom.sprint != "" {
		if raw, ok := issue.Fields[custom.sprint]; ok {
			item.Sprints = parseSprints(raw)
		}
	}
	if raw, ok := issue.Fields["fixVersions"]; ok {
		item.Releases = parseReleases(raw)
	}
	var resolved string
	if read("resolutiondate", &resolved) {
		item.ResolvedAt = parseJiraTime(resolved)
	}

	item.Assignee = person(issue, "assignee")
	item.Reporter = person(issue, "reporter")

	var links []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
		InwardIssue  *struct{ Key string } `json:"inwardIssue"`
		OutwardIssue *struct{ Key string } `json:"outwardIssue"`
	}
	read("issuelinks", &links)
	for _, link := range links {
		// an outward issue is the other end of a link this issue is the source of
		if link.OutwardIssue != nil {
			item.Links = append(item.Links, thunderdome.ImportLink{Kind: link.Type.Name, Key: link.OutwardIssue.Key, Outward: true})
		} else if link.InwardIssue != nil {
			item.Links = append(item.Links, thunderdome.ImportLink{Kind: link.Type.Name, Key: link.InwardIssue.Key})
		}
	}

	c.setAttachments(&item, read)
	item.Fields = importedFields(issue, custom.other)

	var moment string
	if read("created", &moment) {
		item.CreatedAt, _ = time.Parse(jiraTime, moment)
	}
	if read("updated", &moment) {
		item.UpdatedAt, _ = time.Parse(jiraTime, moment)
	}

	return item
}

// person reads who a field names, nil when nobody
func person(issue jiraIssue, field string) *thunderdome.ImportPerson {
	raw, ok := issue.Fields[field]
	if !ok || string(raw) == "null" {
		return nil
	}
	var p jiraPerson
	if json.Unmarshal(raw, &p) != nil {
		return nil
	}

	return personOf(p)
}

// personOf is the person Jira describes
func personOf(p jiraPerson) *thunderdome.ImportPerson {
	id := p.AccountID
	if id == "" {
		id = p.Key
	}
	if id == "" {
		id = p.Name
	}
	if id == "" && p.DisplayName == "" {
		return nil
	}

	return &thunderdome.ImportPerson{ID: id, Name: p.DisplayName, Email: strings.TrimSpace(p.EmailAddress)}
}

// comments reads the comments of an issue with their bodies as HTML, asking Jira for those the search didn't give
func (c *client) comments(ctx context.Context, jira api, issue jiraIssue) ([]jiraComment, error) {
	var found jiraComments
	if raw, ok := issue.Fields["comment"]; ok && string(raw) != "null" {
		_ = json.Unmarshal(raw, &found)
	}
	// the search shows each body as HTML on the side
	rendered := make(map[string]string, len(issue.RenderedFields.Comment.Comments))
	for _, r := range issue.RenderedFields.Comment.Comments {
		rendered[r.ID] = r.Body
	}
	comments := found.Comments
	for i := range comments {
		comments[i].RenderedBody = rendered[comments[i].ID]
	}

	// a search shows the first of them, an issue with more has the rest asked for in pages
	for len(comments) < min(found.Total, commentReadLimit) && issueKey.MatchString(issue.Key) {
		var page jiraComments
		path := fmt.Sprintf("issue/%s/comment?expand=renderedBody&startAt=%d&maxResults=100", url.PathEscape(issue.Key), len(comments))
		if err := jira.Call(ctx, http.MethodGet, path, nil, &page); err != nil {
			return nil, translate(err)
		}
		if len(page.Comments) == 0 {
			break
		}
		comments = append(comments, page.Comments...)
	}

	return comments, nil
}

// setComments puts the comments that can be imported on the item, counting those that can't
func (c *client) setComments(item *thunderdome.ImportItem, comments []jiraComment) {
	item.Comments, item.CommentAuthors = []thunderdome.ImportComment{}, []thunderdome.ImportPerson{}
	for _, comment := range comments {
		switch {
		case comment.Visibility != nil || (comment.JSDPublic != nil && !*comment.JSDPublic):
			// shown to those it was written for here, which isn't who can open the project
			item.CommentsRestricted++
			continue
		case len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem:
			item.CommentsOver++
			continue
		}

		body := portableHTML(comment.RenderedBody, c.conn.BaseURL)
		if body == "" {
			// Data Center writes a comment as text, which is shown as it is written
			var text string
			if json.Unmarshal(comment.Body, &text) == nil && strings.TrimSpace(text) != "" {
				body = "<p>" + strings.ReplaceAll(html.EscapeString(strings.TrimSpace(text)), "\n", "<br>") + "</p>"
			}
		}
		if body == "" || len(body) > thunderdome.ImportCommentMaxBytes {
			item.CommentsOver++
			continue
		}

		imported := thunderdome.ImportComment{ID: comment.ID, BodyHTML: body}
		if pictures, n := imagesOf(comment.RenderedBody, c.conn.BaseURL); n > 0 {
			imported.ImagesHTML = pictures
			item.Pictures += n
		}
		imported.CreatedAt, _ = time.Parse(jiraTime, comment.Created)
		imported.UpdatedAt, _ = time.Parse(jiraTime, comment.Updated)
		if comment.Author != nil {
			imported.Author = personOf(*comment.Author)
		}
		item.Comments = append(item.Comments, imported)
		if imported.Author != nil && !slices.ContainsFunc(item.CommentAuthors, func(p thunderdome.ImportPerson) bool {
			return p.Key() == imported.Author.Key()
		}) {
			item.CommentAuthors = append(item.CommentAuthors, *imported.Author)
		}
	}
	item.CommentCount = len(item.Comments)
}

// the ways Jira writes a moment and a day
var jiraTimeLayouts = []string{time.RFC3339Nano, jiraTime, "2006-01-02T15:04:05.000Z", "2006-01-02T15:04:05Z", "2006-01-02"}

// parseJiraTime reads a moment or day Jira wrote, zero when it isn't one
func parseJiraTime(text string) time.Time {
	text = strings.TrimSpace(text)
	for _, layout := range jiraTimeLayouts {
		if t, err := time.Parse(layout, text); err == nil {
			return t
		}
	}

	return time.Time{}
}

// parseReleases reads the versions an issue is to be fixed in
func parseReleases(raw json.RawMessage) []thunderdome.ImportRelease {
	var versions []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Released    bool   `json:"released"`
		StartDate   string `json:"startDate"`
		ReleaseDate string `json:"releaseDate"`
	}
	releases := []thunderdome.ImportRelease{}
	if json.Unmarshal(raw, &versions) != nil {
		return releases
	}
	for _, v := range versions {
		if strings.TrimSpace(v.Name) == "" {
			continue
		}
		releases = append(releases, thunderdome.ImportRelease{
			ID: v.ID, Name: strings.TrimSpace(v.Name), Description: strings.TrimSpace(v.Description), Released: v.Released,
			StartDate: parseJiraTime(v.StartDate), ReleaseDate: parseJiraTime(v.ReleaseDate),
		})
	}

	return releases
}

// the parts of a sprint that Data Center writes as text: Sprint@1a2b[id=1,state=CLOSED,name=Sprint 1,goal=<null>,...]
var sprintParts = regexp.MustCompile(`,\s*([A-Za-z]+)=`)

// parseSprints reads the sprints of an issue, which Jira Cloud gives as objects and Data Center as text
func parseSprints(raw json.RawMessage) []thunderdome.ImportSprint {
	var elements []json.RawMessage
	sprints := []thunderdome.ImportSprint{}
	if json.Unmarshal(raw, &elements) != nil {
		return sprints
	}
	for _, element := range elements {
		values := map[string]string{}
		var text string
		var object map[string]any
		switch {
		case json.Unmarshal(element, &object) == nil && object != nil:
			for key, value := range object {
				switch v := value.(type) {
				case string:
					values[key] = v
				case float64:
					values[key] = strconv.FormatInt(int64(v), 10)
				}
			}
		case json.Unmarshal(element, &text) == nil:
			start, end := strings.Index(text, "["), strings.LastIndex(text, "]")
			if start < 0 || end <= start {
				continue
			}
			inner := text[start+1 : end]
			// a value may hold commas, so it ends where the next name= begins
			matches := sprintParts.FindAllStringSubmatchIndex(inner, -1)
			pairs := []string{}
			previous := 0
			for _, m := range matches {
				pairs = append(pairs, inner[previous:m[0]])
				previous = m[0] + 1
			}
			pairs = append(pairs, inner[previous:])
			for _, pair := range pairs {
				name, value, ok := strings.Cut(strings.TrimSpace(pair), "=")
				if ok && value != "<null>" {
					values[name] = value
				}
			}
		default:
			continue
		}

		if values["id"] == "" || strings.TrimSpace(values["name"]) == "" {
			continue
		}
		state := strings.ToLower(values["state"])
		if state != thunderdome.ImportSprintActive && state != thunderdome.ImportSprintClosed {
			state = thunderdome.ImportSprintFuture
		}
		sprints = append(sprints, thunderdome.ImportSprint{
			ID: values["id"], Name: strings.TrimSpace(values["name"]), State: state, Goal: strings.TrimSpace(values["goal"]),
			StartDate: parseJiraTime(values["startDate"]), EndDate: parseJiraTime(values["endDate"]),
			CompleteDate: parseJiraTime(values["completeDate"]),
		})
	}

	return sprints
}

// setAttachments reads the files attached to an issue, the first ones that fit, and counts the others
func (c *client) setAttachments(item *thunderdome.ImportItem, read func(name string, out any) bool) {
	item.Attachments = []thunderdome.ImportAttachment{}
	var attached []struct {
		ID       string      `json:"id"`
		Filename string      `json:"filename"`
		MimeType string      `json:"mimeType"`
		Size     int64       `json:"size"`
		Content  string      `json:"content"`
		Author   *jiraPerson `json:"author"`
		Created  string      `json:"created"`
	}
	if !read("attachment", &attached) {
		return
	}
	for _, a := range attached {
		if a.ID == "" || a.Content == "" {
			continue
		}
		if len(item.Attachments) >= thunderdome.ImportMaxAttachmentsPerItem {
			item.AttachmentsOver++
			continue
		}
		file := thunderdome.ImportAttachment{
			ID: a.ID, Name: a.Filename, ContentType: a.MimeType, Size: a.Size, URL: a.Content,
		}
		file.CreatedAt, _ = time.Parse(jiraTime, a.Created)
		if a.Author != nil {
			file.Author = personOf(*a.Author)
		}
		item.Attachments = append(item.Attachments, file)
	}
}

// priorityOrder reads where the site puts each priority, which Jira lists from the highest to the lowest. Without it
// the priorities are matched all the same, so a site that won't say is not an error.
func (c *client) priorityOrder(ctx context.Context, jira api) map[string]int {
	var list []struct {
		Name string `json:"name"`
	}
	order := map[string]int{}
	if err := jira.Call(ctx, http.MethodGet, "priority", nil, &list); err != nil {
		return order
	}
	for i, p := range list {
		if _, seen := order[p.Name]; !seen && p.Name != "" {
			order[p.Name] = i + 1
		}
	}

	return order
}
