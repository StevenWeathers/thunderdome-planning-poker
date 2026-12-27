package diagram

import (
	"context"
	"database/sql"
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

// comments is the thread of a diagram's comments, the diagram being its scope. Only the writer of a comment edits it;
// who may delete one is decided by DeleteDiagramComment.
func (s *Service) comments() *comment.Thread {
	return comment.New(s.DB, nil, s.Logger, comment.Surface{
		Comments:  "thunderdome.diagram_comment",
		Reactions: "thunderdome.diagram_comment_reaction",
		On:        "diagram_id",
		Targets:   "thunderdome.diagram",
		Extra:     []string{"target_id", "target_type", "target_text"},
		InScope:   "t.id = {scope}",
		Mentioned: thunderdome.NotificationTypeDiagramCommentMentioned,
		Replied:   thunderdome.NotificationTypeDiagramCommentReply,
		Notice: func(_ context.Context, diagramID string, _ string) (notification.Notice, error) {
			return notification.Notice{ReferenceID: diagramID}, nil
		},
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrCommentEmpty,
			comment.ErrParentInvalid:    thunderdome.ErrCommentReplyInvalid,
			comment.ErrTargetNotFound:   thunderdome.ErrDiagramNotFound,
			comment.ErrNotFound:         thunderdome.ErrCommentNotFound,
			comment.ErrNotModerator:     thunderdome.ErrCommentForbidden,
			comment.ErrReactionNotFound: thunderdome.ErrCommentReactionNotFound,
		},
	})
}

// ListDiagramComments gets the comments of an owner's diagram, replies among them, oldest first
func (s *Service) ListDiagramComments(ctx context.Context, scope thunderdome.DiagramScope,
	diagramID string) ([]*thunderdome.DiagramComment, error) {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.id, c.user_id, COALESCE(u.name, ''), COALESCE(u.email, ''), COALESCE(u.avatar, ''),
			COALESCE(u.picture, ''), c.comment, c.created_date, c.updated_date, c.parent_id,
			c.target_id, c.target_type, c.target_text, c.resolved_at, COALESCE(ru.name, '')
		FROM thunderdome.diagram_comment c
		LEFT JOIN thunderdome.users u ON u.id = c.user_id
		LEFT JOIN thunderdome.users ru ON ru.id = c.resolved_by
		WHERE c.diagram_id = $1 ORDER BY c.created_date, c.id`, diagramID)
	if err != nil {
		return nil, fmt.Errorf("list diagram comments error: %w", err)
	}
	defer rows.Close()

	comments := make([]*thunderdome.DiagramComment, 0)
	byID := make(map[string]*thunderdome.DiagramComment)
	for rows.Next() {
		c := &thunderdome.DiagramComment{Reactions: make([]*thunderdome.DiagramCommentReaction, 0)}
		var email string
		if err := rows.Scan(&c.ID, &c.UserID, &c.UserName, &email, &c.Avatar, &c.PictureURL, &c.Comment,
			&c.CreatedDate, &c.UpdatedDate, &c.ParentID, &c.TargetID, &c.TargetType, &c.TargetText, &c.ResolvedAt,
			&c.ResolvedByName); err != nil {
			return nil, fmt.Errorf("scan diagram comment error: %w", err)
		}
		c.GravatarHash = db.CreateGravatarHash(email)
		comments = append(comments, c)
		byID[c.ID] = c
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram comments error: %w", err)
	}
	// the rows are read before the next query, as a connection holds one at a time
	rows.Close()

	reactions, err := s.DB.QueryContext(ctx,
		`SELECT r.id, r.comment_id, r.user_id, r.reaction FROM thunderdome.diagram_comment_reaction r
		JOIN thunderdome.diagram_comment c ON c.id = r.comment_id
		WHERE c.diagram_id = $1 ORDER BY r.created_date, r.id`, diagramID)
	if err != nil {
		return nil, fmt.Errorf("list diagram comment reactions error: %w", err)
	}
	defer reactions.Close()

	for reactions.Next() {
		r := &thunderdome.DiagramCommentReaction{}
		var commentID string
		if err := reactions.Scan(&r.ID, &commentID, &r.UserID, &r.Reaction); err != nil {
			return nil, fmt.Errorf("scan diagram comment reaction error: %w", err)
		}
		// one added since the comments were read has no comment to go on
		if c, ok := byID[commentID]; ok {
			c.Reactions = append(c.Reactions, r)
		}
	}
	if err := reactions.Err(); err != nil {
		return nil, fmt.Errorf("list diagram comment reactions error: %w", err)
	}

	return comments, nil
}

// AddDiagramComment comments on a diagram, or on the shape or connector targetID names, or replies to the comment
// parentID names, which the reply is then about too. Those mentioned, replied to and watching are told.
func (s *Service) AddDiagramComment(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	html string, parentID string, targetID string) error {
	found, err := s.GetDiagram(ctx, scope, diagramID)
	if err != nil {
		return err
	}
	var kind, text string
	if parentID != "" {
		targetID = ""
	} else if targetID != "" {
		var ok bool
		if kind, text, ok = found.Data.CommentTarget(targetID); !ok {
			return thunderdome.ErrDiagramInvalid
		}
	}

	if err := s.comments().Add(ctx, diagramID, diagramID, userID, html, parentID, targetID, kind, text); err != nil {
		return err
	}

	// those mentioned or replied to have been told already
	told := notification.Mentioned(html, thunderdome.CommentMaxMentions)
	if parentID != "" {
		var author string
		if err := s.DB.QueryRowContext(ctx,
			`SELECT user_id FROM thunderdome.diagram_comment WHERE diagram_id = $1 AND id = $2`, diagramID, parentID,
		).Scan(&author); err != nil {
			s.Logger.Ctx(ctx).Error("find replied to comment error", zap.Error(err), zap.String("diagram_id", diagramID))
		}
		told = append(told, strings.ToLower(author))
	}
	s.tellWatchers(ctx, thunderdome.NotificationTypeDiagramCommented, diagramID, userID, nil, told)

	return nil
}

// UpdateDiagramComment changes what a comment says, only its writer may
func (s *Service) UpdateDiagramComment(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	commentID string, html string) error {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return err
	}

	return s.comments().Edit(ctx, diagramID, userID, commentID, html)
}

// DeleteDiagramComment removes a comment and its replies, for its writer or an admin of the owner
func (s *Service) DeleteDiagramComment(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	commentID string, isAdmin bool) error {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return err
	}
	if _, err := uuid.Parse(commentID); err != nil {
		return thunderdome.ErrCommentNotFound
	}

	var writer string
	err := s.DB.QueryRowContext(ctx,
		`SELECT user_id FROM thunderdome.diagram_comment WHERE diagram_id = $1 AND id = $2`, diagramID, commentID,
	).Scan(&writer)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrCommentNotFound
	}
	if err != nil {
		return fmt.Errorf("find diagram comment error: %w", err)
	}
	if !isAdmin && writer != userID {
		return thunderdome.ErrCommentForbidden
	}

	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_comment WHERE diagram_id = $1 AND id = $2`, diagramID, commentID,
	); err != nil {
		return fmt.Errorf("delete diagram comment error: %w", err)
	}

	return nil
}

