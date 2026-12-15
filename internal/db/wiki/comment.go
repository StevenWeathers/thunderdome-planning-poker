package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/comment"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// comments is the thread of the comments on a wiki's pages, the wiki being the scope. Who may write there is decided
// before it is reached, as for the pages, and a moderator may edit and delete anyone's.
func (s *Service) comments(moderator bool) *comment.Thread {
	moderates := ""
	if moderator {
		moderates = "TRUE"
	}

	return comment.New(s.DB, nil, s.Logger, comment.Surface{
		Comments:  "thunderdome.wiki_page_comment",
		Reactions: "thunderdome.wiki_page_comment_reaction",
		On:        "page_id",
		Targets:   "thunderdome.wiki_page",
		Extra:     []string{"anchor_quote", "anchor_prefix", "anchor_suffix"},
		InScope:   "t.wiki_id = {scope} AND t.deleted_at IS NULL",
		Moderates: moderates,
		Mentioned: thunderdome.NotificationTypeWikiCommentMentioned,
		Replied:   thunderdome.NotificationTypeWikiCommentReply,
		Notice: func(ctx context.Context, _ string, pageID string) (notification.Notice, error) {
			return s.pageNotice(ctx, pageID)
		},
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrWikiCommentInvalid,
			comment.ErrParentInvalid:    thunderdome.ErrWikiCommentParentInvalid,
			comment.ErrTargetNotFound:   thunderdome.ErrWikiPageNotFound,
			comment.ErrNotFound:         thunderdome.ErrWikiCommentNotFound,
			comment.ErrNotModerator:     thunderdome.ErrWikiCommentForbidden,
			comment.ErrReactionNotFound: thunderdome.ErrWikiCommentNotFound,
		},
	})
}

