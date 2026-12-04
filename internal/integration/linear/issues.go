package linear

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	// keys are sent as the values of variables, but are still held to what Linear's own look like
	issueKey = regexp.MustCompile(`^[A-Za-z0-9]{1,10}-[0-9]{1,9}$`)
	teamKey  = regexp.MustCompile(`^[A-Za-z0-9]{1,10}$`)
	uuid     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	cursorOK = regexp.MustCompile(`^[A-Za-z0-9+/=_.:-]{1,300}$`)
)

type user struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type issue struct {
	ID            string     `json:"id"`
	Identifier    string     `json:"identifier"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	URL           string     `json:"url"`
	Priority      int        `json:"priority"`
	Estimate      *float64   `json:"estimate"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	CompletedAt   *time.Time `json:"completedAt"`
	CanceledAt    *time.Time `json:"canceledAt"`
	ArchivedAt    *time.Time `json:"archivedAt"`
	Team          struct{ Key string }
	State         struct{ Name, Type string }
	Labels        struct{ Nodes []struct{ Name string } }
	Assignee      *user
	Creator       *user
	Parent        *struct{ Identifier string }
	Project       *struct{ ID, Name string }
	ProjectMilest *struct {
		ID, Name, Description string
		TargetDate            *string
	} `json:"projectMilestone"`
	Cycle *struct {
		ID          string
		Number      int
		Name        string
		StartsAt    time.Time
		EndsAt      time.Time
		CompletedAt *time.Time
	}
	Comments  commentPage
	Relations struct {
		Nodes []struct {
			Type         string
			RelatedIssue struct{ Identifier string }
		}
	}
}

// issueFields is what is asked of every issue, which are the same everywhere and without the text of it
const issueFields = `id identifier title url priority estimate createdAt updatedAt completedAt canceledAt
	team { key } state { name type } labels(first: 25) { nodes { name } }
	assignee { id name email } creator { id name email } parent { identifier }
	project { id name } projectMilestone { id name description targetDate }
	cycle { id number name startsAt endsAt completedAt }`

// priorityNames are Linear's own, which it ranks by its numbers 1 to 4, none being 0
var priorityNames = map[int]string{1: "Urgent", 2: "High", 3: "Medium", 4: "Low"}

func (i issue) priority() (string, int) {
	name, ok := priorityNames[i.Priority]
	if !ok {
		return "", 0
	}

	return name, i.Priority
}

func (i issue) labelNames() []string {
	names := make([]string, 0, len(i.Labels.Nodes))
	for _, l := range i.Labels.Nodes {
		if strings.TrimSpace(l.Name) != "" {
			names = append(names, strings.TrimSpace(l.Name))
		}
	}

	return names
}

// kind is Sub-issue for an issue with a parent, otherwise what the labels say it is, as Linear has no issue types but
// starts a workspace with the labels Bug, Feature and Improvement
func (i issue) kind() (string, bool) {
	if i.Parent != nil && i.Parent.Identifier != "" {
		return "Sub-issue", true
	}
	for _, name := range i.labelNames() {
		switch strings.ToLower(name) {
		case "bug":
			return "Bug", false
		case "feature", "improvement", "enhancement":
			return "Feature", false
		}
	}

	return "Issue", false
}

func (i issue) externalIssue(withDescription bool, html func(string) string) thunderdome.ExternalIssue {
	priority, _ := i.priority()
	kind, _ := i.kind()
	found := thunderdome.ExternalIssue{
		ID: i.ID, Key: i.Identifier, ContainerKey: i.Team.Key, URL: i.URL, Title: strings.TrimSpace(i.Title),
		Type: kind, Priority: priority,
	}
	if withDescription {
		found.DescriptionHTML = html(i.Description)
	}

	return found
}

type pageInfo struct {
	HasNextPage     bool   `json:"hasNextPage"`
	EndCursor       string `json:"endCursor"`
	HasPreviousPage bool   `json:"hasPreviousPage"`
	StartCursor     string `json:"startCursor"`
}

// searchFilters are the choices of a search, which the guided form writes as the parts of a query string
type searchFilters struct {
	team     string
	state    string
	assignee string
	labels   []string
	project  string
	text     string
	sort     string
}

