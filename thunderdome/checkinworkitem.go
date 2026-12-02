package thunderdome

import (
	"errors"
	"regexp"
)

// CheckinWorkItemMaxPerField is the most work items a check-in names under yesterday, today or blockers each
const CheckinWorkItemMaxPerField = 10

// ErrCheckinWorkItemInvalid is returned when a check-in names a work item that isn't there, one in a project the person
// can't open, or more than may be named
var ErrCheckinWorkItemInvalid = errors.New("CHECKIN_WORK_ITEM_INVALID")

// the fields of a check-in that name work items
const (
	CheckinFieldYesterday = "yesterday"
	CheckinFieldToday     = "today"
	CheckinFieldBlockers  = "blockers"
)

// CheckinWorkItemRefs are the work items, by ID, that a check-in names under each of its fields
type CheckinWorkItemRefs struct {
	Yesterday []string `json:"yesterday"`
	Today     []string `json:"today"`
	Blockers  []string `json:"blockers"`
}

var itemIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ByField gives the IDs named under each field, with repeats and mistakes taken out: an ID that isn't one makes the
// whole set invalid, as do too many of them
func (r *CheckinWorkItemRefs) ByField() (map[string][]string, error) {
	fields := map[string][]string{}
	for field, ids := range map[string][]string{
		CheckinFieldYesterday: r.Yesterday, CheckinFieldToday: r.Today, CheckinFieldBlockers: r.Blockers,
	} {
		seen := map[string]bool{}
		unique := make([]string, 0, len(ids))
		for _, id := range ids {
			if !itemIDPattern.MatchString(id) {
				return nil, ErrCheckinWorkItemInvalid
			}
			if !seen[id] {
				seen[id] = true
				unique = append(unique, id)
			}
		}
		if len(unique) > CheckinWorkItemMaxPerField {
			return nil, ErrCheckinWorkItemInvalid
		}
		fields[field] = unique
	}

	return fields, nil
}

// CheckinWorkItem is a work item a check-in names under one of its fields, as the viewer may see it: of one in a
// project they can't open only the key is given
type CheckinWorkItem struct {
	// Field is yesterday, today or blockers
	Field string     `json:"field"`
	Item  LinkedItem `json:"item"`
	// ItemID is read from the database, and not sent on
	ItemID string `json:"-"`
}
