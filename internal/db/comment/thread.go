// Package comment keeps the comment threads of retro items, retro actions, storyboard stories, check-ins and Sprint
// Review feedback. Each
// keeps its own tables (see docs/adr/0001-comment-tables-stay-per-domain.md) and describes them as a Surface; the
// rules of what a comment may say, how replies nest, who may change one and who is told are kept here once.
package comment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The errors of a thread, which a Surface maps to the codes its callers already know
var (
	// ErrInvalid is a comment with nothing left to say once sanitized, one too long, or a reaction empty or too long
	ErrInvalid = errors.New("COMMENT_INVALID")
	// ErrParentInvalid is a reply to a comment that isn't there, is on something else, or is itself a reply
	ErrParentInvalid = errors.New("COMMENT_PARENT_INVALID")
	// ErrTargetNotFound is a comment on something that isn't in the scope
	ErrTargetNotFound = errors.New("COMMENT_TARGET_NOT_FOUND")
	// ErrNotAllowed is a comment or reaction by someone the surface does not let write there
	ErrNotAllowed = errors.New("COMMENT_NOT_ALLOWED")
	// ErrNotFound is a comment that isn't in the scope
	ErrNotFound = errors.New("COMMENT_NOT_FOUND")
	// ErrNotModerator is an edit or delete of someone else's comment by one who may not moderate it
	ErrNotModerator = errors.New("COMMENT_NOT_MODERATOR")
	// ErrReactionNotFound is the removal of a reaction that isn't the user's own, in the scope
	ErrReactionNotFound = errors.New("COMMENT_REACTION_NOT_FOUND")
)

// Surface describes one kind of comment thread: where its comments and their reactions are kept, what they are on,
// the scope that is in (a retro, a storyboard or a team), and who may write and moderate there.
//
// Its SQL conditions name the comment c and what it is on t, and use {scope} and {user} for the scope and the user
// acting.
type Surface struct {
	// Comments and Reactions are the tables, such as thunderdome.retro_item_comment
	Comments  string
	Reactions string
	// On is the column of a comment naming what it is on, such as item_id, and Targets the table of those
	On      string
	Targets string
	// Carry are columns of t a new comment copies under the same name, such as storyboard_id
	Carry []string
	// Extra are columns of a comment that Add is given the values of, in this order
	Extra []string
	// InScope is true when t is in {scope}
	InScope string
	// MayWrite is true when {user} may comment on t and react to its comments; empty when anyone who reached it may
	MayWrite string
	// Replyable limits which of the comments on a target may be replied to there, when its column On holds others too
	Replyable string
	// Moderates is true when {user} may edit and delete others' comments anywhere in {scope}, naming neither c nor t;
	// the writer of a comment always may
	Moderates string
	// Mentioned and Replied are the types of notification for a mention and for a reply
	Mentioned string
	Replied   string
	// Notice gives the notification of a comment on the target, its Type and ActorID left for the thread to fill
	Notice func(ctx context.Context, scopeID string, targetID string) (notification.Notice, error)
	// Errors maps the errors of the thread to those of the surface
	Errors map[error]error
}

var defaultPolicy = sanitize.RichTextPolicy()

// Thread adds, edits, deletes and reacts to the comments of one Surface
type Thread struct {
	db      *sql.DB
	policy  *bluemonday.Policy
	logger  *otelzap.Logger
	surface Surface
	sql     statements
}

type statements struct {
	targetGate, parentAuthor, insert, edit, remove, commentExists, commentGate, react, unreact, moderator string
}

// New gives the thread of a surface. The policy sanitizes comments and must keep the mentions the rich text editor
// writes; nil uses the rich text policy.
func New(db *sql.DB, policy *bluemonday.Policy, logger *otelzap.Logger, surface Surface) *Thread {
	if policy == nil {
		policy = defaultPolicy
	}

	return &Thread{db: db, policy: policy, logger: logger, surface: surface, sql: compile(surface)}
}

