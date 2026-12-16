package thunderdome

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ItemViewNameMaxLength is the longest name a saved view has, in characters
	ItemViewNameMaxLength = 60
	// ItemViewMaxPerUser is the most views a person saves in a project
	ItemViewMaxPerUser = 50
	// ItemViewMaxShared is the most views a project shares, apart from each person's own
	ItemViewMaxShared = 50
	// ItemViewValueMaxLength is the longest a filter's value is, in characters
	ItemViewValueMaxLength = 255
)

var (
	// ErrItemViewNotFound is returned when the person has no such saved view in the project
	ErrItemViewNotFound = errors.New("ITEM_VIEW_NOT_FOUND")
	// ErrItemViewInvalid is returned when a name is empty or too long, or the filters hold something unknown
	ErrItemViewInvalid = errors.New("ITEM_VIEW_INVALID")
	// ErrItemViewExists is returned when the person already saved a view of that name
	ErrItemViewExists = errors.New("ITEM_VIEW_EXISTS")
	// ErrItemQueryInvalid is returned when a query's time zone is unknown
	ErrItemQueryInvalid = errors.New("ITEM_QUERY_INVALID")
	// ErrItemViewLimitReached is returned when the person saved as many views in the project as they may
	ErrItemViewLimitReached = errors.New("ITEM_VIEW_LIMIT_REACHED")
	// ErrItemViewSharedLimitReached is returned when the project shares as many views as it may
	ErrItemViewSharedLimitReached = errors.New("ITEM_VIEW_SHARED_LIMIT_REACHED")
	// ErrItemViewForbidden is returned when someone who isn't a project admin shares a view or changes a shared one
	ErrItemViewForbidden = errors.New("ITEM_VIEW_FORBIDDEN")
)

// ItemViewFilters are the filters of a work item list by the names the list's address gives them
var ItemViewFilters = []string{
	"search", "typeId", "statusId", "priorityId", "assigneeId", "reporterId", "parentId", "label", "releaseId",
	"sprintId", "archived", "flagged", "techDebt", "approval", "unmetAcceptance", "scored", "minScore", "query",
}

// ItemViewQueryMaxLength is the longest a saved query is, in characters
const ItemViewQueryMaxLength = 1000

// ItemViewLayout are how the list is shown, kept in a view beside its filters under these names. The values are
// layout list or table, sort, order asc or desc, groupBy, and columns, a comma separated list of ItemTableColumns.
var ItemViewLayout = []string{"layout", "sort", "order", "groupBy", "columns"}

// ItemTableColumns are the columns a table of work items can show, in the order they are shown
var ItemTableColumns = []string{
	"key", "title", "type", "status", "priority", "points", "estimate", "assignee", "reporter", "sprint", "release", "parent",
	"labels", "startDate", "endDate", "created", "updated", "score",
}

// validItemViewLayout says whether a view's layout name has a value that makes sense
func validItemViewLayout(name string, value string) bool {
	switch name {
	case "layout":
		return value == "list" || value == "table"
	case "sort":
		_, field := ParseCustomFieldRef(value)
		return field || slices.Contains(ItemSorts, value)
	case "order":
		return value == "asc" || value == "desc"
	case "groupBy":
		_, field := ParseCustomFieldRef(value)
		return field || slices.Contains(ItemGroups, value)
	case "columns":
		columns := strings.Split(value, ",")
		seen := make(map[string]bool, len(columns))
		fields := 0
		for _, column := range columns {
			_, field := ParseCustomFieldRef(column)
			if field {
				fields++
			}
			if (!field && !slices.Contains(ItemTableColumns, column)) || seen[column] {
				return false
			}
			seen[column] = true
		}
		return fields <= CustomFieldColumnMax
	}

	return false
}

// ItemView is a named set of filters for a project's work items. It is the person's own, or shared with the project,
// where everyone who can open the project sees it and its admins change it.
type ItemView struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	// Shared says the project's members see the view, and not only the person who saved it
	Shared bool `json:"shared"`
	// Filters hold the values of the filters that are set
	Filters   map[string]string `json:"filters"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

// ItemViewInput is what a saved view is made of
type ItemViewInput struct {
	Name    string            `json:"name"`
	Shared  bool              `json:"shared"`
	Filters map[string]string `json:"filters"`
}

// Normalize trims the name and drops filters without a value, and checks what is left
func (i *ItemViewInput) Normalize() error {
	i.Name = strings.Join(strings.Fields(strings.ToValidUTF8(i.Name, "")), " ")
	if i.Name == "" || utf8.RuneCountInString(i.Name) > ItemViewNameMaxLength {
		return ErrItemViewInvalid
	}

	filters := make(map[string]string, len(i.Filters))
	fieldFilters := 0
	for name, value := range i.Filters {
		layout := slices.Contains(ItemViewLayout, name)
		fieldID, field := ParseCustomFieldRef(name)
		if field {
			name = CustomFieldRef(fieldID)
		}
		if !layout && !field && !slices.Contains(ItemViewFilters, name) {
			return ErrItemViewInvalid
		}
		if field && strings.TrimSpace(value) != "" {
			fieldFilters++
		}
		value = strings.TrimSpace(value)
		if layout && value != "" && !validItemViewLayout(name, value) {
			return ErrItemViewInvalid
		}
		limit := ItemViewValueMaxLength
		if name == "query" {
			limit = ItemViewQueryMaxLength
		}
		if utf8.RuneCountInString(value) > limit {
			return ErrItemViewInvalid
		}
		if value != "" {
			filters[name] = value
		}
	}
	if fieldFilters > CustomFieldFilterMax {
		return ErrItemViewInvalid
	}
	// a view of nothing is the list as it is
	if len(filters) == 0 {
		return ErrItemViewInvalid
	}
	i.Filters = filters

	return nil
}

// ItemQueryError is a query that can't be run, saying where it went wrong. Position counts characters from 0.
type ItemQueryError struct {
	Message  string
	Position int
}

func (e *ItemQueryError) Error() string {
	return fmt.Sprintf("%s (at position %d)", e.Message, e.Position)
}