// ResolveDiagramComment marks the thread a comment starts as done by the user, or open again
func (s *Service) ResolveDiagramComment(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	commentID string, resolved bool) error {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return err
	}
	if _, err := uuid.Parse(commentID); err != nil {
		return thunderdome.ErrCommentNotFound
	}

	// resolving what is resolved already leaves who did it first
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.diagram_comment SET
			resolved_at = CASE WHEN $3::boolean THEN COALESCE(resolved_at, NOW()) END,
			resolved_by = CASE WHEN $3::boolean THEN COALESCE(resolved_by, $4::uuid) END
		WHERE diagram_id = $1 AND id = $2 AND parent_id IS NULL`, diagramID, commentID, resolved, userID)
	if err != nil {
		return fmt.Errorf("resolve diagram comment error: %w", err)
	}
	if rows, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("resolve diagram comment error: %w", err)
	} else if rows == 0 {
		return thunderdome.ErrCommentNotFound
	}

	return nil
}

// AddDiagramCommentReaction adds the user's reaction to a comment, ignoring one they already made
func (s *Service) AddDiagramCommentReaction(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	commentID string, reaction string) error {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return err
	}
	reaction = strings.TrimSpace(reaction)
	if reaction == "" || utf8.RuneCountInString(reaction) > thunderdome.CommentReactionMaxLength {
		return thunderdome.ErrCommentReactionInvalid
	}

	return s.comments().React(ctx, diagramID, userID, commentID, reaction)
}

// RemoveDiagramCommentReaction takes back the user's own reaction
func (s *Service) RemoveDiagramCommentReaction(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	reactionID string) error {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return err
	}

	return s.comments().Unreact(ctx, diagramID, userID, reactionID)
}
