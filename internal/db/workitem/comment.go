package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"strings"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var textOnly = bluemonday.StrictPolicy()

// commentContent sanitizes a comment, which must say or show something
func (s *Service) commentContent(content string) (string, error) {
	sanitized := s.sanitize(content)
	if !strings.Contains(sanitized, "<img ") &&
		strings.TrimSpace(html.UnescapeString(textOnly.Sanitize(sanitized))) == "" {
		return "", thunderdome.ErrCommentEmpty
	}

	return sanitized, nil
}

const commentColumns = `c.id, c.item_id, c.parent_id, c.content, c.deleted_at IS NOT NULL,
	c.updated_at > c.created_at, c.created_at, u.id, COALESCE(u.name, ''), COALESCE(u.email, ''),
	COALESCE(u.avatar, ''), COALESCE(u.picture, ''), c.imported_author`

const commentTables = `FROM thunderdome.project_item_comment c
	LEFT JOIN thunderdome.users u ON u.id = c.user_id`

func scanComment(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemComment, error) {
	c := &thunderdome.ItemComment{
		Replies: make([]*thunderdome.ItemComment, 0), Reactions: make([]*thunderdome.ItemCommentReaction, 0),
	}
	var authorID sql.NullString
	var author thunderdome.ItemAssignee
	var email string
	if err := row.Scan(&c.ID, &c.ItemID, &c.ParentID, &c.Content, &c.IsDeleted, &c.IsEdited, &c.CreatedAt,
		&authorID, &author.Name, &email, &author.Avatar, &author.PictureURL, &c.ImportedAuthor); err != nil {
		return nil, err
	}
	if authorID.Valid {
		author.ID = authorID.String
		author.GravatarHash = db.CreateGravatarHash(email)
		c.Author = &author
	}
	// deleting sets updated_at too
	c.IsEdited = c.IsEdited && !c.IsDeleted

	return c, nil
}