// compile writes the statements of a surface. Each takes the scope as $1, and the user as $2 when it uses one.
func compile(s Surface) statements {
	mayWrite := s.MayWrite
	if mayWrite == "" {
		mayWrite = "TRUE"
	}
	replyable := s.Replyable
	if replyable == "" {
		replyable = "TRUE"
	}
	moderator := s.Moderates
	if moderator == "" {
		moderator = "FALSE"
	}
	moderates := "(c.user_id = {user} OR " + moderator + ")"
	carryColumns, carryValues := "", ""
	for _, column := range s.Carry {
		carryColumns += ", " + column
		carryValues += ", t." + column
	}
	// the values follow the five parameters every insert has
	for i, column := range s.Extra {
		carryColumns += ", " + column
		carryValues += fmt.Sprintf(", $%d::text", i+6)
	}
	fill := strings.NewReplacer(
		"{comments}", s.Comments, "{reactions}", s.Reactions, "{targets}", s.Targets, "{on}", s.On,
		"{inScope}", s.InScope, "{mayWrite}", mayWrite, "{moderates}", moderates, "{moderator}", moderator, "{replyable}", replyable,
		"{carryColumns}", carryColumns, "{carryValues}", carryValues,
	)
	// the conditions name {scope} and {user}, which become parameters once they are in place
	params := strings.NewReplacer("{scope}", "$1::uuid", "{user}", "$2::uuid")
	build := func(query string) string { return params.Replace(fill.Replace(query)) }

	return statements{
		targetGate: build(`SELECT {user} IS NOT NULL AND {mayWrite} FROM {targets} t
			WHERE t.id = $3 AND {inScope};`),
		parentAuthor: build(`SELECT c.user_id FROM {comments} c JOIN {targets} t ON t.id = c.{on}
			WHERE c.id = $2 AND c.{on} = $3 AND c.parent_id IS NULL AND {inScope} AND {replyable};`),
		insert: build(`INSERT INTO {comments} ({on}, user_id, comment, parent_id{carryColumns})
			SELECT t.id, {user}, $4, $5::uuid{carryValues} FROM {targets} t
			WHERE t.id = $3 AND {inScope} AND {mayWrite};`),
		edit: build(`UPDATE {comments} c SET comment = $4, updated_date = NOW()
			FROM {comments} old, {targets} t
			WHERE c.id = $3 AND old.id = c.id AND t.id = c.{on} AND {inScope} AND {moderates}
			RETURNING COALESCE(old.comment, ''), c.{on};`),
		remove: build(`DELETE FROM {comments} c USING {targets} t
			WHERE c.id = $3 AND t.id = c.{on} AND {inScope} AND {moderates};`),
		commentExists: build(`SELECT EXISTS (SELECT 1 FROM {comments} c JOIN {targets} t ON t.id = c.{on}
			WHERE c.id = $2 AND {inScope});`),
		commentGate: build(`SELECT {user} IS NOT NULL AND {mayWrite} FROM {comments} c JOIN {targets} t ON t.id = c.{on}
			WHERE c.id = $3 AND {inScope};`),
		react: build(`INSERT INTO {reactions} (comment_id, user_id, reaction)
			SELECT c.id, {user}, $4 FROM {comments} c JOIN {targets} t ON t.id = c.{on}
			WHERE c.id = $3 AND {inScope}
			ON CONFLICT (user_id, comment_id, reaction) DO NOTHING;`),
		unreact: build(`DELETE FROM {reactions} r USING {comments} c, {targets} t
			WHERE r.id = $3 AND c.id = r.comment_id AND t.id = c.{on} AND {inScope} AND r.user_id = {user};`),
		moderator: build(`SELECT {scope} IS NOT NULL AND {user} IS NOT NULL AND {moderator};`),
	}
}

