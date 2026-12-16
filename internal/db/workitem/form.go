package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SubmitItemForm makes a work item from what a person filled in on an intake form. The person is its reporter, and the
// item takes the first status the project offers. They may send only so many forms to a project in an hour.
func (s *Service) SubmitItemForm(ctx context.Context, projectID string, templateID string, userID string,
	submission thunderdome.ItemFormSubmission,
) (*thunderdome.Item, error) {
	var itemID string

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		template, err := scanTemplate(tx.QueryRowContext(ctx,
			`SELECT `+templateColumns+` FROM thunderdome.project_item_template
			WHERE project_id = $1 AND id = $2 AND is_form`, projectID, templateID))
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrItemTemplateNotFound
		}
		if err != nil {
			return fmt.Errorf("get item form error: %w", err)
		}

		// a form whose type was deleted has no type left to make items of
		input, err := template.ItemInput(submission)
		if err != nil {
			return err
		}
		if input.TypeID == "" {
			return thunderdome.ErrItemTemplateInvalid
		}

		// the project lock keeps simultaneous forms from passing the limit together
		var sent int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_form_submission
			WHERE project_id = $1 AND user_id = $2 AND created_at > CURRENT_TIMESTAMP - INTERVAL '1 hour'`,
			projectID, userID,
		).Scan(&sent); err != nil {
			return fmt.Errorf("count item form submissions error: %w", err)
		}
		if sent >= thunderdome.ItemFormSubmissionsPerHour {
			return thunderdome.ErrItemFormRateLimited
		}
		// what is older than a day no longer counts, so it is let go
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_form_submission
			WHERE project_id = $1 AND created_at < CURRENT_TIMESTAMP - INTERVAL '1 day'`, projectID,
		); err != nil {
			return fmt.Errorf("prune item form submissions error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_form_submission (project_id, user_id) VALUES ($1, $2)`,
			projectID, userID,
		); err != nil {
			return fmt.Errorf("record item form submission error: %w", err)
		}

		input, err = s.withTemplateCustomFields(ctx, tx, projectID, input)
		if err != nil {
			return err
		}
		itemID, err = s.createItem(ctx, tx, projectID, userID, input)
		if err != nil {
			return err
		}

		if err := createTemplateChecklist(ctx, tx, projectID, itemID, templateID); err != nil {
			return err
		}
		if err := createTemplateAcceptance(ctx, tx, projectID, itemID, templateID); err != nil {
			return err
		}

		return s.createTemplateSubItems(ctx, tx, projectID, userID, itemID, templateID)
	})
	if err != nil {
		return nil, err
	}

	return s.GetItem(ctx, projectID, itemID)
}
