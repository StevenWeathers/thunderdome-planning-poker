package forgejo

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
	// repositories are placed in request addresses, so nothing but one is let through
	repositoryPattern = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_.-]{0,99})/([A-Za-z0-9_.-]{1,100})$`)
	issueKey          = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_.-]{0,99}/[A-Za-z0-9_.-]{1,100})#([0-9]{1,9})$`)
	// containerKey is what an import is begun with: a repository, or a name that is checked further once it is read
	containerKey = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,99}(/[A-Za-z0-9_.-]{1,100})?$`)
)

// maxPage is the last page of issues that is read, which is more than ImportMaxItems can fill
const maxPage = 1000

type label struct {
	Name string `json:"name"`
}

type milestone struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	State       string     `json:"state"`
	DueOn       *time.Time `json:"due_on"`
}

// issue is an issue as the instance gives it
type issue struct {
	ID        int64      `json:"id"`
	Number    int        `json:"number"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	State     string     `json:"state"`
	HTMLURL   string     `json:"html_url"`
	Comments  int        `json:"comments"`
	Labels    []label    `json:"labels"`
	User      *user      `json:"user"`
	Assignees []user     `json:"assignees"`
	Milestone *milestone `json:"milestone"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	ClosedAt  *time.Time `json:"closed_at"`
	// PullRequest is there for the pull requests, which are counted among the issues by some versions
	PullRequest *struct{} `json:"pull_request"`
}

func (i issue) key(repository string) string {
	return repository + "#" + strconv.Itoa(i.Number)
}

func (i issue) labelNames() []string {
	names := make([]string, 0, len(i.Labels))
	for _, l := range i.Labels {
		if strings.TrimSpace(l.Name) != "" {
			names = append(names, strings.TrimSpace(l.Name))
		}
	}

	return names
}

// kind is what the labels of the issue say it is, as there are no issue types
func (i issue) kind() string {
	for _, name := range i.labelNames() {
		switch strings.ToLower(name) {
		case "bug", "kind/bug", "type/bug":
			return "Bug"
		case "enhancement", "feature", "feature request", "kind/feature", "kind/enhancement", "type/feature":
			return "Feature"
		}
	}

	return "Issue"
}

// priorities are named as the other tools' are, in the order they are ranked
var priorityRanks = map[string]int{"Blocker": 1, "Highest": 2, "High": 3, "Medium": 4, "Low": 5, "Lowest": 6}

var (
	priorityLabel = regexp.MustCompile(`(?i)^(?:priority|prio)\s*(?:::|[:/-])\s*([a-z0-9 ]+)$`)
	numberedLabel = regexp.MustCompile(`(?i)^p([0-4])$`)
)

// priority is the priority the labels of the issue name, none where there is no label for one. There is no priority
// of its own, and these are the names projects use most, among them the scoped labels such as priority/high.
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
		}[value]
		if priority != "" {
			return priority, priorityRanks[priority]
		}
	}

	return "", 0
}

// searchFilters are the choices of a search, which the guided form writes as the parts of a query string
type searchFilters struct {
	repository string
	state      string
	assignee   string
	labels     string
	milestone  string
	text       string
}

// parseSearch reads the query the guided search writes, such as repo=acme/widgets&state=open&labels=bug,ui
func parseSearch(query string) (searchFilters, error) {
	values, err := url.ParseQuery(strings.TrimSpace(query))
	if err != nil {
		return searchFilters{}, &thunderdome.IssueQueryError{Message: "the search is not understood"}
	}
	for key := range values {
		switch key {
		case "repo", "state", "assignee", "labels", "milestone", "text":
		default:
			return searchFilters{}, &thunderdome.IssueQueryError{Message: "the search has an unknown part: " + key}
		}
	}

	f := searchFilters{
		repository: values.Get("repo"), state: values.Get("state"), assignee: values.Get("assignee"),
		labels: values.Get("labels"), milestone: strings.TrimSpace(values.Get("milestone")),
		text: strings.TrimSpace(values.Get("text")),
	}
	if f.repository == "" {
		return f, &thunderdome.IssueQueryError{Message: "choose a repository to search"}
	}
	if !repositoryPattern.MatchString(f.repository) {
		return f, &thunderdome.IssueQueryError{Message: "the repository is not owner/name"}
	}
	if f.state == "" {
		f.state = "open"
	}
	if f.state != "open" && f.state != "closed" && f.state != "all" {
		return f, &thunderdome.IssueQueryError{Message: "the state is open, closed or all"}
	}
	if f.assignee != "" && f.assignee != "any" && f.assignee != "me" {
		return f, &thunderdome.IssueQueryError{Message: "the assignee is any or me"}
	}

	return f, nil
}

// Search returns a page of the issues of a repository matching the guided search. Pull requests are left out.
func (c *client) Search(ctx context.Context, query string, cursor string) (thunderdome.IssuePage, error) {
	filters, err := parseSearch(query)
	if err != nil {
		return thunderdome.IssuePage{}, err
	}
	page, err := pageOf(cursor, maxPage)
	if err != nil {
		return thunderdome.IssuePage{}, err
	}

	params := url.Values{
		"type": {"issues"}, "state": {filters.state}, "page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(perPage)},
	}
	if filters.labels != "" {
		params.Set("labels", filters.labels)
	}
	if filters.milestone != "" {
		params.Set("milestones", filters.milestone)
	}
	if filters.text != "" {
		params.Set("q", filters.text)
	}
	if filters.assignee == "me" {
		me, err := c.Verify(ctx)
		if err != nil {
			return thunderdome.IssuePage{}, err
		}
		params.Set("assigned_by", me.Name)
	}

	var found []issue
	header, err := c.get(ctx, "/repos/"+filters.repository+"/issues", params, &found)
	var refused *apiError
	if errors.As(err, &refused) && (refused.status == 400 || refused.status == 404 || refused.status == 422) {
		return thunderdome.IssuePage{}, &thunderdome.IssueQueryError{Message: searchRefusal(refused)}
	} else if err != nil {
		return thunderdome.IssuePage{}, err
	}

	issues := make([]thunderdome.ExternalIssue, 0, len(found))
	for _, item := range found {
		if item.PullRequest == nil {
			issues = append(issues, c.externalIssue(filters.repository, item, false, ""))
		}
	}
	next := ""
	if hasNext(header) {
		next = strconv.Itoa(page + 1)
	}

	return thunderdome.IssuePage{Issues: issues, NextCursor: next}, nil
}

func searchRefusal(refused *apiError) string {
	if refused.status == 404 {
		return "the repository wasn't found, or the token can't see it"
	}
	if refused.message == "" {
		return "the search was refused"
	}

	return refused.message
}

// externalIssue is the issue in the shape common to every tool, with its rendered description when asked for
func (c *client) externalIssue(repository string, item issue, withDescription bool, rendered string,
) thunderdome.ExternalIssue {
	priority, _ := item.priority()
	found := thunderdome.ExternalIssue{
		ID: strconv.FormatInt(item.ID, 10), Key: item.key(repository), ContainerKey: repository, URL: item.HTMLURL,
		Title: strings.TrimSpace(item.Title), Type: item.kind(), Priority: priority,
	}
	if withDescription {
		html := bodyHTML(rendered, item.Body)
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
		if found == nil {
			return nil, thunderdome.ErrIssueSelectionInvalid
		}
		parts[i] = [2]string{found[1], found[2]}
	}

	issues := make([]thunderdome.ExternalIssue, len(keys))
	err := inParallel(len(keys), func(i int) error {
		var item issue
		_, err := c.get(ctx, "/repos/"+parts[i][0]+"/issues/"+parts[i][1], nil, &item)
		var refused *apiError
		if errors.As(err, &refused) && (refused.status == 404 || refused.status == 410) {
			// not there, or not to be seen with this token
			return thunderdome.ErrIssueSelectionInvalid
		} else if err != nil {
			return err
		}
		if item.PullRequest != nil {
			return thunderdome.ErrIssueSelectionInvalid
		}
		rendered, err := c.render(ctx, parts[i][0], item.Body)
		if err != nil {
			return err
		}
		issues[i] = c.externalIssue(parts[i][0], item, true, rendered)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return issues, nil
}

// Projects lists the repositories the person can see issues in, matching the query by name. A query that names one as
// owner/repo is looked up, which finds those of others the person has no part in too.
func (c *client) Projects(ctx context.Context, query string) ([]thunderdome.Container, error) {
	query = strings.TrimSpace(query)
	type repository struct {
		FullName  string `json:"full_name"`
		HasIssues bool   `json:"has_issues"`
	}

	if repositoryPattern.MatchString(query) {
		var one repository
		if _, err := c.get(ctx, "/repos/"+query, nil, &one); err != nil {
			var refused *apiError
			if errors.As(err, &refused) && refused.status == 404 {
				return []thunderdome.Container{}, nil
			}
			return nil, err
		}
		if !one.HasIssues {
			return []thunderdome.Container{}, nil
		}

		return []thunderdome.Container{{Key: one.FullName, Name: one.FullName}}, nil
	}

	// without the person's ID the search gives every public repository, rather than those they own or contribute to
	me, err := c.Verify(ctx)
	if err != nil {
		return nil, err
	}

	var found struct {
		Data []repository `json:"data"`
	}
	if _, err := c.get(ctx, "/repos/search", url.Values{
		"q": {query}, "uid": {me.ID}, "limit": {strconv.Itoa(perPage)}, "sort": {"updated"}, "order": {"desc"},
	}, &found); err != nil {
		return nil, err
	}
	repositories := make([]thunderdome.Container, 0, len(found.Data))
	for _, r := range found.Data {
		if r.HasIssues && repositoryPattern.MatchString(r.FullName) {
			repositories = append(repositories, thunderdome.Container{Key: r.FullName, Name: r.FullName})
		}
	}

	return repositories, nil
}

// ProjectIssueTypes lists the kinds of issue a repository has, which is its issues, whatever their labels
func (c *client) ProjectIssueTypes(_ context.Context, projectKey string) ([]thunderdome.IssueType, error) {
	if !repositoryPattern.MatchString(projectKey) {
		return nil, thunderdome.ErrIssueSelectionInvalid
	}

	return []thunderdome.IssueType{{ID: "issue", Name: "Issue"}}, nil
}

// ValidContainerKey reports whether the instance may be asked about a key, which has at most an owner and a name
func (c *client) ValidContainerKey(key string) bool {
	return containerKey.MatchString(key)
}
