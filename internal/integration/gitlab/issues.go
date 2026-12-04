package gitlab

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	// paths are placed in request addresses, so nothing but one is let through. A project is in at least one group or
	// the namespace of a person, and groups nest.
	pathPattern    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*(/[A-Za-z0-9_.-]+){0,19}$`)
	projectPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*(/[A-Za-z0-9_.-]+){1,19}$`)
	issueKey       = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_.-]*(?:/[A-Za-z0-9_.-]+){1,19})#([0-9]{1,9})$`)
	// issuePath is how a project and an issue are named in the address of the issue's page
	issuePath = regexp.MustCompile(`^(.+?)/-/(?:issues|work_items)/([0-9]+)/?$`)
)

// the longest a path can be as a whole
const maxPathLength = 255

// maxPage is the last page of issues that is read, which is more than ImportMaxItems can fill
const maxPage = 1000

type user struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

type milestone struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	State       string `json:"state"`
	StartDate   string `json:"start_date"`
	DueDate     string `json:"due_date"`
}

// issue is an issue as GitLab gives it
type issue struct {
	ID          int64      `json:"id"`
	IID         int        `json:"iid"`
	ProjectID   int64      `json:"project_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	State       string     `json:"state"`
	IssueType   string     `json:"issue_type"`
	WebURL      string     `json:"web_url"`
	Labels      []string   `json:"labels"`
	Author      *user      `json:"author"`
	Assignees   []user     `json:"assignees"`
	Milestone   *milestone `json:"milestone"`
	// Weight is only there on the paid tiers, where it is the estimate
	Weight         *int       `json:"weight"`
	UserNotesCount int        `json:"user_notes_count"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	References     struct {
		Full string `json:"full"`
	} `json:"references"`
}

// project is the path of the project the issue is in, as the address of its page names it
func (i issue) project(web string) string {
	if found := issueKey.FindStringSubmatch(i.References.Full); found != nil {
		return found[1]
	}
	address, err := url.Parse(i.WebURL)
	if err != nil {
		return ""
	}
	path := strings.TrimPrefix(address.Path, "/")
	if site, err := url.Parse(web); err == nil {
		path = strings.TrimPrefix(path, strings.TrimPrefix(site.Path, "/")+"/")
	}
	if found := issuePath.FindStringSubmatch(path); found != nil && isProject(found[1]) {
		return found[1]
	}

	return ""
}

func (i issue) key(web string) string {
	return i.project(web) + "#" + strconv.Itoa(i.IID)
}

func (i issue) labelNames() []string {
	names := make([]string, 0, len(i.Labels))
	for _, name := range i.Labels {
		if strings.TrimSpace(name) != "" {
			names = append(names, strings.TrimSpace(name))
		}
	}

	return names
}

// kind is GitLab's own name for the type of the issue
func (i issue) kind() string {
	switch i.IssueType {
	case "", "issue":
		return "Issue"
	case "test_case":
		return "Test case"
	}
	name := strings.ReplaceAll(i.IssueType, "_", " ")

	return strings.ToUpper(name[:1]) + name[1:]
}

// priorities are named as the other tools' are, in the order they are ranked
var priorityRanks = map[string]int{"Blocker": 1, "Highest": 2, "High": 3, "Medium": 4, "Low": 5, "Lowest": 6}

var (
	priorityLabel = regexp.MustCompile(`(?i)^(?:priority|prio)\s*(?:::|[:/-])\s*([a-z0-9 ]+)$`)
	numberedLabel = regexp.MustCompile(`(?i)^p([0-4])$`)
)

// priority is the priority the labels of the issue name, none where there is no label for one. GitLab has no priority
// of its own, and these are the names projects use most, among them its own scoped priority labels.
func (i issue) priority() (string, int) {
	for _, name := range i.labelNames() {
		value := ""
		if found := priorityLabel.FindStringSubmatch(name); found != nil {
			value = strings.ToLower(strings.TrimSpace(found[1]))
		} else if found := numberedLabel.FindStringSubmatch(name); found != nil {
			value = "p" + found[1]
		}

		priority := map[string]string{
			"blocker": "Blocker", "critical": "Highest", "highest": "Highest", "urgent": "Highest", "high": "High",
			"medium": "Medium", "normal": "Medium", "low": "Low", "lowest": "Lowest",
			"p0": "Highest", "p1": "High", "p2": "Medium", "p3": "Low", "p4": "Lowest",
			"1": "Highest", "2": "High", "3": "Medium", "4": "Low",
		}[value]
		if priority != "" {
			return priority, priorityRanks[priority]
		}
	}

	return "", 0
}

