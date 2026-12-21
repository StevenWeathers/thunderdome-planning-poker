package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem/itemimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// importComments adds the comments of an imported issue to its work item, as they were written: by the user they
// were matched to, or with the name written on them, and when they were written. Nobody is notified and no mention
// is acted on, as nobody did anything that the people of the project need to hear of.
func (s *Service) importComments(ctx context.Context, tx *sql.Tx, itemID string, mapping thunderdome.ImportMapping,
	comments []thunderdome.ImportComment,
) error {
	for _, comment := range comments {
		content, err := s.commentContent(comment.BodyHTML)
		if errors.Is(err, thunderdome.ErrCommentEmpty) {
			continue
		} else if err != nil {
			return err
		}

		userID, name := itemimport.Person(mapping, comment.Author)
		created, updated := itemimport.Times(comment.CreatedAt, comment.UpdatedAt, time.Now())

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_comment
				(item_id, user_id, content, created_at, updated_at, imported_author, external_id)
			VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, NULLIF($7, ''))
			ON CONFLICT (item_id, external_id) WHERE external_id IS NOT NULL DO NOTHING`,
			itemID, userID, content, created, updated, name, comment.ID); err != nil {
			return fmt.Errorf("create imported comment: %w", err)
		}
	}

	return nil
}
