package thunderdome

import (
	"errors"
	"slices"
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
	// ItemFormIntroMaxLength is the longest introduction of an intake form, in characters
	ItemFormIntroMaxLength = 1000
	// ItemFormSubmissionsPerHour is the most work items one person makes through a project's intake forms in an hour
	ItemFormSubmissionsPerHour = 20
	// ItemFormCustomFieldsMax is the most custom fields an intake form asks for
	ItemFormCustomFieldsMax = 10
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
	// ErrItemFormRateLimited is returned when a person has sent as many forms to a project as they may this hour
	ErrItemFormRateLimited = errors.New("ITEM_FORM_RATE_LIMITED")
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
	// Checklist is the text of the checklist entries that are added, none of them checked
	Checklist []string `json:"checklist"`
	// AcceptanceCriteria are the acceptance criteria that are added, none of them met
	AcceptanceCriteria []ItemAcceptanceCriterionInput `json:"acceptanceCriteria"`
	// CustomFields are the values of custom fields a new item starts with, by field ID
	CustomFields map[string]any `json:"customFields"`
	// IsForm offers the template as an intake form, which any member of the project can fill in, viewers included. A form
	// needs a type.
	IsForm bool `json:"isForm"`
	// FormIntro is the plain text shown above the form
	FormIntro string `json:"formIntro"`
	// FormFields are the fields besides the title that the form asks for, the rest keep the template's values. A custom
	// field is asked for by its reference, cf.<fieldId>.
	FormFields []string `json:"formFields"`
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

	if err := i.normalizeForm(); err != nil {
		return err
	}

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

	checklist := make([]string, 0, len(i.Checklist))
	for _, text := range i.Checklist {
		text = strings.TrimSpace(strings.ToValidUTF8(text, ""))
		if text == "" {
			continue
		}
		if utf8.RuneCountInString(text) > ItemChecklistMaxTextLength || strings.ContainsAny(text, "\r\n") {
			return ErrItemTemplateInvalid
		}
		checklist = append(checklist, text)
	}
	if len(checklist) > ItemChecklistMaxPerItem {
		return ErrItemTemplateInvalid
	}
	i.Checklist = checklist

	criteria, err := NormalizeItemAcceptanceCriteria(i.AcceptanceCriteria)
	if err != nil {
		return ErrItemTemplateInvalid
	}
	i.AcceptanceCriteria = criteria

	if len(i.CustomFields) > CustomFieldsMaxPerOwner {
		return ErrItemTemplateInvalid
	}
	if i.CustomFields == nil {
		i.CustomFields = map[string]any{}
	}

	return nil
}

// the fields besides the title that an intake form can ask for
const (
	ItemFormFieldDescription = "description"
	ItemFormFieldPriority    = "priority"
	ItemFormFieldLabels      = "labels"
	ItemFormFieldStoryPoints = "storyPoints"
	ItemFormFieldTechDebt    = "techDebt"
)

// ItemFormFields are the fields an intake form can ask for, in the order the form shows them
var ItemFormFields = []string{
	ItemFormFieldDescription, ItemFormFieldPriority, ItemFormFieldLabels, ItemFormFieldStoryPoints,
	ItemFormFieldTechDebt,
}

// normalizeForm tidies the intake form values, which a template that isn't a form doesn't keep
func (i *ItemTemplateInput) normalizeForm() error {
	i.FormIntro = strings.TrimSpace(strings.ToValidUTF8(i.FormIntro, ""))
	if !i.IsForm {
		i.FormIntro = ""
		i.FormFields = []string{}
		return nil
	}

	// the item has to have a type, and only the template can give it one
	if i.TypeID == "" || utf8.RuneCountInString(i.FormIntro) > ItemFormIntroMaxLength {
		return ErrItemTemplateInvalid
	}
	var custom []string
	for _, field := range i.FormFields {
		if id, ok := ParseCustomFieldRef(field); ok {
			// each once, as the project's fields have them
			if ref := CustomFieldRef(id); !slices.Contains(custom, ref) {
				custom = append(custom, ref)
			}
			continue
		}
		if !slices.Contains(ItemFormFields, field) {
			return ErrItemTemplateInvalid
		}
	}
	if len(custom) > ItemFormCustomFieldsMax {
		return ErrItemTemplateInvalid
	}
	i.FormFields = append(slices.DeleteFunc(slices.Clone(ItemFormFields), func(field string) bool {
		return !slices.Contains(i.FormFields, field)
	}), custom...)

	return nil
}

// Asks tells whether the form asks for a field
func (t *ItemTemplate) Asks(field string) bool {
	return t.IsForm && slices.Contains(t.FormFields, field)
}

// ItemFormSubmission is what a person fills in on an intake form. Fields the form doesn't ask for are ignored.
type ItemFormSubmission struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	PriorityID  string   `json:"priorityId"`
	Labels      []string `json:"labels"`
	StoryPoints string   `json:"storyPoints"`
	// TechDebt flags the item as tech debt, when the form asks
	TechDebt bool `json:"techDebt"`
	// CustomFields are the values of the custom fields the form asks for, by field ID
	CustomFields map[string]any `json:"customFields"`
}

// ItemInput makes the work item a submission asks for: the template gives the type, the title prefix and what the form
// doesn't ask for, and the sub-items are added when the item is created. The input still has to be normalized.
func (t *ItemTemplate) ItemInput(submission ItemFormSubmission) (ItemInput, error) {
	// the prefix alone isn't a title
	title := strings.TrimSpace(submission.Title)
	if title == "" {
		return ItemInput{}, ErrItemInvalid
	}

	input := ItemInput{
		Title:       t.TitlePrefix + title,
		TypeID:      t.TypeID,
		PriorityID:  t.PriorityID,
		Description: t.Description,
		Labels:      slices.Clone(t.Labels),
		StoryPoints: t.StoryPoints,
		TemplateID:  t.ID,
	}
	if t.Asks(ItemFormFieldDescription) {
		if utf8.RuneCountInString(submission.Description) > ItemTemplateDescriptionMaxLength {
			return input, ErrItemInvalid
		}
		input.Description = submission.Description
	}
	if t.Asks(ItemFormFieldPriority) && submission.PriorityID != "" {
		input.PriorityID = submission.PriorityID
	}
	if t.Asks(ItemFormFieldLabels) {
		input.Labels = append(input.Labels, submission.Labels...)
	}
	if t.Asks(ItemFormFieldTechDebt) {
		input.TechDebt = submission.TechDebt
	}
	if t.Asks(ItemFormFieldStoryPoints) && strings.TrimSpace(submission.StoryPoints) != "" {
		input.StoryPoints = submission.StoryPoints
	}

	for _, field := range t.FormFields {
		id, ok := ParseCustomFieldRef(field)
		if !ok || !t.Asks(field) {
			continue
		}
		if value, given := submission.CustomFields[id]; given {
			if input.CustomFields == nil {
				input.CustomFields = make(map[string]any)
			}
			input.CustomFields[id] = value
		}
	}

	return input, input.Normalize()
}
