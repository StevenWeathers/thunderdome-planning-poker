package risk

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

// comments is the thread of a risk's comments, the risk being its scope. Only the writer of a comment edits it; who
// may delete one is decided by DeleteRiskComment.
func (s *Service) comments() *comment.Thread {
	return comment.New(s.DB, nil, s.Logger, comment.Surface{
		Comments:  "thunderdome.risk_comment",
		Reactions: "thunderdome.risk_comment_reaction",
		On:        "risk_id",
		Targets:   "thunderdome.risk",
		InScope:   "t.id = {scope}",
		Mentioned: thunderdome.NotificationTypeRiskCommentMentioned,
		Replied:   thunderdome.NotificationTypeRiskCommentReply,
		Notice: func(_ context.Context, riskID string, _ string) (notification.Notice, error) {
			return notification.Notice{ReferenceID: riskID}, nil
		},
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrCommentEmpty,
			comment.ErrParentInvalid:    thunderdome.ErrCommentReplyInvalid,
			comment.ErrTargetNotFound:   thunderdome.ErrRiskNotFound,
			comment.ErrNotFound:         thunderdome.ErrCommentNotFound,
			comment.ErrNotModerator:     thunderdome.ErrCommentForbidden,
			comment.ErrReactionNotFound: thunderdome.ErrCommentReactionNotFound,
		},
	})
}

// discussion is a risk of the scope, and the actor as they stand there now
func (s *Service) discussion(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) (*thunderdome.Risk, thunderdome.RiskActor, error) {
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, actor, err
	}
	actor, err = s.standing(ctx, scope, actor)

	return r, actor, err
}

// writable is discussion for what only those who aren't viewers may do
func (s *Service) writable(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) (*thunderdome.Risk, error) {
	r, actor, err := s.discussion(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}
	if !actor.Writer {
		return nil, thunderdome.ErrRiskForbidden
	}

	return r, nil
}