// ensureItem fails when the project has no such item
func ensureItem(ctx context.Context, q querier, projectID string, itemID string) error {
	var id string
	err := q.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.project_item WHERE project_id = $1 AND id = $2`, projectID, itemID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemNotFound
	}
	if err != nil {
		return fmt.Errorf("find item error: %w", err)
	}

	return nil
}

// ListItemComments gets an item's comments, oldest first, each with its replies
func (s *Service) ListItemComments(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.ItemComment, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	// top level comments come first, so that every reply finds its own
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+commentColumns+` `+commentTables+`
		WHERE c.item_id = $1 ORDER BY c.parent_id IS NOT NULL, c.created_at, c.id`,
		itemID,
	)
	if err != nil {
		return nil, fmt.Errorf("list item comments error: %w", err)
	}
	defer rows.Close()

	comments := make([]*thunderdome.ItemComment, 0)
	byID := make(map[string]*thunderdome.ItemComment)
	all := make(map[string]*thunderdome.ItemComment)
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, fmt.Errorf("scan item comment error: %w", err)
		}
		all[c.ID] = c
		if c.ParentID == nil {
			comments = append(comments, c)
			byID[c.ID] = c
		} else if parent := byID[*c.ParentID]; parent != nil {
			parent.Replies = append(parent.Replies, c)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item comments error: %w", err)
	}
	// the rows are read before the next query, as a connection holds one at a time
	rows.Close()

	if err := s.attachReactions(ctx, `c.item_id = $1`, itemID, all); err != nil {
		return nil, err
	}

	return comments, nil
}

// attachReactions puts the reactions of the comments a condition selects on those of them in comments
func (s *Service) attachReactions(ctx context.Context, condition string, arg string,
	comments map[string]*thunderdome.ItemComment,
) error {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT r.id, r.comment_id, r.user_id, COALESCE(u.name, ''), r.reaction
		FROM thunderdome.project_item_comment_reaction r
		JOIN thunderdome.project_item_comment c ON c.id = r.comment_id
		JOIN thunderdome.users u ON u.id = r.user_id
		WHERE `+condition+` ORDER BY r.created_at, r.id`, arg)
	if err != nil {
		return fmt.Errorf("list item comment reactions error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var commentID string
		var reaction thunderdome.ItemCommentReaction
		if err := rows.Scan(&reaction.ID, &commentID, &reaction.UserID, &reaction.UserName,
			&reaction.Reaction); err != nil {
			return fmt.Errorf("scan item comment reaction error: %w", err)
		}
		if c := comments[commentID]; c != nil {
			c.Reactions = append(c.Reactions, &reaction)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list item comment reactions error: %w", err)
	}

	return nil
}

func (s *Service) getComment(ctx context.Context, commentID string) (*thunderdome.ItemComment, error) {
	c, err := scanComment(s.DB.QueryRowContext(ctx,
		`SELECT `+commentColumns+` `+commentTables+` WHERE c.id = $1`, commentID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrCommentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item comment error: %w", err)
	}
	if err := s.attachReactions(ctx, `c.id = $1`, commentID,
		map[string]*thunderdome.ItemComment{c.ID: c}); err != nil {
		return nil, err
	}

	return c, nil
}

// CreateItemComment adds a comment to an item, or a reply when the parent is given
func (s *Service) CreateItemComment(ctx context.Context, projectID string, itemID string, userID string,
	parentID string, content string,
) (*thunderdome.ItemComment, error) {
	content, err := s.commentContent(content)
	if err != nil {
		return nil, err
	}

	var id string
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if parentID != "" {
			var found string
			err := tx.QueryRowContext(ctx,
				`SELECT id FROM thunderdome.project_item_comment
				WHERE id = $1 AND item_id = $2 AND parent_id IS NULL`,
				parentID, itemID,
			).Scan(&found)
			if errors.Is(err, sql.ErrNoRows) {
				return thunderdome.ErrCommentReplyInvalid
			}
			if err != nil {
				return fmt.Errorf("find comment to reply to error: %w", err)
			}
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_comment (item_id, parent_id, user_id, content)
			VALUES ($1, NULLIF($2, '')::uuid, $3, $4) RETURNING id`,
			itemID, parentID, userID, content,
		).Scan(&id); err != nil {
			return fmt.Errorf("create item comment error: %w", err)
		}

		if err := tellOfComment(ctx, tx, itemID, userID, id, content, "", true); err != nil {
			return err
		}

		return queueItemWebhook(ctx, tx, itemID, userID, exactly(thunderdome.WebhookEventItemCommented), nil,
			map[string]any{"comment": map[string]any{"id": id, "content": content}})
	})
	if err != nil {
		return nil, err
	}

	return s.getComment(ctx, id)
}

// storedComment is what deciding on a change to a comment needs
type storedComment struct {
	userID   sql.NullString
	parentID sql.NullString
}

// findComment gets a comment that can still be changed, reached through its item and project
func findComment(ctx context.Context, tx *sql.Tx, projectID string, itemID string, commentID string,
) (storedComment, error) {
	var c storedComment
	err := tx.QueryRowContext(ctx,
		`SELECT c.user_id, c.parent_id FROM thunderdome.project_item_comment c
		JOIN thunderdome.project_item i ON i.id = c.item_id
		WHERE i.project_id = $1 AND c.item_id = $2 AND c.id = $3 AND c.deleted_at IS NULL`,
		projectID, itemID, commentID,
	).Scan(&c.userID, &c.parentID)
	if errors.Is(err, sql.ErrNoRows) {
		return c, thunderdome.ErrCommentNotFound
	}
	if err != nil {
		return c, fmt.Errorf("find item comment error: %w", err)
	}

	return c, nil
}

// UpdateItemComment changes what a comment says, only its author may
func (s *Service) UpdateItemComment(ctx context.Context, projectID string, itemID string, commentID string,
	userID string, content string,
) (*thunderdome.ItemComment, error) {
	content, err := s.commentContent(content)
	if err != nil {
		return nil, err
	}

	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		stored, err := findComment(ctx, tx, projectID, itemID, commentID)
		if err != nil {
			return err
		}
		if stored.userID.String != userID {
			return thunderdome.ErrCommentForbidden
		}

		var oldContent string
		if err := tx.QueryRowContext(ctx,
			`SELECT content FROM thunderdome.project_item_comment WHERE id = $1`, commentID,
		).Scan(&oldContent); err != nil {
			return fmt.Errorf("read item comment error: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_comment SET content = $2, updated_at = clock_timestamp() WHERE id = $1`,
			commentID, content,
		); err != nil {
			return fmt.Errorf("update item comment error: %w", err)
		}

		return tellOfComment(ctx, tx, itemID, userID, commentID, content, oldContent, false)
	})
	if err != nil {
		return nil, err
	}
	s.pruneAfterChange(ctx, projectID)

	return s.getComment(ctx, commentID)
}

