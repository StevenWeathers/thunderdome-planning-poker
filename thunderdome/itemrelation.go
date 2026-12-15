package thunderdome

import "errors"

// How a work item is linked to another, as read from that item. They are called relations here to keep them apart
// from the external reference link.
const (
	ItemRelationBlocks       = "blocks"
	ItemRelationBlockedBy    = "blockedBy"
	ItemRelationDuplicates   = "duplicates"
	ItemRelationDuplicatedBy = "duplicatedBy"
	ItemRelationRelatesTo    = "relatesTo"
	// ItemRelationSatisfies is work that builds a requirement, read from the work
	ItemRelationSatisfies   = "satisfies"
	ItemRelationSatisfiedBy = "satisfiedBy"
	// ItemRelationVerifies is work that proves a requirement is met, read from the work
	ItemRelationVerifies   = "verifies"
	ItemRelationVerifiedBy = "verifiedBy"
	// ItemRelationDerivedFrom is a requirement that comes from a broader one, its parent
	ItemRelationDerivedFrom = "derivedFrom"
	ItemRelationParentOf    = "parentOf"
)

// ItemRelationSearchLimit is the most items one search for something to link returns
const ItemRelationSearchLimit = 20

var (
	// ErrItemRelationNotFound is returned when the work item has no such link the viewer can see
	ErrItemRelationNotFound = errors.New("ITEM_RELATION_NOT_FOUND")
	// ErrItemRelationInvalid is returned when the relation is unknown, or the other item can't be linked to
	ErrItemRelationInvalid = errors.New("ITEM_RELATION_INVALID")
	// ErrItemRelationExists is returned when the two items are already linked
	ErrItemRelationExists = errors.New("ITEM_RELATION_EXISTS")
)

// ItemViewer is who is looking across projects, which decides what they see of them
type ItemViewer struct {
	UserID string
	// IsAdmin is set for global admins
	IsAdmin bool
}

// LinkedItemStatus describes the status of an item whose project may use statuses the viewer doesn't have at hand
type LinkedItemStatus struct {
	Name     string `json:"name"`
	Key      string `json:"key"`
	IsGlobal bool   `json:"isGlobal"`
	Color    string `json:"color"`
	Category string `json:"category"`
	// NotDelivered is set when the status closes work without delivering it
	NotDelivered bool `json:"notDelivered"`
}

// LinkedItem is the other end of a link, which may be in another project. When the viewer can't open it, it is
// Restricted and only its key is given.
type LinkedItem struct {
	ID          string           `json:"id"`
	ProjectID   string           `json:"projectId"`
	ProjectName string           `json:"projectName"`
	ItemKey     string           `json:"itemKey"`
	Title       string           `json:"title"`
	Status      LinkedItemStatus `json:"status"`
	Archived    bool             `json:"archived"`
	Restricted  bool             `json:"restricted"`
}

// ItemRelation is a link from one work item to another
type ItemRelation struct {
	ID       string     `json:"id"`
	Relation string     `json:"relation"`
	Item     LinkedItem `json:"item"`
}
