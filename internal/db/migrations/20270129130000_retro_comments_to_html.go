package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"html"
	"strings"

	"github.com/pressly/goose/v3"
)

const retroCommentBatchSize = 500

func init() {
	// the plain text isn't kept, so there is nothing to restore on the way down
	goose.AddMigrationContext(upRetroCommentsToHTML, nil)
}

// retroCommentHTML writes plain text as the paragraphs the rich text editor saves, so that it
// reads the same and is never taken for markup
func retroCommentHTML(text string) string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n"), "\n")
	var out strings.Builder
	for _, line := range lines {
		out.WriteString("<p>")
		out.WriteString(html.EscapeString(line))
		out.WriteString("</p>")
	}

	return out.String()
}

type retroCommentRow struct{ id, comment string }

// upRetroCommentsToHTML turns the plain text retro comments into HTML, now that they are written in the rich text editor
func upRetroCommentsToHTML(ctx context.Context, tx *sql.Tx) error {
	for _, table := range []string{"retro_item_comment", "retro_action_comment"} {
		lastID := "00000000-0000-0000-0000-000000000000"
		for {
			batch, err := getRetroCommentBatch(ctx, tx, table, lastID)
			if err != nil {
				return err
			}
			if len(batch) == 0 {
				break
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

	return nil
}

// getRetroCommentBatch reads the whole batch before returning,
// as the transaction's connection can't run updates while rows are open
func getRetroCommentBatch(ctx context.Context, tx *sql.Tx, table string, afterID string) ([]retroCommentRow, error) {
	rows, err := tx.QueryContext(ctx,
		fmt.Sprintf(`SELECT id, comment FROM thunderdome.%s WHERE id > $1 ORDER BY id LIMIT $2;`, table),
		afterID, retroCommentBatchSize)
	if err != nil {
		return nil, fmt.Errorf("get %s to convert: %w", table, err)
	}
	defer rows.Close()

	var batch []retroCommentRow
	for rows.Next() {
		var r retroCommentRow
		if err := rows.Scan(&r.id, &r.comment); err != nil {
			return nil, fmt.Errorf("scan %s: %w", table, err)
		}
		batch = append(batch, r)
	}

	return batch, rows.Err()
}