// parseSearch reads the query the guided search writes, such as team=ENG&state=open&labels=bug,ui
func parseSearch(query string) (searchFilters, error) {
	values, err := url.ParseQuery(strings.TrimSpace(query))
	if err != nil {
		return searchFilters{}, &thunderdome.IssueQueryError{Message: "the search is not understood"}
	}
	for key := range values {
		switch key {
		case "team", "state", "assignee", "labels", "project", "text", "sort":
		default:
			return searchFilters{}, &thunderdome.IssueQueryError{Message: "the search has an unknown part: " + key}
		}
	}

	f := searchFilters{
		team: values.Get("team"), state: values.Get("state"), assignee: values.Get("assignee"),
		project: strings.TrimSpace(values.Get("project")), text: strings.TrimSpace(values.Get("text")),
		sort: values.Get("sort"),
	}
	for _, label := range strings.Split(values.Get("labels"), ",") {
		if label = strings.TrimSpace(label); label != "" {
			f.labels = append(f.labels, label)
		}
	}
	if len(f.labels) > 10 {
		return f, &thunderdome.IssueQueryError{Message: "there are too many labels"}
	}
	if f.team == "" {
		return f, &thunderdome.IssueQueryError{Message: "choose a team to search"}
	}
	if !teamKey.MatchString(f.team) {
		return f, &thunderdome.IssueQueryError{Message: "the team is not a team key such as ENG"}
	}
	if f.state == "" {
		f.state = "open"
	}
	if f.state != "open" && f.state != "closed" && f.state != "all" {
		return f, &thunderdome.IssueQueryError{Message: "the state is open, closed or all"}
	}
	if f.assignee != "" && f.assignee != "any" && f.assignee != "me" && f.assignee != "none" {
		return f, &thunderdome.IssueQueryError{Message: "the assignee is any, me or none"}
	}
	if f.sort == "" {
		f.sort = "createdAt"
	}
	if f.sort != "createdAt" && f.sort != "updatedAt" {
		return f, &thunderdome.IssueQueryError{Message: "the sort is createdAt or updatedAt"}
	}

	return f, nil
}

// filter is the search as Linear's filter of issues
func (f searchFilters) filter() map[string]any {
	all := []map[string]any{{"team": map[string]any{"key": map[string]any{"eq": f.team}}}}

	switch f.state {
	case "open":
		all = append(all, map[string]any{"state": map[string]any{"type": map[string]any{"nin": []string{"completed", "canceled"}}}})
	case "closed":
		all = append(all, map[string]any{"state": map[string]any{"type": map[string]any{"in": []string{"completed", "canceled"}}}})
	}
	switch f.assignee {
	case "me":
		all = append(all, map[string]any{"assignee": map[string]any{"isMe": map[string]any{"eq": true}}})
	case "none":
		all = append(all, map[string]any{"assignee": map[string]any{"null": true}})
	}
	// an issue has every label that is asked for
	for _, label := range f.labels {
		all = append(all, map[string]any{"labels": map[string]any{
			"some": map[string]any{"name": map[string]any{"eqIgnoreCase": label}},
		}})
	}
	if f.project != "" {
		all = append(all, map[string]any{"project": map[string]any{"name": map[string]any{"containsIgnoreCase": f.project}}})
	}
	if f.text != "" {
		all = append(all, map[string]any{"or": []map[string]any{
			{"title": map[string]any{"containsIgnoreCase": f.text}},
			{"description": map[string]any{"containsIgnoreCase": f.text}},
		}})
	}

	return map[string]any{"and": all}
}

const searchQuery = `query($filter: IssueFilter, $first: Int, $after: String, $orderBy: PaginationOrderBy) {
	issues(filter: $filter, first: $first, after: $after, orderBy: $orderBy) {
		nodes { ` + issueFields + ` }
		pageInfo { hasNextPage endCursor }
	}
}`