// DeleteItemComment removes a comment, only its author and project admins may. One with replies is emptied instead,
// so that they stay, and goes with its last reply.
func (s *Service) DeleteItemComment(ctx context.Context, projectID string, itemID string, commentID string,
	userID string, isAdmin bool,
) error {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		stored, err := findComment(ctx, tx, projectID, itemID, commentID)
		if err != nil {
			return err
		}
		if !isAdmin && stored.userID.String != userID {
			return thunderdome.ErrCommentForbidden
		}

		emptied, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_comment
			SET content = '', user_id = NULL, deleted_at = NOW(), updated_at = NOW()
			WHERE id = $1 AND EXISTS (SELECT 1 FROM thunderdome.project_item_comment WHERE parent_id = $1)`,
			commentID,
		)
		if err != nil {
			return fmt.Errorf("empty item comment error: %w", err)
		}
		if count, err := emptied.RowsAffected(); err != nil || count > 0 {
			if err != nil {
				return err
			}
			// what is left of it can't be reacted to
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.project_item_comment_reaction WHERE comment_id = $1`, commentID,
			); err != nil {
				return fmt.Errorf("delete item comment reactions error: %w", err)
			}

			return nil
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_comment WHERE id = $1`, commentID,
		); err != nil {
			return fmt.Errorf("delete item comment error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_comment p
			WHERE p.id = $1 AND p.deleted_at IS NOT NULL
				AND NOT EXISTS (SELECT 1 FROM thunderdome.project_item_comment WHERE parent_id = p.id)`,
			stored.parentID,
		); err != nil {
			return fmt.Errorf("delete emptied item comment error: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}
	s.pruneAfterChange(ctx, projectID)

	return nil
}

// ReactToItemComment adds the person's reaction to a comment of an item that isn't archived, ignoring one they
// already made. It tells nobody and doesn't make them a watcher.
func (s *Service) ReactToItemComment(ctx context.Context, projectID string, itemID string, commentID string,
	userID string, reaction string,
) error {
	reaction = strings.TrimSpace(reaction)
	if reaction == "" || utf8.RuneCountInString(reaction) > thunderdome.CommentReactionMaxLength {
		return thunderdome.ErrCommentReactionInvalid
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if _, err := findComment(ctx, tx, projectID, itemID, commentID); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_comment_reaction (comment_id, user_id, reaction)
			VALUES ($1, $2, $3) ON CONFLICT (comment_id, user_id, reaction) DO NOTHING`,
			commentID, userID, reaction,
		); err != nil {
			return fmt.Errorf("add item comment reaction error: %w", err)
		}

		return nil
	})
}

// RemoveItemCommentReaction takes back the person's own reaction to a comment of an item that isn't archived
func (s *Service) RemoveItemCommentReaction(ctx context.Context, projectID string, itemID string, commentID string,
	userID string, reactionID string,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		result, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_comment_reaction r USING thunderdome.project_item_comment c
			WHERE r.id = $4 AND r.user_id = $3 AND r.comment_id = c.id AND c.id = $2 AND c.item_id = $1`,
			itemID, commentID, userID, reactionID,
		)
		if err != nil {
			return fmt.Errorf("remove item comment reaction error: %w", err)
		}
		count, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("remove item comment reaction error: %w", err)
		}
		if count == 0 {
			return thunderdome.ErrCommentReactionNotFound
		}

		return nil
	})
}
