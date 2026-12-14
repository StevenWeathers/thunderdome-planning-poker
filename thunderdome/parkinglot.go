package thunderdome

import "errors"

// the severities of a parking lot item, least to most severe
const (
	ParkingLotSeverityLow      = "low"
	ParkingLotSeverityMedium   = "medium"
	ParkingLotSeverityHigh     = "high"
	ParkingLotSeverityCritical = "critical"
)

// the statuses of a parking lot item. Open items are in the parking lot, the others are in its history.
const (
	ParkingLotStatusOpen     = "open"
	ParkingLotStatusResolved = "resolved"
	ParkingLotStatusDropped  = "dropped"
)

// limits of a parking lot item's text, which the title and resolution note are plain text of
const (
	ParkingLotTitleMax      = 200
	ParkingLotResolutionMax = 2000
)

// ParkingLotHistoryMaxPage is the most history items given at once
const ParkingLotHistoryMaxPage = 100

var (
	// ErrParkingLotItemInvalid is returned when an item has no title, a title or note that is too long, an unknown
	// severity or status, or names an owner, check-in or work item it can't
	ErrParkingLotItemInvalid = errors.New("PARKING_LOT_ITEM_INVALID")
	// ErrParkingLotItemNotFound is returned when the team has no such item
	ErrParkingLotItemNotFound = errors.New("PARKING_LOT_ITEM_NOT_FOUND")
	// ErrParkingLotItemNotAllowed is returned when someone other than an item's reporter, owner or a team admin
	// changes it
	ErrParkingLotItemNotAllowed = errors.New("REQUIRES_PARKING_LOT_ITEM_OWNER")
)

// ValidParkingLotSeverity is whether the value is a severity
func ValidParkingLotSeverity(severity string) bool {
	switch severity {
	case ParkingLotSeverityLow, ParkingLotSeverityMedium, ParkingLotSeverityHigh, ParkingLotSeverityCritical:
		return true
	}

	return false
}

// ParkingLotItem is a topic a team's standup parked, to be dealt with after it
type ParkingLotItem struct {
	ID     string `json:"id"`
	TeamID string `json:"teamId"`
	Title  string `json:"title"`
	// Description is sanitized rich text
	Description string `json:"description"`
	// Reporter is who parked it, which doesn't change. It is empty when their account is gone.
	Reporter *TeamUser `json:"reporter"`
	// Owner is who it is assigned to, if anyone
	Owner    *TeamUser `json:"owner"`
	Severity string    `json:"severity"`
	Status   string    `json:"status"`
	// Resolution is the note given when it was resolved or dropped
	Resolution   string    `json:"resolution"`
	ResolvedBy   *TeamUser `json:"resolvedBy"`
	ResolvedDate *string   `json:"resolvedDate"`
	// CheckinID and CheckinDate are of the check-in it was raised from, if any and still there
	CheckinID   *string `json:"checkinId"`
	CheckinDate *string `json:"checkinDate"`
	// WorkItem is the work item it is linked to, as the viewer may see it. It is only given where Projects are on.
	WorkItem *LinkedItem `json:"workItem"`
	// WorkItemID is read from the database, and not sent on
	WorkItemID *string `json:"-"`
	// DaysParked is how many days it was parked, until it was resolved or dropped when it was
	DaysParked  int    `json:"daysParked"`
	CreatedDate string `json:"createdDate"`
	UpdatedDate string `json:"updatedDate"`
}

// ParkingLotSummary is what a team's open parking lot items come to
type ParkingLotSummary struct {
	OpenCount int `json:"openCount"`
	// HighestSeverity is the highest of the open items, empty when there are none
	HighestSeverity string `json:"highestSeverity"`
}

// ParkingLotItemInput is what a person says of an item they park or change. The reporter, status and check-in it was
// raised from are not changed by it, and the check-in is only named when parking.
type ParkingLotItemInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	// OwnerID is who it is assigned to, empty for no one
	OwnerID  string `json:"ownerId"`
	Severity string `json:"severity"`
	// CheckinID is the check-in it was raised from, empty for none
	CheckinID string `json:"checkinId"`
	// WorkItemID is the work item it is linked to: empty for none, and left out to keep the one it has
	WorkItemID *string `json:"workItemId"`
}
