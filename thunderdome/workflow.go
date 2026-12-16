package thunderdome

import (
	"errors"
	"slices"
	"strings"
)

// The fields a workflow can require before an item enters a status
const (
	ItemFieldAssignee    = "assignee"
	ItemFieldStoryPoints = "storyPoints"
	ItemFieldPriority    = "priority"
	ItemFieldDescription = "description"
	ItemFieldLabels      = "labels"
	ItemFieldStartDate   = "startDate"
	ItemFieldEndDate     = "endDate"
)

// ItemWorkflowCustomFieldsMax is the most custom fields a workflow requires for a type, over all its statuses
const ItemWorkflowCustomFieldsMax = 50

// ItemRequirableFields are the fields a workflow can require, besides custom fields, which are named by their
// reference, cf.<fieldId>
var ItemRequirableFields = []string{
	ItemFieldAssignee, ItemFieldStoryPoints, ItemFieldPriority, ItemFieldDescription, ItemFieldLabels,
	ItemFieldStartDate, ItemFieldEndDate, ItemFieldAcceptanceCriteria,
}

var (
	// ErrItemWorkflowInvalid is returned when a workflow names a status, type or field the scope can't use
	ErrItemWorkflowInvalid = errors.New("ITEM_WORKFLOW_INVALID")
	// ErrItemTransitionNotAllowed is returned when the workflow of the item's type doesn't let it move to the status
	ErrItemTransitionNotAllowed = errors.New("ITEM_TRANSITION_NOT_ALLOWED")
	// ErrItemFieldsRequired is returned when the workflow requires fields the item hasn't got to enter the status
	ErrItemFieldsRequired = errors.New("ITEM_FIELDS_REQUIRED")
)

// ItemFieldsRequiredError names the fields missing for an item to enter a status
type ItemFieldsRequiredError struct {
	Fields []string
}

func (e *ItemFieldsRequiredError) Error() string {
	return ErrItemFieldsRequired.Error() + ":" + strings.Join(e.Fields, ",")
}

func (e *ItemFieldsRequiredError) Is(target error) bool {
	return target == ErrItemFieldsRequired
}

// ItemWorkflowTransition lets items move from one status to another
type ItemWorkflowTransition struct {
	FromStatusID string `json:"fromStatusId"`
	ToStatusID   string `json:"toStatusId"`
}

// ItemWorkflowRequirement lists the fields an item needs filled in to enter a status
type ItemWorkflowRequirement struct {
	StatusID string   `json:"statusId"`
	Fields   []string `json:"fields"`
}

// ItemWorkflow is the rules for the items of one type. A status with no transitions listed can move to any status,
// one with some can only move to those. The rules of the most specific scope having any for the type are the ones used.
type ItemWorkflow struct {
	TypeID       string                     `json:"typeId"`
	Transitions  []*ItemWorkflowTransition  `json:"transitions"`
	Requirements []*ItemWorkflowRequirement `json:"requirements"`
	// Inherited rules belong to a parent of the scope listed
	Inherited bool `json:"inherited"`
}

// Empty says the workflow has no rules
func (w *ItemWorkflow) Empty() bool {
	return w == nil || (len(w.Transitions) == 0 && len(w.Requirements) == 0)
}

// CanMove says whether the workflow lets an item move between the statuses, staying where it is is always allowed
func (w *ItemWorkflow) CanMove(fromStatusID string, toStatusID string) bool {
	if w == nil || fromStatusID == toStatusID {
		return true
	}
	restricted := false
	for _, t := range w.Transitions {
		if t.FromStatusID != fromStatusID {
			continue
		}
		if t.ToStatusID == toStatusID {
			return true
		}
		restricted = true
	}

	return !restricted
}

// Missing gets the fields the workflow requires to enter the status that the item hasn't got, in a fixed order
func (w *ItemWorkflow) Missing(statusID string, input ItemInput) []string {
	if w == nil {
		return nil
	}
	var required []string
	for _, req := range w.Requirements {
		if req.StatusID == statusID {
			required = append(required, req.Fields...)
		}
	}

	var missing []string
	for _, field := range ItemRequirableFields {
		if slices.Contains(required, field) && !itemHasField(input, field) {
			missing = append(missing, field)
		}
	}
	// custom fields follow, in the order of their references
	slices.Sort(required)
	for _, field := range slices.Compact(required) {
		if id, ok := ParseCustomFieldRef(field); ok && !CustomFieldHasValue(input.CustomFields[id]) {
			missing = append(missing, field)
		}
	}

	return missing
}

