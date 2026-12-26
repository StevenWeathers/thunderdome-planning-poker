package sketchboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/comment"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// comments is the thread of a board's comments, the board being its scope. Only the writer of a comment edits it; who
// may delete one is decided by DeleteSketchboardComment.
func (s *Service) comments() *comment.Thread {
	return comment.New(s.DB, nil, s.Logger, comment.Surface{
		Comments:  "thunderdome.sketchboard_comment",
		Reactions: "thunderdome.sketchboard_comment_reaction",
		On:        "sketchboard_id",
		Targets:   "thunderdome.sketchboard",
		Extra:     []string{"target_id", "target_type", "target_text"},
		InScope:   "t.id = {scope}",
		Mentioned: thunderdome.NotificationTypeSketchboardCommentMentioned,
		Replied:   thunderdome.NotificationTypeSketchboardCommentReply,
		Notice: func(_ context.Context, boardID string, _ string) (notification.Notice, error) {
			return notification.Notice{ReferenceID: boardID}, nil
		},
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrCommentEmpty,
			comment.ErrParentInvalid:    thunderdome.ErrCommentReplyInvalid,
			comment.ErrTargetNotFound:   thunderdome.ErrSketchboardNotFound,
			comment.ErrNotFound:         thunderdome.ErrCommentNotFound,
			comment.ErrNotModerator:     thunderdome.ErrCommentForbidden,
			comment.ErrReactionNotFound: thunderdome.ErrCommentReactionNotFound,
		},
	})
}

// owned confirms the board is the owner's
func (s *Service) owned(ctx context.Context, scope thunderdome.SketchboardScope, id string) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.sketchboard WHERE `+column+` = $1 AND id = $2)`, ownerID, id,
	).Scan(&found); err != nil {
		return fmt.Errorf("get sketchboard error: %w", err)
	}
	if !found {
		return thunderdome.ErrSketchboardNotFound
	}

	return nil
}

// ListSketchboardComments gets the comments of a board, replies among them, oldest first
func (s *Service) ListSketchboardComments(ctx context.Context, scope thunderdome.SketchboardScope, id string,
) ([]*thunderdome.SketchboardComment, error) {
	if err := s.owned(ctx, scope, id); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.id, c.user_id, COALESCE(u.name, ''), COALESCE(u.email, ''), COALESCE(u.avatar, ''),
			COALESCE(u.picture, ''), c.comment, c.created_date, c.updated_date, c.parent_id,
			c.target_id, c.target_type, c.target_text, c.resolved_at, COALESCE(ru.name, '')
		FROM thunderdome.sketchboard_comment c
		LEFT JOIN thunderdome.users u ON u.id = c.user_id
		LEFT JOIN thunderdome.users ru ON ru.id = c.resolved_by
		WHERE c.sketchboard_id = $1 ORDER BY c.created_date, c.id`, id)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard comments error: %w", err)
	}
	defer rows.Close()

	comments := make([]*thunderdome.SketchboardComment, 0)
	byID := make(map[string]*thunderdome.SketchboardComment)
	for rows.Next() {
		c := &thunderdome.SketchboardComment{Reactions: make([]*thunderdome.SketchboardCommentReaction, 0)}
		var email string
		if err := rows.Scan(&c.ID, &c.UserID, &c.UserName, &email, &c.Avatar, &c.PictureURL, &c.Comment,
			&c.CreatedDate, &c.UpdatedDate, &c.ParentID, &c.TargetID, &c.TargetType, &c.TargetText, &c.ResolvedAt,
			&c.ResolvedByName); err != nil {
			return nil, fmt.Errorf("scan sketchboard comment error: %w", err)
		}
		c.GravatarHash = db.CreateGravatarHash(email)
		comments = append(comments, c)
		byID[c.ID] = c
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard comments error: %w", err)
	}
	rows.Close()

	reactions, err := s.DB.QueryContext(ctx,
		`SELECT r.id, r.comment_id, r.user_id, r.reaction FROM thunderdome.sketchboard_comment_reaction r
		JOIN thunderdome.sketchboard_comment c ON c.id = r.comment_id
		WHERE c.sketchboard_id = $1 ORDER BY r.created_date, r.id`, id)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard comment reactions error: %w", err)
	}
	defer reactions.Close()

	for reactions.Next() {
		r := &thunderdome.SketchboardCommentReaction{}
		var commentID string
		if err := reactions.Scan(&r.ID, &commentID, &r.UserID, &r.Reaction); err != nil {
			return nil, fmt.Errorf("scan sketchboard comment reaction error: %w", err)
		}
		if c, ok := byID[commentID]; ok {
			c.Reactions = append(c.Reactions, r)
		}
	}
	if err := reactions.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard comment reactions error: %w", err)
	}

	return comments, nil
}

