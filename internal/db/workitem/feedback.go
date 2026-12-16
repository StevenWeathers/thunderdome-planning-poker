package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CreateItemForFeedbackPost creates a work item in the post's project and ties the post to it in one transaction, so
// that a failure leaves neither half done. The caller syncs the status of the post afterwards.
func (s *Service) CreateItemForFeedbackPost(ctx context.Context, projectID string, postID string, userID string,
	input thunderdome.ItemInput,
) (string, error) {
	var itemID string

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var state string
		var linked bool
		err := tx.QueryRowContext(ctx,
			`SELECT state, item_id IS NOT NULL OR release_id IS NOT NULL
			FROM thunderdome.feedback_post WHERE project_id = $1 AND id = $2 FOR UPDATE`, projectID, postID,
		).Scan(&state, &linked)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrFeedbackPostNotFound
		}
		if err != nil {
			return fmt.Errorf("get feedback post error: %w", err)
		}
		if state == thunderdome.FeedbackStateMerged {
			return thunderdome.ErrFeedbackPostNotFound
		}
		if linked {
			return thunderdome.ErrFeedbackPostLinked
		}

		with, err := s.withTemplateCustomFields(ctx, tx, projectID, input)
		if err != nil {
			return err
		}
		itemID, err = s.createItem(ctx, tx, projectID, userID, with)
		if err != nil {
			return err
		}
		if input.StatusID != "" {
			if err := s.checkBoardLimits(ctx, tx, projectID, itemID, ""); err != nil {
				return err
			}
		}
		if err := createTemplateChecklist(ctx, tx, projectID, itemID, input.TemplateID); err != nil {
			return err
		}
		if err := createTemplateAcceptance(ctx, tx, projectID, itemID, input.TemplateID); err != nil {
			return err
		}
		if err := s.createTemplateSubItems(ctx, tx, projectID, userID, itemID, input.TemplateID); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.feedback_post SET item_id = $3, updated_at = NOW()
			WHERE project_id = $1 AND id = $2`, projectID, postID, itemID); err != nil {
			return fmt.Errorf("link feedback post error: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return itemID, nil
}
