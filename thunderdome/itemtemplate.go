package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ItemTemplateNameMaxLength is the longest name of an item template, in characters
	ItemTemplateNameMaxLength = 60
	// ItemTemplatePrefixMaxLength is the longest title prefix of an item template
	ItemTemplatePrefixMaxLength = 50
	// ItemTemplateDescriptionMaxLength is the longest description of an item template, in characters
	ItemTemplateDescriptionMaxLength = 20000
	// ItemTemplateMaxSubItems is the most sub-items an item template adds
	ItemTemplateMaxSubItems = 20
	// ItemTemplateMaxPerProject is the most item templates a project has
	ItemTemplateMaxPerProject = 50
)

var (
	// ErrItemTemplateNotFound is returned when the project has no such item template
	ErrItemTemplateNotFound = errors.New("ITEM_TEMPLATE_NOT_FOUND")
	// ErrItemTemplateInvalid is returned when a template has no name, or values that are too long or that the project
	// doesn't offer
	ErrItemTemplateInvalid = errors.New("ITEM_TEMPLATE_INVALID")
	// ErrItemTemplateExists is returned when the project has a template of that name
	ErrItemTemplateExists = errors.New("ITEM_TEMPLATE_EXISTS")
	// ErrItemTemplateLimitReached is returned when the project has as many templates as it may
	ErrItemTemplateLimitReached = errors.New("ITEM_TEMPLATE_LIMIT_REACHED")
)

// ItemTemplate holds what a new work item starts with. A new item is made from it by filling in the form with its
// values, and its sub-items are added when the item is created.
type ItemTemplate struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	ItemTemplateInput
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ItemTemplateInput are the values an item template is saved with
type ItemTemplateInput struct {
	Name string `json:"name"`
	// TypeID and PriorityID are empty for none
	TypeID     string `json:"typeId"`
	PriorityID string `json:"priorityId"`
	// TitlePrefix starts the title of the new item, such as "Bug: "
	TitlePrefix string   `json:"titlePrefix"`
	Description string   `json:"description"`
	Labels      []string `json:"labels"`
	StoryPoints string   `json:"storyPoints"`
	// SubItems are the titles of the sub-items that are added, each of the first type one level below the item
	SubItems []string `json:"subItems"`
}

// Normalize trims and validates the values that don't depend on the database
func (i *ItemTemplateInput) Normalize() error {
	i.Name = strings.TrimSpace(i.Name)
	i.StoryPoints = strings.TrimSpace(i.StoryPoints)
	// the space that ends a prefix is wanted, so only the start is trimmed
	i.TitlePrefix = strings.TrimLeft(strings.ToValidUTF8(i.TitlePrefix, ""), " \t\r\n")
	i.Description = strings.ToValidUTF8(i.Description, "")

	if i.Name == "" || utf8.RuneCountInString(i.Name) > ItemTemplateNameMaxLength ||
		utf8.RuneCountInString(i.TitlePrefix) > ItemTemplatePrefixMaxLength ||
		utf8.RuneCountInString(i.Description) > ItemTemplateDescriptionMaxLength ||
		utf8.RuneCountInString(i.StoryPoints) > ItemStoryPointsMaxLength {
		return ErrItemTemplateInvalid
	}

	labels, err := NormalizeItemLabels(i.Labels)
	if err != nil {
		return ErrItemTemplateInvalid
	}
	i.Labels = labels

	subItems := make([]string, 0, len(i.SubItems))
	for _, title := range i.SubItems {
		title = strings.TrimSpace(strings.ToValidUTF8(title, ""))
		if title == "" {
			continue
		}
		if utf8.RuneCountInString(title) > ItemTitleMaxLength {
			return ErrItemTemplateInvalid
		}
		subItems = append(subItems, title)
	}
	if len(subItems) > ItemTemplateMaxSubItems {
		return ErrItemTemplateInvalid
	}
	i.SubItems = subItems

	return nil
}
