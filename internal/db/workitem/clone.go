package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem/itemtransfer"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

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

	// a project with pitches off makes no new ones
	if source.Pitch != nil {
		on, err := pitchesOn(ctx, s.DB, projectID)
		if err != nil {
			return nil, err
		}
		if !on {
			return nil, thunderdome.ErrPitchesOff
		}
	}

	input, err := itemtransfer.CloneInput(source, userID, title)
	if err != nil {
		return nil, err
	}

	clone, err := s.CreateItem(ctx, projectID, userID, input)
	if err != nil {
		return nil, err
	}
	if source.ChecklistTotal == 0 && source.AcceptanceTotal == 0 && len(source.Skills) == 0 && source.Pitch == nil && !source.NiceToHave {
		return clone, nil
	}
	// the skills, entries and criteria come along, none of the last two done or met
	if err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if source.Pitch != nil {
			if err := copyPitch(ctx, tx, source.ID, clone.ID); err != nil {
				return err
			}
		}
		if source.NiceToHave {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.project_item SET nice_to_have = TRUE WHERE id = $1`, clone.ID,
			); err != nil {
				return fmt.Errorf("copy item nice to have error: %w", err)
			}
		}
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