// Add comments on the target, as a reply when it names the comment it is to. A reply goes under a comment that
// started a thread, never under another reply. Those it mentions are told, and the writer of the comment it replies
// to when it doesn't mention them. The values of the surface's Extra columns follow, NULL for those left out.
func (t *Thread) Add(ctx context.Context, scopeID string, targetID string, userID string, html string, parentID string,
	extra ...any,
) error {
	if len(extra) > len(t.surface.Extra) {
		return fmt.Errorf("comment add given %d extra values for %d columns", len(extra), len(t.surface.Extra))
	}
	for len(extra) < len(t.surface.Extra) {
		extra = append(extra, nil)
	}
	html, err := t.clean(html)
	if err != nil {
		return t.fail(err)
	}
	if !isUUID(scopeID) || !isUUID(targetID) {
		return t.fail(ErrTargetNotFound)
	}
	if parentID != "" && !isUUID(parentID) {
		return t.fail(ErrParentInvalid)
	}

	var allowed bool
	if err := t.db.QueryRowContext(ctx, t.sql.targetGate, scopeID, userID, targetID).Scan(&allowed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return t.fail(ErrTargetNotFound)
		}

		return fmt.Errorf("comment target query error: %w", err)
	}
	if !allowed {
		return t.fail(ErrNotAllowed)
	}

	var replyTo string
	if parentID != "" {
		if err := t.db.QueryRowContext(ctx, t.sql.parentAuthor, scopeID, parentID, targetID).Scan(&replyTo); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return t.fail(ErrParentInvalid)
			}

			return fmt.Errorf("comment parent query error: %w", err)
		}
	}

	result, err := t.db.ExecContext(ctx, t.sql.insert,
		append([]any{scopeID, userID, targetID, html, nullIfEmpty(parentID)}, extra...)...)
	if err != nil {
		return fmt.Errorf("comment add query error: %w", err)
	}
	if err := requireRow(result, ErrTargetNotFound); err != nil {
		return t.fail(err)
	}

	mentioned := notification.Mentioned(html, thunderdome.CommentMaxMentions)
	t.notify(ctx, scopeID, targetID, userID, t.surface.Mentioned, mentioned)
	if replyTo != "" {
		t.notify(ctx, scopeID, targetID, userID, t.surface.Replied,
			notification.Without([]string{strings.ToLower(replyTo)}, mentioned))
	}

	return nil
}

// Edit changes a comment for its writer or one who moderates it, telling only those it newly mentions
func (t *Thread) Edit(ctx context.Context, scopeID string, userID string, commentID string, html string) error {
	html, err := t.clean(html)
	if err != nil {
		return t.fail(err)
	}
	if !isUUID(scopeID) || !isUUID(commentID) {
		return t.fail(ErrNotFound)
	}

	var before, targetID string
	if err := t.db.QueryRowContext(ctx, t.sql.edit, scopeID, userID, commentID, html).Scan(&before, &targetID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return t.fail(t.refusal(ctx, scopeID, commentID))
		}

		return fmt.Errorf("comment edit query error: %w", err)
	}

	t.notify(ctx, scopeID, targetID, userID, t.surface.Mentioned,
		notification.NewlyMentioned(html, before, thunderdome.CommentMaxMentions))

	return nil
}

// Delete removes a comment, and its replies, for its writer or one who moderates it
func (t *Thread) Delete(ctx context.Context, scopeID string, userID string, commentID string) error {
	if !isUUID(scopeID) || !isUUID(commentID) {
		return t.fail(ErrNotFound)
	}

	result, err := t.db.ExecContext(ctx, t.sql.remove, scopeID, userID, commentID)
	if err != nil {
		return fmt.Errorf("comment delete query error: %w", err)
	}
	if requireRow(result, ErrNotFound) != nil {
		return t.fail(t.refusal(ctx, scopeID, commentID))
	}

	return nil
}

