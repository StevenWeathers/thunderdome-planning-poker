package itemtransfer

import (
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// cloneTitlePrefix starts the title of a clone that wasn't given one
const cloneTitlePrefix = "Clone of "

// CloneInput is the new item a clone of source is created from, as if the person cloning had written it: they report
// it, and it keeps the title, description, type, priority, story points, labels, assignees and parent. Without a title
// the clone is called "Clone of" and the original's title.
func CloneInput(source *thunderdome.Item, userID string, title string) (thunderdome.ItemInput, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = clipTitle(cloneTitlePrefix + source.Title)
	}

	input := thunderdome.ItemInput{
		Title: title, Description: source.Description, TypeID: source.TypeID, StoryPoints: source.StoryPoints,
		OriginalEstimateHours: source.OriginalEstimateHours,
		TechDebt:              source.TechDebt, DebtImpact: source.DebtImpact, DebtEffort: source.DebtEffort,
		Labels: source.Labels, AssigneeIDs: make([]string, 0, len(source.Assignees)),
		ActorID: userID, SkipDefaultAssignee: true,
	}
	if source.ParentID != nil {
		input.ParentID = *source.ParentID
	}
	if source.PriorityID != nil {
		input.PriorityID = *source.PriorityID
	}
	for _, assignee := range source.Assignees {
		input.AssigneeIDs = append(input.AssigneeIDs, assignee.ID)
	}

	err := input.Normalize()

	return input, err
}

// clipTitle shortens a title to the longest one kept
func clipTitle(title string) string {
	if utf8.RuneCountInString(title) <= thunderdome.ItemTitleMaxLength {
		return title
	}

	return string([]rune(title)[:thunderdome.ItemTitleMaxLength])
}