// ListRiskComments gets the comments of a risk, replies among them, oldest first
func (s *Service) ListRiskComments(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) (*thunderdome.RiskComments, error) {
	_, actor, err := s.discussion(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.id, c.user_id, COALESCE(u.name, ''), COALESCE(u.email, ''), COALESCE(u.avatar, ''),
			COALESCE(u.picture, ''), c.comment, c.created_date, c.updated_date, c.parent_id
		FROM thunderdome.risk_comment c
		LEFT JOIN thunderdome.users u ON u.id = c.user_id
		WHERE c.risk_id = $1 ORDER BY c.created_date, c.id`, riskID)
	if err != nil {
		return nil, fmt.Errorf("list risk comments error: %w", err)
	}
	defer rows.Close()

	list := &thunderdome.RiskComments{
		Comments: make([]*thunderdome.RiskComment, 0), CanComment: actor.Writer, CanModerate: actor.Writer && actor.Admin,
	}
	byID := make(map[string]*thunderdome.RiskComment)
	for rows.Next() {
		c := &thunderdome.RiskComment{Reactions: make([]*thunderdome.RiskCommentReaction, 0)}
		var email string
		if err := rows.Scan(&c.ID, &c.UserID, &c.UserName, &email, &c.Avatar, &c.PictureURL, &c.Comment,
			&c.CreatedDate, &c.UpdatedDate, &c.ParentID); err != nil {
			return nil, fmt.Errorf("scan risk comment error: %w", err)
		}
		c.GravatarHash = db.CreateGravatarHash(email)
		list.Comments = append(list.Comments, c)
		byID[c.ID] = c
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk comments error: %w", err)
	}
	// the rows are read before the next query, as a connection holds one at a time
	rows.Close()

	reactions, err := s.DB.QueryContext(ctx,
		`SELECT re.id, re.comment_id, re.user_id, re.reaction FROM thunderdome.risk_comment_reaction re
		JOIN thunderdome.risk_comment c ON c.id = re.comment_id
		WHERE c.risk_id = $1 ORDER BY re.created_date, re.id`, riskID)
	if err != nil {
		return nil, fmt.Errorf("list risk comment reactions error: %w", err)
	}
	defer reactions.Close()

	for reactions.Next() {
		re := &thunderdome.RiskCommentReaction{}
		var commentID string
		if err := reactions.Scan(&re.ID, &commentID, &re.UserID, &re.Reaction); err != nil {
			return nil, fmt.Errorf("scan risk comment reaction error: %w", err)
		}
		if c, ok := byID[commentID]; ok {
			c.Reactions = append(c.Reactions, re)
		}
	}
	if err := reactions.Err(); err != nil {
		return nil, fmt.Errorf("list risk comment reactions error: %w", err)
	}

	return list, nil
}

// AddRiskComment comments on a risk, or replies to the comment parentID names. Those mentioned, replied to, the risk's
// owner and its watchers are told.
func (s *Service) AddRiskComment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, html string, parentID string) error {
	r, err := s.writable(ctx, scope, actor, riskID)
	if err != nil {
		return err
	}
	if err := s.comments().Add(ctx, riskID, riskID, actor.UserID, html, parentID); err != nil {
		return err
	}

	// those mentioned or replied to have been told already
	told := notification.Mentioned(html, thunderdome.CommentMaxMentions)
	if parentID != "" {
		var author string
		if err := s.DB.QueryRowContext(ctx,
			`SELECT user_id FROM thunderdome.risk_comment WHERE risk_id = $1 AND id = $2`, riskID, parentID,
		).Scan(&author); err != nil {
			s.Logger.Ctx(ctx).Error("find replied to comment error", zap.Error(err), zap.String("risk_id", riskID))
		}
		told = append(told, strings.ToLower(author))
	}
	if r.OwnerID != "" {
		s.tell(ctx, thunderdome.NotificationTypeRiskCommented, riskID, actor.UserID,
			notification.Without([]string{r.OwnerID}, told))
		// an owner who watches too is told once
		told = append(told, r.OwnerID)
	}
	s.tellWatchers(ctx, thunderdome.NotificationTypeRiskWatchedCommented, riskID, actor.UserID, told...)

	return nil
}

// UpdateRiskComment changes what a comment says, only its writer may
func (s *Service) UpdateRiskComment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, commentID string, html string) error {
	if _, err := s.writable(ctx, scope, actor, riskID); err != nil {
		return err
	}

	return s.comments().Edit(ctx, riskID, actor.UserID, commentID, html)
}

// DeleteRiskComment removes a comment and its replies, for its writer or an admin of the scope
func (s *Service) DeleteRiskComment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, commentID string) error {
	if _, err := s.writable(ctx, scope, actor, riskID); err != nil {
		return err
	}
	if _, err := uuid.Parse(commentID); err != nil {
		return thunderdome.ErrCommentNotFound
	}

	var writer string
	err := s.DB.QueryRowContext(ctx,
		`SELECT user_id FROM thunderdome.risk_comment WHERE risk_id = $1 AND id = $2`, riskID, commentID,
	).Scan(&writer)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrCommentNotFound
	}
	if err != nil {
		return fmt.Errorf("find risk comment error: %w", err)
	}
	if !actor.Admin && writer != actor.UserID {
		return thunderdome.ErrCommentForbidden
	}
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.risk_comment WHERE risk_id = $1 AND id = $2`, riskID, commentID,
	); err != nil {
		return fmt.Errorf("delete risk comment error: %w", err)
	}

	return nil
}

// AddRiskCommentReaction adds the actor's reaction to a comment, ignoring one they already made
func (s *Service) AddRiskCommentReaction(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, commentID string, reaction string) error {
	if _, err := s.writable(ctx, scope, actor, riskID); err != nil {
		return err
	}
	reaction = strings.TrimSpace(reaction)
	if reaction == "" || utf8.RuneCountInString(reaction) > thunderdome.CommentReactionMaxLength {
		return thunderdome.ErrCommentReactionInvalid
	}

	return s.comments().React(ctx, riskID, actor.UserID, commentID, reaction)
}

// RemoveRiskCommentReaction takes back the actor's own reaction
func (s *Service) RemoveRiskCommentReaction(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, reactionID string) error {
	if _, err := s.writable(ctx, scope, actor, riskID); err != nil {
		return err
	}

	return s.comments().Unreact(ctx, riskID, actor.UserID, reactionID)
}