// searchFilters are the choices of a search, which the guided form writes as the parts of a query string
type searchFilters struct {
	project, group string
	state          string
	assignee       string
	labels         string
	milestone      string
	text           string
	sort           string
}

// parseSearch reads the query the guided search writes, such as project=acme/widgets&state=opened&labels=bug,ui
func parseSearch(query string) (searchFilters, error) {
	values, err := url.ParseQuery(strings.TrimSpace(query))
	if err != nil {
		return searchFilters{}, &thunderdome.IssueQueryError{Message: "the search is not understood"}
	}
	for key := range values {
		switch key {
		case "project", "group", "state", "assignee", "labels", "milestone", "text", "sort":
		default:
			return searchFilters{}, &thunderdome.IssueQueryError{Message: "the search has an unknown part: " + key}
		}
	}

	f := searchFilters{
		project: values.Get("project"), group: values.Get("group"), state: values.Get("state"),
		assignee: values.Get("assignee"), labels: values.Get("labels"), milestone: strings.TrimSpace(values.Get("milestone")),
		text: strings.TrimSpace(values.Get("text")), sort: values.Get("sort"),
	}
	switch {
	case f.project != "" && f.group != "":
		return f, &thunderdome.IssueQueryError{Message: "search a project or a group, not both"}
	case f.project == "" && f.group == "":
		return f, &thunderdome.IssueQueryError{Message: "choose a project or a group to search"}
	case f.project != "" && !isProject(f.project) || f.group != "" && !isPath(f.group):
		return f, &thunderdome.IssueQueryError{Message: "the project or group is not a path such as group/project"}
	}
	if len(f.project) > maxPathLength || len(f.group) > maxPathLength {
		return f, &thunderdome.IssueQueryError{Message: "the project or group path is too long"}
	}
	if f.state == "" {
		f.state = "opened"
	}
	if f.state != "opened" && f.state != "closed" && f.state != "all" {
		return f, &thunderdome.IssueQueryError{Message: "the state is opened, closed or all"}
	}
	if f.assignee != "" && f.assignee != "any" && f.assignee != "me" && f.assignee != "none" {
		return f, &thunderdome.IssueQueryError{Message: "the assignee is any, me or none"}
	}
	if f.sort == "" {
		f.sort = "created_at"
	}
	if f.sort != "created_at" && f.sort != "updated_at" {
		return f, &thunderdome.IssueQueryError{Message: "the sort is created_at or updated_at"}
	}

	return f, nil
}

// params are what GitLab is asked for
func (f searchFilters) params(page int) url.Values {
	v := url.Values{
		"per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)}, "order_by": {f.sort}, "sort": {"desc"},
		"state": {f.state}, "scope": {"all"},
	}
	switch f.assignee {
	case "me":
		v.Set("scope", "assigned_to_me")
	case "none":
		v.Set("assignee_id", "None")
	}
	if f.labels != "" {
		v.Set("labels", f.labels)
	}
	if f.milestone != "" {
		v.Set("milestone", f.milestone)
	}
	if f.text != "" {
		v.Set("search", f.text)
		v.Set("in", "title,description")
	}

	return v
}

// Search returns a page of the issues of a project or group matching the guided search
func (c *client) Search(ctx context.Context, query string, cursor string) (thunderdome.IssuePage, error) {
	filters, err := parseSearch(query)
	if err != nil {
		return thunderdome.IssuePage{}, err
	}
	page, err := pageOf(cursor, maxPage)
	if err != nil {
		return thunderdome.IssuePage{}, err
	}

	path := "/projects/" + url.PathEscape(filters.project) + "/issues"
	if filters.group != "" {
		path = "/groups/" + url.PathEscape(filters.group) + "/issues"
	}
	var found []issue
	header, err := c.get(ctx, path, filters.params(page), &found)
	var refused *apiError
	if errors.As(err, &refused) && (refused.status == 400 || refused.status == 404) {
		return thunderdome.IssuePage{}, &thunderdome.IssueQueryError{Message: searchRefusal(refused)}
	} else if err != nil {
		return thunderdome.IssuePage{}, err
	}

	issues := make([]thunderdome.ExternalIssue, 0, len(found))
	for _, item := range found {
		issues = append(issues, c.externalIssue(item, false, ""))
	}

	return thunderdome.IssuePage{Issues: issues, NextCursor: nextPage(header)}, nil
}

func searchRefusal(refused *apiError) string {
	if refused.status == 404 {
		return "the project or group wasn't found, or the token can't see it"
	}

	return refused.message
}

