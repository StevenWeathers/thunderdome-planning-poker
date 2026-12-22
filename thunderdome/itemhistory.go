package thunderdome

import "time"

// The fields of a work item its history follows. ItemHistoryCreated marks its creation, with the status it began in.
// ItemHistoryArchived and ItemHistoryRestored name the item above it that took it along, if one did.
const (
	ItemHistoryCreated               = "created"
	ItemHistoryArchived              = "archived"
	ItemHistoryRestored              = "restored"
	ItemHistoryTitle                 = "title"
	ItemHistoryDescription           = "description"
	ItemHistoryType                  = "type"
	ItemHistoryStatus                = "status"
	ItemHistoryPriority              = "priority"
	ItemHistoryParent                = "parent"
	ItemHistoryRelease               = "release"
	ItemHistorySprint                = "sprint"
	ItemHistoryCooldown              = "cooldown"
	ItemHistoryStoryPoints           = "storyPoints"
	ItemHistoryOriginalEstimate      = "originalEstimate"
	ItemHistoryTechDebt              = "techDebt"
	ItemHistoryDebtImpact            = "debtImpact"
	ItemHistoryDebtEffort            = "debtEffort"
	ItemHistoryStartDate             = "startDate"
	ItemHistoryEndDate               = "endDate"
	ItemHistoryAssignees             = "assignees"
	ItemHistoryReporter              = "reporter"
	ItemHistoryLabels                = "labels"
	ItemHistorySkills                = "skills"
	ItemHistoryExternalReferenceID   = "externalReferenceId"
	ItemHistoryExternalReferenceLink = "externalReferenceLink"
	ItemHistorySolution              = "solution"
	ItemHistoryRabbitHoles           = "rabbitHoles"
	ItemHistoryNoGos                 = "noGos"
	ItemHistoryAppetite              = "appetite"
	ItemHistoryBetState              = "betState"
	ItemHistoryNiceToHave            = "niceToHave"
	// ItemHistoryLinks records a link added or removed, with the other item's key as the name and the relation as the
	// key
	ItemHistoryLinks = "links"
	// ItemHistoryAttachments records a file attached or removed, with its name
	ItemHistoryAttachments = "attachments"
	// ItemHistoryWebLinks records a web link added or removed, with its title
	ItemHistoryWebLinks = "webLinks"
	// ItemHistoryChecklist records a checklist entry added or removed, with its text. Changing the text is the old one
	// removed and the new one added.
	ItemHistoryChecklist = "checklist"
	// ItemHistoryChecklistChecked records a checklist entry checked, with its text as what it became, or unchecked, with
	// its text as what it was
	ItemHistoryChecklistChecked = "checklistChecked"
	// ItemHistoryAcceptance records an acceptance criterion added or removed, with its text. Changing the text is the old
	// one removed and the new one added.
	ItemHistoryAcceptance = "acceptance"
	// ItemHistoryAcceptanceMet records an acceptance criterion met, with its text as what it became, or set back to not
	// met, with its text as what it was
	ItemHistoryAcceptanceMet = "acceptanceMet"
	// ItemHistoryCodeLinks records a commit or pull request linked by a code host's webhook, with its title
	ItemHistoryCodeLinks = "codeLinks"
	// ItemHistoryStatusSkipped records a status a rule would have given the item but its workflow didn't allow. The
	// title of what asked for it is what it was, and the status wanted is what it became.
	ItemHistoryStatusSkipped = "statusSkipped"
	// ItemHistoryFlag records a flag set, changed or cleared, with its reason
	ItemHistoryFlag = "flag"
	// ItemHistoryFlagCleared records a flag cleared, with the reason it had as what it was and the reason it was
	// cleared for, if one was given, as what it became. Flags cleared before reasons were asked for are in ItemHistoryFlag
	// with nothing to become.
	ItemHistoryFlagCleared = "flagCleared"
)

// ItemHistoryValue is one value a field had. Text fields and labels only have a name. Types, statuses, priorities and
// parents keep the name they had, so that history still reads when they are gone. People are stored by ID alone and
// named when read, so a deleted account leaves no name behind.
type ItemHistoryValue struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	// Key and IsGlobal identify the global entries to translate
	Key      string `json:"key,omitempty"`
	IsGlobal bool   `json:"isGlobal,omitempty"`
	// Category is a status's
	Category string `json:"category,omitempty"`
}

// ItemHistoryEntry is a change to one field of a work item. Fields changed together share their user and time.
type ItemHistoryEntry struct {
	ID    int64  `json:"id"`
	Field string `json:"field"`
	// From and To are empty when the field had no value, and for the description, which is not kept
	From []ItemHistoryValue `json:"from"`
	To   []ItemHistoryValue `json:"to"`
	// User made the change, nil when their account is gone
	User *ItemAssignee `json:"user"`
	// Source is what made the change when it wasn't a person, ItemHistorySourceCodeHost or empty
	Source    string    `json:"source,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// What can make a change to an item without a person
const (
	ItemHistorySourceCodeHost   = "codeHost"
	ItemHistorySourceAutomation = "automation"
)