// Requires says whether the workflow requires the field to enter the status
func (w *ItemWorkflow) Requires(statusID string, field string) bool {
	if w == nil {
		return false
	}
	for _, req := range w.Requirements {
		if req.StatusID == statusID && slices.Contains(req.Fields, field) {
			return true
		}
	}

	return false
}

// CustomFieldHasValue says whether a value given for a custom field is one that fills it in: not nothing, blank text
// or an unchecked box
func CustomFieldHasValue(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case string:
		return strings.TrimSpace(v) != ""
	case bool:
		return v
	case []string:
		return len(v) > 0
	case []any:
		return len(v) > 0
	}

	return true
}

// WithKnownCustomFields gives the workflow without the requirements of custom fields that aren't among the IDs, such
// as those since deleted, which nothing could fill in
func (w *ItemWorkflow) WithKnownCustomFields(ids []string) *ItemWorkflow {
	if w == nil {
		return nil
	}
	copied := *w
	copied.Requirements = make([]*ItemWorkflowRequirement, 0, len(w.Requirements))
	for _, req := range w.Requirements {
		kept := &ItemWorkflowRequirement{StatusID: req.StatusID}
		for _, field := range req.Fields {
			if id, ok := ParseCustomFieldRef(field); ok && !slices.Contains(ids, id) {
				continue
			}
			kept.Fields = append(kept.Fields, field)
		}
		copied.Requirements = append(copied.Requirements, kept)
	}

	return &copied
}

func itemHasField(input ItemInput, field string) bool {
	switch field {
	case ItemFieldAssignee:
		return len(input.AssigneeIDs) > 0
	case ItemFieldStoryPoints:
		return strings.TrimSpace(input.StoryPoints) != ""
	case ItemFieldPriority:
		return input.PriorityID != ""
	case ItemFieldDescription:
		return strings.TrimSpace(input.Description) != ""
	case ItemFieldLabels:
		return len(input.Labels) > 0
	case ItemFieldStartDate:
		return input.StartDate != ""
	case ItemFieldEndDate:
		return input.EndDate != ""
	}

	return true
}

// Normalize drops repeats, and fails on transitions to the same status or fields that can't be required
func (w *ItemWorkflow) Normalize() error {
	transitions := make([]*ItemWorkflowTransition, 0, len(w.Transitions))
	for _, t := range w.Transitions {
		if t == nil || t.FromStatusID == "" || t.ToStatusID == "" || t.FromStatusID == t.ToStatusID {
			return ErrItemWorkflowInvalid
		}
		if !slices.ContainsFunc(transitions, func(o *ItemWorkflowTransition) bool { return *o == *t }) {
			transitions = append(transitions, t)
		}
	}
	w.Transitions = transitions

	requirements := make([]*ItemWorkflowRequirement, 0, len(w.Requirements))
	for _, req := range w.Requirements {
		if req == nil || req.StatusID == "" {
			return ErrItemWorkflowInvalid
		}
		for index, field := range req.Fields {
			if id, ok := ParseCustomFieldRef(field); ok {
				req.Fields[index] = CustomFieldRef(id)
			} else if !slices.Contains(ItemRequirableFields, field) {
				return ErrItemWorkflowInvalid
			}
		}
		index := slices.IndexFunc(requirements, func(o *ItemWorkflowRequirement) bool { return o.StatusID == req.StatusID })
		if index < 0 {
			requirements = append(requirements, &ItemWorkflowRequirement{StatusID: req.StatusID})
			index = len(requirements) - 1
		}
		requirements[index].Fields = append(requirements[index].Fields, req.Fields...)
	}
	requirements = slices.DeleteFunc(requirements, func(req *ItemWorkflowRequirement) bool {
		slices.Sort(req.Fields)
		req.Fields = slices.Compact(req.Fields)

		return len(req.Fields) == 0
	})
	w.Requirements = requirements

	custom := 0
	for _, req := range requirements {
		for _, field := range req.Fields {
			if _, ok := ParseCustomFieldRef(field); ok {
				custom++
			}
		}
	}
	if custom > ItemWorkflowCustomFieldsMax {
		return ErrItemWorkflowInvalid
	}

	return nil
}
