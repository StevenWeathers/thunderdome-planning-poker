package migrations

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"
)

func init() {
	// the plain text isn't kept, so there is nothing to restore on the way down
	goose.AddMigrationContext(upCheckinCommentsToHTML, nil)
}

// upCheckinCommentsToHTML turns the plain text team check-in comments into HTML, now that they are written in
// the rich text editor
func upCheckinCommentsToHTML(ctx context.Context, tx *sql.Tx) error {
	const table = "team_checkin_comment"
	lastID := "00000000-0000-0000-0000-000000000000"
	for {
		batch, err := getCheckinCommentBatch(ctx, tx, lastID)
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

// getCheckinCommentBatch reads the whole batch before returning,
// as the transaction's connection can't run updates while rows are open
func getCheckinCommentBatch(ctx context.Context, tx *sql.Tx, afterID string) ([]retroCommentRow, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, COALESCE(comment, '') FROM thunderdome.team_checkin_comment WHERE id > $1 ORDER BY id LIMIT $2;`,
		afterID, retroCommentBatchSize)
	if err != nil {
		return nil, fmt.Errorf("get team_checkin_comment to convert: %w", err)
	}
	defer rows.Close()

	var batch []retroCommentRow
	for rows.Next() {
		var r retroCommentRow
		if err := rows.Scan(&r.id, &r.comment); err != nil {
			return nil, fmt.Errorf("scan team_checkin_comment: %w", err)
		}
		batch = append(batch, r)
	}

	return batch, rows.Err()
}
