package retro

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// nullIfEmpty makes an empty string a null, for an optional uuid column
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}

	return s
}

// commentParentAuthor gets who wrote the comment a reply is to, the query taking the parent comment, the item or
// action it is on and the retro. A reply to nothing, or to a reply, is refused. No parent has no author.
func (d *Service) commentParentAuthor(query string, parentID string, scopeID string, retroID string) (string, error) {
	if parentID == "" {
		return "", nil
	}
	if _, err := uuid.Parse(parentID); err != nil {
		return "", thunderdome.ErrRetroCommentParentInvalid
	}

	var author string
	if err := d.DB.QueryRow(query, parentID, scopeID, retroID).Scan(&author); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", thunderdome.ErrRetroCommentParentInvalid
		}

		return "", fmt.Errorf("retro comment parent query error: %w", err)
	}

	return author, nil
}

// notifyComment tells people about a comment of the retro. field is "itemId" or "actionId" and target the one
// commented on, so each keeps its own notice and the link can open its comments. A failure is logged and not
// returned, as the comment is already saved.
func (d *Service) notifyComment(ctx context.Context, retroID string, actorID string, kind string, userIDs []string,
	field string, target string,
) {
	if err := notification.Notify(ctx, d.DB, notification.Notice{
		Type: kind, ReferenceID: retroID, TargetID: target, ActorID: actorID, Data: map[string]string{field: target},
	}, userIDs); err != nil {
		d.Logger.Error("notify of retro comment error", zap.Error(err), zap.String("retro_id", retroID))
	}
}

// notifyOfComment tells those a comment newly mentions, and the author of the comment it replies to, when it isn't
// one of them. before is the comment as it was when this is an edit.
func (d *Service) notifyOfComment(ctx context.Context, retroID string, actorID string, comment string, before string,
	replyToUserID string, field string, target string,
) {
	mentioned := notification.NewlyMentioned(comment, before, thunderdome.RetroCommentMaxMentions)
	d.notifyComment(ctx, retroID, actorID, thunderdome.NotificationTypeRetroMentioned, mentioned, field, target)
	if replyToUserID != "" {
		d.notifyComment(ctx, retroID, actorID, thunderdome.NotificationTypeRetroReply,
			notification.Without([]string{strings.ToLower(replyToUserID)}, mentioned), field, target)
	}
}

// GetRetroMentionable gets the people who can be mentioned in the comments of a retro: everyone who has joined it,
// whether they are there now or not, and the members of its team when it has one
func (d *Service) GetRetroMentionable(ctx context.Context, retroID string) ([]*thunderdome.RetroMentionable, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name FROM thunderdome.users u
		WHERE u.type <> 'GUEST' AND u.disabled IS NOT TRUE AND (
			EXISTS (SELECT 1 FROM thunderdome.retro_user ru WHERE ru.retro_id = $1 AND ru.user_id = u.id)
			OR EXISTS (SELECT 1 FROM thunderdome.retro r WHERE r.id = $1 AND r.owner_id = u.id)
			OR EXISTS (
				SELECT 1 FROM thunderdome.retro r
				JOIN thunderdome.team_user tu ON tu.team_id = r.team_id
				WHERE r.id = $1 AND tu.user_id = u.id))
		ORDER BY u.name, u.id LIMIT 500;`,
		retroID,
	)
	if err != nil {
		return nil, fmt.Errorf("get retro mentionable query error: %w", err)
	}
	defer rows.Close()

	people := make([]*thunderdome.RetroMentionable, 0)
	for rows.Next() {
		person := &thunderdome.RetroMentionable{}
		if err := rows.Scan(&person.ID, &person.Name); err != nil {
			return nil, fmt.Errorf("scan retro mentionable error: %w", err)
		}
		people = append(people, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get retro mentionable rows error: %w", err)
	}

	return people, nil
}