// ListComments gets the comments on one of the wiki's pages, oldest first
func (s *Service) ListComments(ctx context.Context, wikiID string, pageID string) ([]*thunderdome.WikiComment, error) {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return nil, err
	}
	var id string
	err := s.DB.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find wiki page error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.id, c.user_id, COALESCE(u.name, ''), COALESCE(u.email, ''), COALESCE(u.avatar, ''),
			COALESCE(u.picture, ''), c.comment, c.created_date, c.updated_date, c.parent_id,
			c.anchor_quote, COALESCE(c.anchor_prefix, ''), COALESCE(c.anchor_suffix, ''),
			c.resolved_at, COALESCE(ru.name, '')
		FROM thunderdome.wiki_page_comment c
		JOIN thunderdome.users u ON u.id = c.user_id
		LEFT JOIN thunderdome.users ru ON ru.id = c.resolved_by
		WHERE c.page_id = $1 ORDER BY c.created_date, c.id`, pageID)
	if err != nil {
		return nil, fmt.Errorf("list wiki comments error: %w", err)
	}
	defer rows.Close()

	comments := make([]*thunderdome.WikiComment, 0)
	byID := make(map[string]*thunderdome.WikiComment)
	for rows.Next() {
		c := &thunderdome.WikiComment{Reactions: make([]*thunderdome.WikiCommentReaction, 0)}
		var email, prefix, suffix string
		var quote sql.NullString
		if err := rows.Scan(&c.ID, &c.UserID, &c.UserName, &email, &c.Avatar, &c.PictureURL, &c.Comment,
			&c.CreatedDate, &c.UpdatedDate, &c.ParentID, &quote, &prefix, &suffix, &c.ResolvedAt,
			&c.ResolvedByName); err != nil {
			return nil, fmt.Errorf("scan wiki comment error: %w", err)
		}
		if quote.Valid && quote.String != "" {
			c.Anchor = &thunderdome.WikiCommentAnchor{Quote: quote.String, Prefix: prefix, Suffix: suffix}
		}
		c.GravatarHash = db.CreateGravatarHash(email)
		comments = append(comments, c)
		byID[c.ID] = c
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki comments error: %w", err)
	}

	reactions, err := s.DB.QueryContext(ctx,
		`SELECT r.id, r.comment_id, r.user_id, r.reaction FROM thunderdome.wiki_page_comment_reaction r
		JOIN thunderdome.wiki_page_comment c ON c.id = r.comment_id
		WHERE c.page_id = $1 ORDER BY r.created_date, r.id`, pageID)
	if err != nil {
		return nil, fmt.Errorf("list wiki comment reactions error: %w", err)
	}
	defer reactions.Close()

	for reactions.Next() {
		r := &thunderdome.WikiCommentReaction{}
		var commentID string
		if err := reactions.Scan(&r.ID, &commentID, &r.UserID, &r.Reaction); err != nil {
			return nil, fmt.Errorf("scan wiki comment reaction error: %w", err)
		}
		// one added since the comments were read has no comment to go on
		if c, ok := byID[commentID]; ok {
			c.Reactions = append(c.Reactions, r)
		}
	}
	if err := reactions.Err(); err != nil {
		return nil, fmt.Errorf("list wiki comment reactions error: %w", err)
	}

	return comments, nil
}

// AddComment comments on one of the wiki's pages, as a reply when it names the comment it is to
func (s *Service) AddComment(ctx context.Context, wikiID string, pageID string, userID string, html string,
	parentID string,
) error {
	return s.AddAnchoredComment(ctx, wikiID, pageID, userID, html, parentID, nil)
}

// AddAnchoredComment is AddComment about the text of the page that the anchor quotes, which a reply has no use for as it
// is part of its thread
func (s *Service) AddAnchoredComment(ctx context.Context, wikiID string, pageID string, userID string, html string,
	parentID string, anchor *thunderdome.WikiCommentAnchor,
) error {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return err
	}
	anchor, err := anchor.Normalize()
	if err != nil || (anchor != nil && parentID != "") {
		return thunderdome.ErrWikiCommentInvalid
	}
	var extra []any
	if anchor != nil {
		extra = []any{anchor.Quote, anchor.Prefix, anchor.Suffix}
	}
	if err := s.comments(false).Add(ctx, wikiID, pageID, userID, html, parentID, extra...); err != nil {
		return err
	}
	mentioned := notification.Mentioned(html, thunderdome.CommentMaxMentions)
	s.autoWatch(ctx, pageID, append([]string{userID}, mentioned...))
	// those mentioned were told of that already
	s.tellWatchers(ctx, thunderdome.NotificationTypeWikiPageCommented, pageID, userID, false, mentioned)

	return nil
}

// EditComment changes a comment for its writer or a moderator
func (s *Service) EditComment(ctx context.Context, wikiID string, userID string, commentID string, html string,
	moderator bool,
) error {
	if err := s.requireComment(ctx, wikiID, commentID, false); err != nil {
		return err
	}

	return s.comments(moderator).Edit(ctx, wikiID, userID, commentID, html)
}

// DeleteComment removes a comment, and its replies, for its writer or a moderator
func (s *Service) DeleteComment(ctx context.Context, wikiID string, userID string, commentID string,
	moderator bool,
) error {
	if err := s.requireComment(ctx, wikiID, commentID, false); err != nil {
		return err
	}

	return s.comments(moderator).Delete(ctx, wikiID, userID, commentID)
}

// AddCommentReaction adds the user's reaction to a comment, ignoring one they already made
func (s *Service) AddCommentReaction(ctx context.Context, wikiID string, userID string, commentID string,
	reaction string,
) error {
	if err := s.requireComment(ctx, wikiID, commentID, false); err != nil {
		return err
	}

	return s.comments(false).React(ctx, wikiID, userID, commentID, reaction)
}

// DeleteCommentReaction removes the user's own reaction
func (s *Service) DeleteCommentReaction(ctx context.Context, wikiID string, userID string, reactionID string) error {
	if err := s.requireComment(ctx, wikiID, reactionID, true); err != nil {
		return err
	}

	return s.comments(false).Unreact(ctx, wikiID, userID, reactionID)
}

// ResolveComment marks the thread a comment starts as done by the user, or open again. Anyone who can write the wiki
// may, as they may all comment there, and a reply isn't a thread.
func (s *Service) ResolveComment(ctx context.Context, wikiID string, userID string, commentID string,
	resolved bool,
) error {
	if _, err := uuid.Parse(commentID); err != nil {
		return thunderdome.ErrWikiCommentNotFound
	}
	if err := s.requireComment(ctx, wikiID, commentID, false); err != nil {
		return err
	}
	var result sql.Result
	var err error
	if resolved {
		result, err = s.DB.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page_comment c SET resolved_at = NOW(), resolved_by = $3
			FROM thunderdome.wiki_page p
			WHERE c.id = $2 AND p.id = c.page_id AND p.wiki_id = $1 AND p.deleted_at IS NULL
				AND c.parent_id IS NULL AND c.resolved_at IS NULL`, wikiID, commentID, userID)
	} else {
		result, err = s.DB.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page_comment c SET resolved_at = NULL, resolved_by = NULL
			FROM thunderdome.wiki_page p
			WHERE c.id = $2 AND p.id = c.page_id AND p.wiki_id = $1 AND p.deleted_at IS NULL
				AND c.parent_id IS NULL AND c.resolved_at IS NOT NULL`, wikiID, commentID)
	}
	if err != nil {
		return fmt.Errorf("resolve wiki comment error: %w", err)
	}
	if rows, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("resolve wiki comment error: %w", err)
	} else if rows == 0 {
		// one already in the state asked for is as good as done, one that isn't there or is a reply isn't
		var found bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page_comment c JOIN thunderdome.wiki_page p ON p.id = c.page_id
				WHERE c.id = $2 AND p.wiki_id = $1 AND p.deleted_at IS NULL AND c.parent_id IS NULL)`,
			wikiID, commentID).Scan(&found); err != nil {
			return fmt.Errorf("find wiki comment error: %w", err)
		}
		if !found {
			return thunderdome.ErrWikiCommentNotFound
		}
	}

	return nil
}

// requireComment is the check that the context's viewer can read the page of a comment, or of the reaction when
// reaction is true, as it is named by the ID. It does nothing when the context has no viewer.
func (s *Service) requireComment(ctx context.Context, wikiID string, id string, reaction bool) error {
	if !accessOf(ctx).on {
		return nil
	}
	if _, err := uuid.Parse(id); err != nil {
		return thunderdome.ErrWikiCommentNotFound
	}
	query := `SELECT c.page_id FROM thunderdome.wiki_page_comment c WHERE c.id = $1`
	if reaction {
		query = `SELECT c.page_id FROM thunderdome.wiki_page_comment_reaction r
			JOIN thunderdome.wiki_page_comment c ON c.id = r.comment_id WHERE r.id = $1`
	}
	var pageID string
	if err := s.DB.QueryRowContext(ctx, query, id).Scan(&pageID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWikiCommentNotFound
		}

		return fmt.Errorf("find wiki comment page error: %w", err)
	}
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		if errors.Is(err, thunderdome.ErrWikiPageNotFound) {
			return thunderdome.ErrWikiCommentNotFound
		}

		return err
	}

	return nil
}
