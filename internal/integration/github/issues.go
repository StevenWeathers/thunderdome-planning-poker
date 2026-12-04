package github

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	// keys and repositories are placed in paths, so nothing but one is let through
	repositoryPattern = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_.-]{0,99})/([A-Za-z0-9_.-]{1,100})$`)
	issueKey          = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_.-]{0,99}/[A-Za-z0-9_.-]{1,100})#([0-9]{1,9})$`)
	// repositoryPath is how a repository is named in the address of one of its issues
	repositoryPath = regexp.MustCompile(`/repos/([^/]+/[^/]+)(?:/|$)`)
)

// how many issues are asked for at once when fetching those chosen
const fetchConcurrency = 8

type user struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

type milestone struct {
	Number      int        `json:"number"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	State       string     `json:"state"`
	DueOn       *time.Time `json:"due_on"`
}

// issue is an issue as GitHub gives it, from a search or from the issues of a repository
type issue struct {
	ID             int64      `json:"id"`
	Number         int        `json:"number"`
	Title          string     `json:"title"`
	Body           string     `json:"body"`
	BodyHTML       string     `json:"body_html"`
	State          string     `json:"state"`
	StateReason    string     `json:"state_reason"`
	HTMLURL        string     `json:"html_url"`
	RepositoryURL  string     `json:"repository_url"`
	ParentIssueURL string     `json:"parent_issue_url"`
	Comments       int        `json:"comments"`
	Labels         []label    `json:"labels"`
	Type           *typeName  `json:"type"`
	User           *user      `json:"user"`
	Assignee       *user      `json:"assignee"`
	Milestone      *milestone `json:"milestone"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	// PullRequest is there for the pull requests, which GitHub counts among the issues
	PullRequest *struct{} `json:"pull_request"`
}

type label struct {
	Name string `json:"name"`
}

type typeName struct {
	Name string `json:"name"`
}

// repository is the one an issue is in, as its address says
func (i issue) repository() string {
	if found := repositoryPath.FindStringSubmatch(i.RepositoryURL); found != nil {
		return found[1]
	}

	return ""
}

func (i issue) key() string {
	return i.repository() + "#" + strconv.Itoa(i.Number)
}

func (i issue) labelNames() []string {
	names := make([]string, 0, len(i.Labels))
	for _, l := range i.Labels {
		if strings.TrimSpace(l.Name) != "" {
			names = append(names, l.Name)
		}
	}

	return names
}

// kind is GitHub's type of the issue where the organization has them, else what its labels say
func (i issue) kind() string {
	if i.Type != nil && strings.TrimSpace(i.Type.Name) != "" {
		return strings.TrimSpace(i.Type.Name)
	}
	for _, name := range i.labelNames() {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "bug":
			return "Bug"
		case "enhancement", "feature", "feature request":
			return "Feature"
		}
	}

	return "Issue"
}

// priorities are named as the other tools' are, in the order they are ranked
var priorityRanks = map[string]int{"Blocker": 1, "Highest": 2, "High": 3, "Medium": 4, "Low": 5, "Lowest": 6}

var (
	priorityLabel = regexp.MustCompile(`(?i)^(?:priority|prio)\s*[:/-]\s*([a-z0-9 ]+)$`)
	numberedLabel = regexp.MustCompile(`(?i)^p([0-4])$`)
)