// commentTarget says what an element of a board is, by its type and the first line of its text
func (s *Service) commentTarget(ctx context.Context, id string, elementID string) (string, string, error) {
	var data []byte
	err := s.DB.QueryRowContext(ctx,
		`SELECT data FROM thunderdome.sketchboard_element WHERE sketchboard_id = $1 AND id = $2`, id, elementID,
	).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", thunderdome.ErrSketchboardInvalid
	}
	if err != nil {
		return "", "", fmt.Errorf("get sketchboard element error: %w", err)
	}
	var element thunderdome.SketchElement
	if err := json.Unmarshal(data, &element); err != nil {
		return "", "", fmt.Errorf("decode sketchboard element error: %w", err)
	}
	line, _, _ := strings.Cut(strings.TrimSpace(element.Text), "\n")
	if runes := []rune(line); len(runes) > thunderdome.SketchboardNameMaxLength {
		line = string(runes[:thunderdome.SketchboardNameMaxLength])
	}

	return element.Type, strings.TrimSpace(line), nil
}

// AddSketchboardComment comments on a board, or on the element targetID names, or replies to the comment parentID
// names, which the reply is then about too. Those mentioned, replied to and watching are told.
func (s *Service) AddSketchboardComment(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, html string, parentID string, targetID string,
) error {
	if err := s.owned(ctx, scope, id); err != nil {
		return err
	}
	var kind, text string
	if parentID != "" {
		targetID = ""
	} else if targetID != "" {
		var err error
		if kind, text, err = s.commentTarget(ctx, id, targetID); err != nil {
			return err
		}
	}

	if err := s.comments().Add(ctx, id, id, userID, html, parentID, targetID, kind, text); err != nil {
		return err
	}

	// those mentioned or replied to have been told already
	told := notification.Mentioned(html, thunderdome.CommentMaxMentions)
	if parentID != "" {
		var author string
		if err := s.DB.QueryRowContext(ctx,
			`SELECT user_id FROM thunderdome.sketchboard_comment WHERE sketchboard_id = $1 AND id = $2`, id, parentID,
		).Scan(&author); err != nil {
			s.Logger.Ctx(ctx).Error("find replied to comment error", zap.Error(err), zap.String("sketchboard_id", id))
		}
		told = append(told, strings.ToLower(author))
	}
	s.tellWatchers(ctx, thunderdome.NotificationTypeSketchboardCommented, id, userID, nil, told)

	return nil
}

// UpdateSketchboardComment changes what a comment says, only its writer may
func (s *Service) UpdateSketchboardComment(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, commentID string, html string,
) error {
	if err := s.owned(ctx, scope, id); err != nil {
		return err
	}

	return s.comments().Edit(ctx, id, userID, commentID, html)
}

// DeleteSketchboardComment removes a comment and its replies, for its writer or an admin of the owner
func (s *Service) DeleteSketchboardComment(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, commentID string, isAdmin bool,
) error {
	if err := s.owned(ctx, scope, id); err != nil {
		return err
	}
	if _, err := uuid.Parse(commentID); err != nil {
		return thunderdome.ErrCommentNotFound
	}

	var writer string
	err := s.DB.QueryRowContext(ctx,
		`SELECT user_id FROM thunderdome.sketchboard_comment WHERE sketchboard_id = $1 AND id = $2`, id, commentID,
	).Scan(&writer)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrCommentNotFound
	}
	if err != nil {
		return fmt.Errorf("find sketchboard comment error: %w", err)
	}
	if !isAdmin && writer != userID {
		return thunderdome.ErrCommentForbidden
	}

	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_comment WHERE sketchboard_id = $1 AND id = $2`, id, commentID,
	); err != nil {
		return fmt.Errorf("delete sketchboard comment error: %w", err)
	}

	return nil
}

// ResolveSketchboardComment marks the thread a comment starts as done by the user, or open again
func (s *Service) ResolveSketchboardComment(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, commentID string, resolved bool,
) error {
	if err := s.owned(ctx, scope, id); err != nil {
		return err
	}
	if _, err := uuid.Parse(commentID); err != nil {
		return thunderdome.ErrCommentNotFound
	}

	// resolving what is resolved already leaves who did it first
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard_comment SET
			resolved_at = CASE WHEN $3::boolean THEN COALESCE(resolved_at, NOW()) END,
			resolved_by = CASE WHEN $3::boolean THEN COALESCE(resolved_by, $4::uuid) END
		WHERE sketchboard_id = $1 AND id = $2 AND parent_id IS NULL`, id, commentID, resolved, userID)

	return one(result, err, thunderdome.ErrCommentNotFound)
}