// React adds the user's reaction to a comment, ignoring one they already made
func (t *Thread) React(ctx context.Context, scopeID string, userID string, commentID string, reaction string) error {
	reaction = strings.TrimSpace(reaction)
	if reaction == "" || utf8.RuneCountInString(reaction) > thunderdome.CommentReactionMaxLength {
		return t.fail(ErrInvalid)
	}
	if !isUUID(scopeID) || !isUUID(commentID) {
		return t.fail(ErrNotFound)
	}

	var allowed bool
	if err := t.db.QueryRowContext(ctx, t.sql.commentGate, scopeID, userID, commentID).Scan(&allowed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return t.fail(ErrNotFound)
		}

		return fmt.Errorf("comment reaction lookup query error: %w", err)
	}
	if !allowed {
		return t.fail(ErrNotAllowed)
	}

	if _, err := t.db.ExecContext(ctx, t.sql.react, scopeID, userID, commentID, reaction); err != nil {
		return fmt.Errorf("comment reaction add query error: %w", err)
	}

	return nil
}

// Unreact removes the user's own reaction
func (t *Thread) Unreact(ctx context.Context, scopeID string, userID string, reactionID string) error {
	if !isUUID(scopeID) || !isUUID(reactionID) {
		return t.fail(ErrReactionNotFound)
	}

	result, err := t.db.ExecContext(ctx, t.sql.unreact, scopeID, userID, reactionID)
	if err != nil {
		return fmt.Errorf("comment reaction delete query error: %w", err)
	}

	return t.fail(requireRow(result, ErrReactionNotFound))
}

// MayModerate reports whether the user may edit and delete anyone's comments in the scope, which is what a page
// needs to know to offer them the controls
func (t *Thread) MayModerate(ctx context.Context, scopeID string, userID string) (bool, error) {
	if !isUUID(scopeID) || !isUUID(userID) {
		return false, nil
	}

	var moderates bool
	if err := t.db.QueryRowContext(ctx, t.sql.moderator, scopeID, userID).Scan(&moderates); err != nil {
		return false, fmt.Errorf("comment moderator query error: %w", err)
	}

	return moderates, nil
}

// clean sanitizes a comment and checks that something is left to say
func (t *Thread) clean(html string) (string, error) {
	html = strings.TrimSpace(t.policy.Sanitize(html))
	if html == "" || html == "<p></p>" || utf8.RuneCountInString(html) > thunderdome.CommentMaxLength {
		return "", ErrInvalid
	}

	return html, nil
}

// refusal tells apart a comment that isn't there from one the user may not change
func (t *Thread) refusal(ctx context.Context, scopeID string, commentID string) error {
	var exists bool
	if err := t.db.QueryRowContext(ctx, t.sql.commentExists, scopeID, commentID).Scan(&exists); err != nil {
		return fmt.Errorf("comment lookup query error: %w", err)
	}
	if exists {
		return ErrNotModerator
	}

	return ErrNotFound
}

// notify tells people of a comment. A failure is logged and not returned, as the comment is already saved.
func (t *Thread) notify(ctx context.Context, scopeID string, targetID string, actorID string, kind string, userIDs []string) {
	if len(userIDs) == 0 {
		return
	}

	notice, err := t.surface.Notice(ctx, scopeID, targetID)
	if err == nil {
		notice.Type, notice.ActorID = kind, actorID
		err = notification.Notify(ctx, t.db, notice, userIDs)
	}
	if err != nil {
		t.logger.Ctx(ctx).Error("notify of comment error", zap.Error(err), zap.String("type", kind),
			zap.String("scope_id", scopeID), zap.String("target_id", targetID))
	}
}

// fail gives the surface's error for one of the thread's
func (t *Thread) fail(err error) error {
	if mapped, ok := t.surface.Errors[err]; ok {
		return mapped
	}

	return err
}

// requireRow gives notFound when a write matched nothing
func requireRow(result sql.Result, notFound error) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("comment rows affected error: %w", err)
	}
	if rows == 0 {
		return notFound
	}

	return nil
}

// isUUID reports whether the value could be an ID, which keeps what isn't from reaching the database as one
func isUUID(value string) bool {
	_, err := uuid.Parse(value)

	return err == nil
}

// nullIfEmpty gives NULL for an empty ID
func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}

	return value
}
