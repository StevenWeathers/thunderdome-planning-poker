package migrations

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"
)

func init() {
	// the plain text isn't kept, so there is nothing to restore on the way down
	goose.AddMigrationContext(upStoryboardCommentsToHTML, nil)
}

// upStoryboardCommentsToHTML turns the plain text storyboard story comments into HTML, now that they are written in
// the rich text editor
func upStoryboardCommentsToHTML(ctx context.Context, tx *sql.Tx) error {
	const table = "storyboard_story_comment"
	lastID := "00000000-0000-0000-0000-000000000000"
	for {
		batch, err := getStoryboardCommentBatch(ctx, tx, lastID)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		for _, r := range batch {
			lastID = r.id
			if _, err := tx.ExecContext(ctx,
				fmt.Sprintf(`UPDATE thunderdome.%s SET comment = $2 WHERE id = $1;`, table),
				r.id, retroCommentHTML(r.comment),
			); err != nil {
				return fmt.Errorf("convert %s %s: %w", table, r.id, err)
			}
		}
	}
}

// getStoryboardCommentBatch reads the whole batch before returning,
// as the transaction's connection can't run updates while rows are open
func getStoryboardCommentBatch(ctx context.Context, tx *sql.Tx, afterID string) ([]retroCommentRow, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, COALESCE(comment, '') FROM thunderdome.storyboard_story_comment WHERE id > $1 ORDER BY id LIMIT $2;`,
		afterID, retroCommentBatchSize)
	if err != nil {
		return nil, fmt.Errorf("get storyboard_story_comment to convert: %w", err)
	}
	defer rows.Close()

	var batch []retroCommentRow
	for rows.Next() {
		var r retroCommentRow
		if err := rows.Scan(&r.id, &r.comment); err != nil {
			return nil, fmt.Errorf("scan storyboard_story_comment: %w", err)
		}
		batch = append(batch, r)
	}

	return batch, rows.Err()
}