// priority is the priority the labels of the issue name, none where there is no label for one. GitHub has no priority
// of its own, and these are the names projects use most.
func (i issue) priority() (string, int) {
	for _, name := range i.labelNames() {
		name = strings.TrimSpace(name)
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

// Search returns a page of the issues matching a query in GitHub's search syntax. Without a say in the matter it looks
// for issues only, as the pull requests of a repository are not what is estimated.
func (c *client) Search(ctx context.Context, query string, cursor string) (thunderdome.IssuePage, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return thunderdome.IssuePage{}, &thunderdome.IssueQueryError{Message: "the search is empty"}
	}
	page, err := pageOf(cursor, maxSearchPage)
	if err != nil {
		return thunderdome.IssuePage{}, err
	}
	if lower := strings.ToLower(query); !strings.Contains(lower, "is:issue") && !strings.Contains(lower, "is:pr") &&
		!strings.Contains(lower, "type:") {
		query += " is:issue"
	}

	var found struct {
		Items []issue `json:"items"`
	}
	header, err := c.get(ctx, "/search/issues", url.Values{
		"q": {query}, "per_page": {strconv.Itoa(thunderdome.ImportMaxIssues)}, "page": {strconv.Itoa(page)},
		"sort": {"created"}, "order": {"desc"},
	}, &found)
	var refused *apiError
	if errors.As(err, &refused) && refused.status == 422 {
		return thunderdome.IssuePage{}, &thunderdome.IssueQueryError{Message: refused.message}
	} else if err != nil {
		return thunderdome.IssuePage{}, err
	}

	issues := make([]thunderdome.ExternalIssue, 0, len(found.Items))
	for _, item := range found.Items {
		issues = append(issues, c.externalIssue(item, false))
	}
	next := ""
	if hasNext(header) && page < maxSearchPage {
		next = strconv.Itoa(page + 1)
	}

	return thunderdome.IssuePage{Issues: issues, NextCursor: next}, nil
}

// externalIssue is the issue in the shape common to every tool, with its description when asked for
func (c *client) externalIssue(item issue, withDescription bool) thunderdome.ExternalIssue {
	priority, _ := item.priority()
	found := thunderdome.ExternalIssue{
		ID: strconv.FormatInt(item.ID, 10), Key: item.key(), ContainerKey: item.repository(), URL: item.HTMLURL,
		Title: strings.TrimSpace(item.Title), Type: item.kind(), Priority: priority,
	}
	if withDescription {
		rendered := bodyHTML(item.BodyHTML, item.Body)
		found.DescriptionHTML = portableHTML(rendered, c.web)
		found.ImageHTML, _ = imagesOf(rendered, c.web)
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
	failures := make([]error, len(keys))
	var wg sync.WaitGroup
	slots := make(chan struct{}, fetchConcurrency)
	for i := range keys {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			var item issue
			_, err := c.get(ctx, "/repos/"+parts[i][0]+"/issues/"+parts[i][1], nil, &item)
			var refused *apiError
			if errors.As(err, &refused) && (refused.status == 404 || refused.status == 410) {
				// not there, or not to be seen with this token
				err = thunderdome.ErrIssueSelectionInvalid
			}
			if err != nil {
				failures[i] = err
				return
			}
			issues[i] = c.externalIssue(item, true)
		}()
	}
	wg.Wait()

	for _, err := range failures {
		if err != nil {
			return nil, err
		}
	}

	return issues, nil
}

// Projects lists the repositories the person can see issues in, matching the query by name. A query that names one as
// owner/repo is looked up, which finds those of others the person has no part in too.
func (c *client) Projects(ctx context.Context, query string) ([]thunderdome.Container, error) {
	query = strings.ToLower(strings.TrimSpace(query))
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

	const (
		limit    = 50
		maxPages = 5
	)
	found := make([]thunderdome.Container, 0, limit)
	for page := 1; page <= maxPages && len(found) < limit; page++ {
		var repositories []repository
		header, err := c.get(ctx, "/user/repos", url.Values{
			"per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)}, "sort": {"pushed"},
			"affiliation": {"owner,collaborator,organization_member"},
		}, &repositories)
		if err != nil {
			return nil, err
		}
		for _, r := range repositories {
			if r.HasIssues && strings.Contains(strings.ToLower(r.FullName), query) && len(found) < limit {
				found = append(found, thunderdome.Container{Key: r.FullName, Name: r.FullName})
			}
		}
		if !hasNext(header) {
			break
		}
	}

	return found, nil
}

// ProjectIssueTypes lists the kinds of issue a repository has, which for GitHub is its issues, whatever their type
func (c *client) ProjectIssueTypes(_ context.Context, projectKey string) ([]thunderdome.IssueType, error) {
	if !repositoryPattern.MatchString(projectKey) {
		return nil, thunderdome.ErrIssueSelectionInvalid
	}

	return []thunderdome.IssueType{{ID: "issue", Name: "Issue"}}, nil
}

// containerKey is the shape of a key GitHub is asked about to begin with: a repository, or a name that is checked
// further once it is read
var containerKey = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,99}(/[A-Za-z0-9_.-]{1,100})?$`)

// ValidContainerKey reports whether GitHub may be asked about a key, which has at most an owner and a name
func (c *client) ValidContainerKey(key string) bool {
	return containerKey.MatchString(key)
}
