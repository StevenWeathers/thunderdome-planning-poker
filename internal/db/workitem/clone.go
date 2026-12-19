package workitem

import (
	"context"
	"database/sql"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// cloneTitlePrefix starts the title of a clone that wasn't given one
const cloneTitlePrefix = "Clone of "

// CloneItem makes a new item from another's title, description, type, priority, story points, labels, assignees and
// skills still in use and parent, as if the person cloning had created it: they report it, it takes the first status offered and goes to the
// end of the project's order. Its checklist and acceptance criteria are copied, with none checked or met. Its sub-items, comments, files, links, history, sprint, release and dates aren't copied.
// An archived item can be cloned. Without a title the clone is called "Clone of" and the original's title.
func (s *Service) CloneItem(ctx context.Context, projectID string, itemID string, userID string, title string,
) (*thunderdome.Item, error) {
	source, err := s.GetItem(ctx, projectID, itemID)
	if err != nil {
		return nil, err
	}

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
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	clone, err := s.CreateItem(ctx, projectID, userID, input)
	if err != nil {
		return nil, err
	}
	if source.ChecklistTotal == 0 && source.AcceptanceTotal == 0 && len(source.Skills) == 0 {
		return clone, nil
	}
	// the skills, entries and criteria come along, none of the last two done or met
	if err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := copyItemSkills(ctx, tx, projectID, source.ID, clone.ID); err != nil {
			return err
		}
		if source.ChecklistTotal > 0 {
			if err := copyChecklist(ctx, tx, projectID, source.ID, clone.ID); err != nil {
				return err
			}
		}
		if source.AcceptanceTotal == 0 {
			return nil
		}

		return copyAcceptance(ctx, tx, projectID, source.ID, clone.ID)
	}); err != nil {
		return nil, err
	}

	return s.GetItem(ctx, projectID, clone.ID)
}

// clipTitle shortens a title to the longest one kept
func clipTitle(title string) string {
	if utf8.RuneCountInString(title) <= thunderdome.ItemTitleMaxLength {
		return title
	}

	return string([]rune(title)[:thunderdome.ItemTitleMaxLength])
}
