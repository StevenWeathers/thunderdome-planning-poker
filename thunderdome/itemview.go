package thunderdome

import (
	"errors"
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
	// ErrItemViewLimitReached is returned when the person saved as many views in the project as they may
	ErrItemViewLimitReached = errors.New("ITEM_VIEW_LIMIT_REACHED")
)

// ItemViewFilters are the filters of a work item list by the names the list's address gives them
var ItemViewFilters = []string{
	"search", "typeId", "statusId", "priorityId", "assigneeId", "reporterId", "parentId", "label", "releaseId",
	"sprintId", "archived", "flagged",
}

// ItemView is a person's named set of filters for a project's work items. Only they see it.
type ItemView struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	// Filters hold the values of the filters that are set
	Filters   map[string]string `json:"filters"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

// ItemViewInput is what a saved view is made of
type ItemViewInput struct {
	Name    string            `json:"name"`
	Filters map[string]string `json:"filters"`
}

// Normalize trims the name and drops filters without a value, and checks what is left
func (i *ItemViewInput) Normalize() error {
	i.Name = strings.Join(strings.Fields(strings.ToValidUTF8(i.Name, "")), " ")
	if i.Name == "" || utf8.RuneCountInString(i.Name) > ItemViewNameMaxLength {
		return ErrItemViewInvalid
	}

	filters := make(map[string]string, len(i.Filters))
	for name, value := range i.Filters {
		if !slices.Contains(ItemViewFilters, name) {
			return ErrItemViewInvalid
		}
		value = strings.TrimSpace(value)
		if utf8.RuneCountInString(value) > ItemViewValueMaxLength {
			return ErrItemViewInvalid
		}
		if value != "" {
			filters[name] = value
		}
	}
	// a view of nothing is the list as it is
	if len(filters) == 0 {
		return ErrItemViewInvalid
	}
	i.Filters = filters

	return nil
}