// AddSketchboardCommentReaction adds the user's reaction to a comment, ignoring one they already made
func (s *Service) AddSketchboardCommentReaction(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, commentID string, reaction string,
) error {
	if err := s.owned(ctx, scope, id); err != nil {
		return err
	}
	reaction = strings.TrimSpace(reaction)
	if reaction == "" || utf8.RuneCountInString(reaction) > thunderdome.CommentReactionMaxLength {
		return thunderdome.ErrCommentReactionInvalid
	}

	return s.comments().React(ctx, id, userID, commentID, reaction)
}

// RemoveSketchboardCommentReaction takes back the user's own reaction
func (s *Service) RemoveSketchboardCommentReaction(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, reactionID string,
) error {
	if err := s.owned(ctx, scope, id); err != nil {
		return err
	}

	return s.comments().Unreact(ctx, id, userID, reactionID)
}

// IsSketchboardWatched gets whether the user is told of what is new on a board
func (s *Service) IsSketchboardWatched(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string,
) (bool, error) {
	if err := s.owned(ctx, scope, id); err != nil {
		return false, err
	}
	var watching bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.sketchboard_watcher WHERE sketchboard_id = $1 AND user_id = $2)`,
		id, userID,
	).Scan(&watching); err != nil {
		return false, fmt.Errorf("get sketchboard watch error: %w", err)
	}

	return watching, nil
}

// SetSketchboardWatch starts or stops telling the user of what is new on a board
func (s *Service) SetSketchboardWatch(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, watching bool,
) error {
	if err := s.owned(ctx, scope, id); err != nil {
		return err
	}
	query := `DELETE FROM thunderdome.sketchboard_watcher WHERE sketchboard_id = $1 AND user_id = $2`
	if watching {
		query = `INSERT INTO thunderdome.sketchboard_watcher (sketchboard_id, user_id) VALUES ($1, $2)
			ON CONFLICT (sketchboard_id, user_id) DO NOTHING`
	}
	if _, err := s.DB.ExecContext(ctx, query, id, userID); err != nil {
		return fmt.Errorf("set sketchboard watch error: %w", err)
	}

	return nil
}

// tellWatchers tells those watching a board of something new on it, never the one who did it nor those in told. It is
// saved by then, so a failure is logged rather than returned.
func (s *Service) tellWatchers(ctx context.Context, kind string, id string, actorID string, data map[string]string,
	told []string,
) {
	ctx = context.WithoutCancel(ctx)
	err := func() error {
		var ids []string
		rows, err := s.DB.QueryContext(ctx,
			`SELECT user_id FROM thunderdome.sketchboard_watcher WHERE sketchboard_id = $1`, id)
		if err != nil {
			return fmt.Errorf("list sketchboard watchers error: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var watcher string
			if err := rows.Scan(&watcher); err != nil {
				return fmt.Errorf("scan sketchboard watcher error: %w", err)
			}
			ids = append(ids, watcher)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("list sketchboard watchers error: %w", err)
		}

		return notification.Notify(ctx, s.DB, notification.Notice{
			Type: kind, ReferenceID: id, ActorID: actorID, Data: data,
		}, notification.Without(ids, told))
	}()
	if err != nil {
		s.Logger.Ctx(ctx).Error("notify sketchboard watchers error", zap.Error(err), zap.String("sketchboard_id", id))
	}
}