// externalIssue is the issue in the shape common to every tool, with its rendered description when there is one
func (c *client) externalIssue(item issue, withDescription bool, rendered string) thunderdome.ExternalIssue {
	priority, _ := item.priority()
	found := thunderdome.ExternalIssue{
		ID: strconv.FormatInt(item.ID, 10), Key: item.key(c.web), ContainerKey: item.project(c.web), URL: item.WebURL,
		Title: strings.TrimSpace(item.Title), Type: item.kind(), Priority: priority,
	}
	if withDescription {
		html := bodyHTML(rendered, item.Description)
		found.DescriptionHTML = portableHTML(html, c.web)
		found.ImageHTML, _ = imagesOf(html, c.web)
	}

	return found
}

// Get fetches issues by key with their descriptions, in the order asked for
func (c *client) Get(ctx context.Context, keys []string) ([]thunderdome.ExternalIssue, error) {
	parts := make([][2]string, len(keys))
	for i, key := range keys {
		found := issueKey.FindStringSubmatch(key)
		if found == nil || !isProject(found[1]) {
			return nil, thunderdome.ErrIssueSelectionInvalid
		}
		parts[i] = [2]string{found[1], found[2]}
	}

	issues := make([]thunderdome.ExternalIssue, len(keys))
	err := inParallel(len(keys), func(i int) error {
		var item issue
		_, err := c.get(ctx, "/projects/"+url.PathEscape(parts[i][0])+"/issues/"+parts[i][1], nil, &item)
		var refused *apiError
		if errors.As(err, &refused) && (refused.status == 404 || refused.status == 410) {
			// not there, or not to be seen with this token
			return thunderdome.ErrIssueSelectionInvalid
		} else if err != nil {
			return err
		}
		// the key is the one asked for, whatever the issue says, as it may have been moved
		if item.References.Full == "" {
			item.References.Full = parts[i][0] + "#" + parts[i][1]
		}
		rendered, err := c.render(ctx, parts[i][0], item.Description)
		if err != nil {
			return err
		}
		issues[i] = c.externalIssue(item, true, rendered)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return issues, nil
}

// Projects lists the projects the person can see issues in, matching the query by name. A query that is a path is
// looked up, which finds those of others the person has no part in too.
func (c *client) Projects(ctx context.Context, query string) ([]thunderdome.Container, error) {
	query = strings.TrimSpace(query)
	type project struct {
		PathWithNamespace string `json:"path_with_namespace"`
		IssuesEnabled     bool   `json:"issues_enabled"`
	}

	if isProject(query) {
		var one project
		if _, err := c.get(ctx, "/projects/"+url.PathEscape(query), nil, &one); err != nil {
			var refused *apiError
			if errors.As(err, &refused) && refused.status == 404 {
				return []thunderdome.Container{}, nil
			}
			return nil, err
		}
		if !one.IssuesEnabled {
			return []thunderdome.Container{}, nil
		}

		return []thunderdome.Container{{Key: one.PathWithNamespace, Name: one.PathWithNamespace}}, nil
	}

	params := url.Values{
		"membership": {"true"}, "simple": {"true"}, "order_by": {"last_activity_at"}, "per_page": {"50"},
		"with_issues_enabled": {"true"},
	}
	if query != "" {
		params.Set("search", query)
		params.Set("search_namespaces", "true")
	}
	var projects []project
	if _, err := c.get(ctx, "/projects", params, &projects); err != nil {
		return nil, err
	}
	found := make([]thunderdome.Container, 0, len(projects))
	for _, p := range projects {
		found = append(found, thunderdome.Container{Key: p.PathWithNamespace, Name: p.PathWithNamespace})
	}

	return found, nil
}

// ProjectIssueTypes lists the kinds of issue a project has, which for GitLab is its issues, whatever their type
func (c *client) ProjectIssueTypes(_ context.Context, projectKey string) ([]thunderdome.IssueType, error) {
	if !isProject(projectKey) {
		return nil, thunderdome.ErrIssueSelectionInvalid
	}

	return []thunderdome.IssueType{{ID: "issue", Name: "Issue"}}, nil
}

// isPath reports whether a text is the path of a group or a project, which is placed in request addresses
func isPath(path string) bool {
	return len(path) <= maxPathLength && pathPattern.MatchString(path) && noDotSegments(path)
}

// isProject reports whether a text is the path of a project, which is in a group or a person's namespace
func isProject(path string) bool {
	return len(path) <= maxPathLength && projectPattern.MatchString(path) && noDotSegments(path)
}

// noDotSegments is for paths that don't step out of where they are placed
func noDotSegments(path string) bool {
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			return false
		}
	}

	return true
}

// ValidContainerKey reports whether GitLab may be asked about a key, which is the path of a project
func (c *client) ValidContainerKey(key string) bool {
	return isProject(key)
}
