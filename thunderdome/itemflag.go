package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// ItemFlagReasonMaxLength is the longest reason for a flag, in characters
const ItemFlagReasonMaxLength = 500

// ErrItemFlagInvalid is returned when the reason for a flag is too long
var ErrItemFlagInvalid = errors.New("ITEM_FLAG_INVALID")

// ItemFlag marks a work item as needing attention, and may say why
type ItemFlag struct {
	// Reason is empty when none was given
	Reason    string    `json:"reason"`
	FlaggedAt time.Time `json:"flaggedAt"`
	// FlaggedBy is the ID of who set it, nil when their account is gone, and FlaggedByName their name
	FlaggedBy     *string `json:"flaggedBy"`
	FlaggedByName string  `json:"flaggedByName"`
}

// ItemFlagInput is what a flag is set with
type ItemFlagInput struct {
	Reason string `json:"reason"`
}

// ItemFlagClearInput is what a flag is cleared with
type ItemFlagClearInput struct {
	// Reason says why the flag is cleared, and may be left out
	Reason string `json:"reason"`
}

// NormalizeItemFlagReason tidies the reason for a flag, which may take a few lines and may be left out
func NormalizeItemFlagReason(reason string) (string, error) {
	reason = strings.TrimSpace(strings.ToValidUTF8(reason, ""))
	if utf8.RuneCountInString(reason) > ItemFlagReasonMaxLength {
		return "", ErrItemFlagInvalid
	}

	return reason, nil
}