// Search returns a page of the issues of a team matching the guided search, without their descriptions. The cursor is
// Linear's own.
func (c *client) Search(ctx context.Context, query string, cursor string) (thunderdome.IssuePage, error) {
	filters, err := parseSearch(query)
	if err != nil {
		return thunderdome.IssuePage{}, err
	}
	if cursor != "" && !cursorOK.MatchString(cursor) {
		return thunderdome.IssuePage{}, thunderdome.ErrIssueSelectionInvalid
	}

	vars := map[string]any{"filter": filters.filter(), "first": searchPageSize, "orderBy": filters.sort}
	if cursor != "" {
		vars["after"] = cursor
	}
	var data struct {
		Issues struct {
			Nodes    []issue  `json:"nodes"`
			PageInfo pageInfo `json:"pageInfo"`
		} `json:"issues"`
	}
	if err := c.query(ctx, searchQuery, vars, &data); err != nil {
		return thunderdome.IssuePage{}, rejected(err)
	}

	issues := make([]thunderdome.ExternalIssue, 0, len(data.Issues.Nodes))
	for _, node := range data.Issues.Nodes {
		issues = append(issues, node.externalIssue(false, nil))
	}
	next := ""
	if data.Issues.PageInfo.HasNextPage {
		next = data.Issues.PageInfo.EndCursor
	}

	return thunderdome.IssuePage{Issues: issues, NextCursor: next}, nil
}

// rejected turns Linear refusing a search into its explanation, which is safe to show
func rejected(err error) error {
	if refused, ok := err.(*apiError); ok && refused.status == 400 && refused.message != "" && refused.code != "" {
		return &thunderdome.IssueQueryError{Message: refused.message}
	}

	return err
}

const getQuery = `query($id: String!) { issue(id: $id) { ` + issueFields + ` description } }`

// Get fetches issues by key with their descriptions, in the order asked for
func (c *client) Get(ctx context.Context, keys []string) ([]thunderdome.ExternalIssue, error) {
	for _, key := range keys {
		if !issueKey.MatchString(key) {
			return nil, thunderdome.ErrIssueSelectionInvalid
		}
	}

	issues := make([]thunderdome.ExternalIssue, len(keys))
	err := inParallel(len(keys), func(i int) error {
		var data struct {
			Issue *issue `json:"issue"`
		}
		err := c.query(ctx, getQuery, map[string]any{"id": keys[i]}, &data)
		if notFound(err) || (err == nil && data.Issue == nil) {
			// not there, or not to be seen with this key
			return thunderdome.ErrIssueSelectionInvalid
		} else if err != nil {
			return err
		}
		issues[i] = data.Issue.externalIssue(true, func(markdown string) string {
			return c.portable(bodyOf(markdown))
		})
		if html := bodyOf(data.Issue.Description); html != "" {
			issues[i].ImageHTML, _ = c.images(html)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return issues, nil
}

// Projects lists the teams the person can see issues in, matching the query by name or key. A team is Linear's
// container of issues, whose key is the start of theirs.
func (c *client) Projects(ctx context.Context, query string) ([]thunderdome.Container, error) {
	vars := map[string]any{"first": 50}
	if query = strings.TrimSpace(query); query != "" {
		vars["filter"] = map[string]any{"or": []map[string]any{
			{"name": map[string]any{"containsIgnoreCase": query}},
			{"key": map[string]any{"containsIgnoreCase": query}},
		}}
	}
	var data struct {
		Teams struct {
			Nodes []struct{ Key, Name string } `json:"nodes"`
		} `json:"teams"`
	}
	if err := c.query(ctx, `query($filter: TeamFilter, $first: Int) {
		teams(filter: $filter, first: $first) { nodes { key name } }
	}`, vars, &data); err != nil {
		return nil, err
	}

	teams := make([]thunderdome.Container, 0, len(data.Teams.Nodes))
	for _, team := range data.Teams.Nodes {
		if teamKey.MatchString(team.Key) {
			teams = append(teams, thunderdome.Container{Key: team.Key, Name: team.Name})
		}
	}

	return teams, nil
}

// ProjectIssueTypes lists the kinds of issue a team has, which is its issues, whatever their labels
func (c *client) ProjectIssueTypes(_ context.Context, projectKey string) ([]thunderdome.IssueType, error) {
	if !teamKey.MatchString(projectKey) {
		return nil, thunderdome.ErrIssueSelectionInvalid
	}

	return []thunderdome.IssueType{{ID: "issue", Name: "Issue"}}, nil
}

// ValidContainerKey reports whether a key is a team's
func (c *client) ValidContainerKey(key string) bool {
	return teamKey.MatchString(key)
}

func formatEstimate(points *float64) string {
	if points == nil {
		return ""
	}

	return strconv.FormatFloat(*points, 'f', -1, 64)
}
