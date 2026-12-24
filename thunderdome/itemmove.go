package thunderdome

import "errors"

// ErrItemMoveInvalid is returned when an item can't be moved as asked: to the project it is in, or with values the
// target project doesn't offer
var ErrItemMoveInvalid = errors.New("ITEM_MOVE_INVALID")

// ErrItemMoveMappingRequired is returned when a type or status the moved items use has no match in the target project
var ErrItemMoveMappingRequired = errors.New("ITEM_MOVE_MAPPING_REQUIRED")

// ItemHistoryProject records the move of an item to another project, with the project and key it had and now has
const ItemHistoryProject = "project"

// ItemMoveChoice is what a type, status or priority of the moved items becomes in the target project: an entry it
// offers, one created from the original, or for a priority nothing
type ItemMoveChoice struct {
	// ID is the entry of the target project to use
	ID string `json:"id"`
	// Create makes a copy of the original in the target project's owner instead of using ID
	Create bool `json:"create"`
}

// ItemMoveMapping holds the choice for each type, status and priority the moved items use, by the ID it has now.
// What the target project offers under the same key is used when there is no choice.
type ItemMoveMapping struct {
	Types      map[string]ItemMoveChoice `json:"types"`
	Statuses   map[string]ItemMoveChoice `json:"statuses"`
	Priorities map[string]ItemMoveChoice `json:"priorities"`
}

// ItemMoveLookup is a type, status or priority the moved items use, with the entry the target project offers under the
// same key
type ItemMoveLookup struct {
	ItemLookup
	// Count is how many of the moved items use it
	Count int `json:"count"`
	// SuggestedID is the target entry with the same key, empty when there is none
	SuggestedID string `json:"suggestedId"`
}

// ItemMovePreview shows what moving an item takes along and what the target project offers instead
type ItemMovePreview struct {
	// Count is the item and the sub-items that go with it
	Count      int               `json:"count"`
	Types      []*ItemMoveLookup `json:"types"`
	Statuses   []*ItemMoveLookup `json:"statuses"`
	Priorities []*ItemMoveLookup `json:"priorities"`
	// CanCreate is whether the person may copy entries into the target project's owner
	CanCreate bool `json:"canCreate"`
	// DroppedAssignees and DroppedSkills are who and what a clone into the target would be without
	DroppedAssignees []string `json:"droppedAssignees,omitempty"`
	DroppedSkills    []string `json:"droppedSkills,omitempty"`
	// Target is what the target project offers
	Target ItemLookups `json:"target"`
}

// ItemLocation is where an item is now, found from a link or key that may name where it used to be
type ItemLocation struct {
	ProjectID string `json:"projectId"`
	ItemID    string `json:"itemId"`
	ItemKey   string `json:"itemKey"`
}
