package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// QueryViewNameMaxLength is the longest name a view across projects has, in characters
	QueryViewNameMaxLength = 60
	// QueryViewMaxPerUser is the most personal views a person saves across projects
	QueryViewMaxPerUser = 50
	// QueryViewMaxPerScope is the most views a team, department or organization shares
	QueryViewMaxPerScope = 50
)

// The scopes a view across projects belongs to: its author alone, or the members of a team, department or organization
const (
	QueryViewScopePersonal     = "personal"
	QueryViewScopeTeam         = "team"
	QueryViewScopeDepartment   = "department"
	QueryViewScopeOrganization = "organization"
)

// QueryViewScopes are the scopes a view can have
var QueryViewScopes = []string{
	QueryViewScopePersonal, QueryViewScopeTeam, QueryViewScopeDepartment, QueryViewScopeOrganization,
}

// QueryViewGroups are what the items of a view across projects can be grouped by
var QueryViewGroups = []string{"project", "type", "status", "priority", "assignee", "sprint", "release"}

var (
	// ErrQueryViewNotFound is returned when the person has no such view
	ErrQueryViewNotFound = errors.New("QUERY_VIEW_NOT_FOUND")
	// ErrQueryViewInvalid is returned when a name, query, grouping or scope can't be used
	ErrQueryViewInvalid = errors.New("QUERY_VIEW_INVALID")
	// ErrQueryViewExists is returned when the scope already has a view of that name
	ErrQueryViewExists = errors.New("QUERY_VIEW_EXISTS")
	// ErrQueryViewLimitReached is returned when the person or scope has as many views as they may
	ErrQueryViewLimitReached = errors.New("QUERY_VIEW_LIMIT_REACHED")
	// ErrQueryViewForbidden is returned when the person may not share with the scope, or change the view
	ErrQueryViewForbidden = errors.New("QUERY_VIEW_FORBIDDEN")
)

// QueryView is a named query over the work items of every project the person can open
type QueryView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Query string `json:"query"`
	// GroupBy is one of QueryViewGroups, empty for none
	GroupBy string `json:"groupBy"`
	// IncludeArchivedProjects also looks in the projects that are archived
	IncludeArchivedProjects bool `json:"includeArchivedProjects"`
	// Scope is one of QueryViewScopes, with ScopeID and ScopeName the team, department or organization shared with
	Scope     string `json:"scope"`
	ScopeID   string `json:"scopeId,omitempty"`
	ScopeName string `json:"scopeName,omitempty"`
	// System marks the views everyone has, which can't be changed or deleted
	System bool `json:"system"`
	// CanEdit says whether the person asking may update and delete the view
	CanEdit   bool      `json:"canEdit"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// QueryViewInput is what a view is saved with
type QueryViewInput struct {
	Name                    string `json:"name"`
	Query                   string `json:"query"`
	GroupBy                 string `json:"groupBy"`
	IncludeArchivedProjects bool   `json:"includeArchivedProjects"`
	Scope                   string `json:"scope"`
	ScopeID                 string `json:"scopeId"`
}

// Normalize tidies the name and checks what the view is made of, apart from the query, which is read where it is run
func (i *QueryViewInput) Normalize() error {
	i.Name = strings.Join(strings.Fields(strings.ToValidUTF8(i.Name, "")), " ")
	i.Query = strings.TrimSpace(i.Query)
	if i.Scope == "" {
		i.Scope = QueryViewScopePersonal
	}
	if i.Name == "" || utf8.RuneCountInString(i.Name) > QueryViewNameMaxLength ||
		utf8.RuneCountInString(i.Query) > ItemViewQueryMaxLength ||
		!slices.Contains(QueryViewScopes, i.Scope) ||
		(i.GroupBy != "" && !slices.Contains(QueryViewGroups, i.GroupBy)) ||
		(i.Scope == QueryViewScopePersonal) != (i.ScopeID == "") {
		return ErrQueryViewInvalid
	}

	return nil
}

// SystemQueryViews are the views everyone has, which are what My work lists
func SystemQueryViews() []*QueryView {
	system := func(id string, name string, field string) *QueryView {
		return &QueryView{
			ID: id, Name: name, Query: field + " = me() AND statusCategory != done", GroupBy: "project",
			Scope: QueryViewScopePersonal, System: true,
		}
	}

	return []*QueryView{
		system(WorkViewAssigned, "assigned", "assignee"),
		system(WorkViewReported, "reported", "reporter"),
		system(WorkViewWatching, "watching", "watcher"),
	}
}

// CrossItem is a work item found across projects, with the project and the names its type, status and priority have
// there
type CrossItem struct {
	Item
	ProjectName string           `json:"projectName"`
	ProjectKey  string           `json:"projectKey"`
	Type        LookupSummary    `json:"type"`
	Status      LinkedItemStatus `json:"status"`
	Priority    *LookupSummary   `json:"priority"`
}

// CrossItemQuery is what is asked of the work items of every project a person can open
type CrossItemQuery struct {
	Query string
	// GroupBy is one of QueryViewGroups, listed first
	GroupBy string
	// IncludeArchivedProjects also looks in archived projects
	IncludeArchivedProjects bool
	// TimeZone is the IANA zone the query's days are in, UTC when empty
	TimeZone string
}
