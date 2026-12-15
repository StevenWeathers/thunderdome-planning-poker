package thunderdome

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// The two definitions a project keeps
const (
	// DefinitionDone is what an item needs ticked before it is finished
	DefinitionDone = "done"
	// DefinitionReady is what an item needs ticked before it is planned into a sprint
	DefinitionReady = "ready"
)

// What a rule does when an item enters a status, or a sprint, with criteria unticked
const (
	DefinitionModeWarn  = "warn"
	DefinitionModeBlock = "block"
)

// DefinitionMaxCriteria is the most criteria a project has for each of its definitions, so that every item can carry
// them within the checklist's limit
const DefinitionMaxCriteria = 50

var (
	// ErrDefinitionCriterionNotFound is returned when the project has no such criterion
	ErrDefinitionCriterionNotFound = errors.New("DEFINITION_CRITERION_NOT_FOUND")
	// ErrDefinitionInvalid is returned for a criterion or rule that is malformed, or names a type or status that the
	// project doesn't offer
	ErrDefinitionInvalid = errors.New("DEFINITION_INVALID")
	// ErrDefinitionLimitReached is returned when the project has as many criteria as it may
	ErrDefinitionLimitReached = errors.New("DEFINITION_LIMIT_REACHED")
	// ErrDefinitionUnmet is returned when an item has criteria unticked that a rule holds it to
	ErrDefinitionUnmet = errors.New("ITEM_DEFINITION_UNMET")
)

// DefinitionUnmetError names what a rule found unticked, and what the rule does about it
type DefinitionUnmetError struct {
	Kind string
	Mode string
	// Unticked is how many criteria are not ticked
	Unticked int
}

func (e *DefinitionUnmetError) Error() string {
	return ErrDefinitionUnmet.Error() + ":" + e.Kind + ":" + e.Mode + ":" + strconv.Itoa(e.Unticked)
}

func (e *DefinitionUnmetError) Is(target error) bool {
	return target == ErrDefinitionUnmet
}

// DefinitionCriterion is one thing every item has to meet, ticked on each item
type DefinitionCriterion struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// TypeID is the item type it is for, empty for every type
	TypeID   string `json:"typeId"`
	Text     string `json:"text"`
	Position int    `json:"position"`
}

// DefinitionRule says what happens when an item enters the status, for a definition of done, or a sprint, for a
// definition of ready, with criteria unticked
type DefinitionRule struct {
	Kind string `json:"kind"`
	// StatusID is the status a definition of done is checked for, empty for a definition of ready
	StatusID string `json:"statusId"`
	Mode     string `json:"mode"`
}

// ProjectDefinition is a project's criteria and the rules they are held to
type ProjectDefinition struct {
	Criteria []*DefinitionCriterion `json:"criteria"`
	Rules    []*DefinitionRule      `json:"rules"`
}

// DefinitionCriterionInput is what a criterion is made or changed to
type DefinitionCriterionInput struct {
	Kind   string `json:"kind"`
	TypeID string `json:"typeId"`
	Text   string `json:"text"`
}

// Normalize tidies the text and checks the kind
func (i *DefinitionCriterionInput) Normalize() error {
	text, err := NormalizeItemChecklistText(i.Text)
	if err != nil || !ValidDefinitionKind(i.Kind) {
		return ErrDefinitionInvalid
	}
	i.Text = text

	return nil
}

// ValidDefinitionKind says whether the kind is one of the definitions
func ValidDefinitionKind(kind string) bool {
	return kind == DefinitionDone || kind == DefinitionReady
}

// NormalizeDefinitionRules checks the rules, a status having one at most, and a definition of ready one for sprints
func NormalizeDefinitionRules(rules []*DefinitionRule) error {
	seen := make([]string, 0, len(rules))
	for _, r := range rules {
		if r == nil || (r.Mode != DefinitionModeWarn && r.Mode != DefinitionModeBlock) {
			return ErrDefinitionInvalid
		}
		switch r.Kind {
		case DefinitionDone:
			r.StatusID = strings.TrimSpace(r.StatusID)
			if r.StatusID == "" {
				return ErrDefinitionInvalid
			}
		case DefinitionReady:
			r.StatusID = ""
		default:
			return ErrDefinitionInvalid
		}
		key := r.Kind + ":" + r.StatusID
		if slices.Contains(seen, key) {
			return ErrDefinitionInvalid
		}
		seen = append(seen, key)
	}

	return nil
}

type definitionOverrideKey struct{}

// DefinitionOverride says how far a request goes past criteria left unticked: acknowledged is a person going ahead
// despite a warning, admin an administrator of the project going ahead despite a block as well
type DefinitionOverride struct {
	Acknowledged bool
	Admin        bool
}

// WithDefinitionOverride gives the request's context the override it was made with
func WithDefinitionOverride(ctx context.Context, o DefinitionOverride) context.Context {
	return context.WithValue(ctx, definitionOverrideKey{}, o)
}

// Allows says whether the override gets past a rule of the mode
func (o DefinitionOverride) Allows(mode string) bool {
	if mode == DefinitionModeBlock {
		return o.Acknowledged && o.Admin
	}

	return o.Acknowledged
}

// DefinitionOverrideFrom reads the override of the context, none if it has not got one
func DefinitionOverrideFrom(ctx context.Context) DefinitionOverride {
	o, _ := ctx.Value(definitionOverrideKey{}).(DefinitionOverride)

	return o
}

// ErrChecklistEntryFromDefinition is returned when changing the text of, or removing, a checklist entry that comes from
// a criterion of the project's definitions, which are changed in the project's settings
var ErrChecklistEntryFromDefinition = errors.New("CHECKLIST_ENTRY_FROM_DEFINITION")
