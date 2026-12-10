package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func valueIDs(values []thunderdome.ItemHistoryValue) []string {
	ids := make([]string, 0, len(values))
	for _, value := range values {
		ids = append(ids, strings.ToLower(value.ID))
	}

	return ids
}

// watch starts people watching an item. One who stopped stays stopped, unless asked for again by name, as when
// assigned or mentioned.
func watch(ctx context.Context, tx *sql.Tx, itemID string, userIDs []string, again bool) error {
	if len(userIDs) == 0 {
		return nil
	}
	conflict := "NOTHING"
	if again {
		conflict = "UPDATE SET watching = TRUE, updated_at = NOW()"
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_watcher (item_id, user_id)
		SELECT $1, id FROM thunderdome.users WHERE id = ANY($2::text[]::uuid[])
		ON CONFLICT (item_id, user_id) DO `+conflict,
		itemID, userIDs,
	); err != nil {
		return fmt.Errorf("watch item error: %w", err)
	}

	return nil
}

func watchers(ctx context.Context, tx *sql.Tx, itemID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT user_id FROM thunderdome.project_item_watcher WHERE item_id = $1 AND watching`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item watchers error: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan item watcher error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item watchers error: %w", err)
	}

	return ids, nil
}

// notify tells people about an item, within the transaction of the change it is about. Only registered users who can
// open its project are told, and never the one who did it. A newer notice of a kind replaces the last one about the
// same item.
func notify(ctx context.Context, tx *sql.Tx, itemID string, actorID string, kind string, userIDs []string,
	data map[string]string,
) error {
	return notification.Notify(ctx, tx, notification.Notice{
		Type: kind, ReferenceID: itemID, ActorID: actorID, Data: data,
	}, userIDs)
}

// statusDetails describes a status so that a notification can name it in the reader's language
func statusDetails(values []thunderdome.ItemHistoryValue) map[string]string {
	if len(values) == 0 {
		return nil
	}

	return map[string]string{
		"status": values[0].Name, "statusKey": values[0].Key, "statusGlobal": strconv.FormatBool(values[0].IsGlobal),
	}
}

// tellStatus tells an item's watchers, other than those already told, when its status changed
func tellStatus(ctx context.Context, tx *sql.Tx, itemID string, actorID string, before itemState, after itemState,
	told ...[]string,
) error {
	status := after[thunderdome.ItemHistoryStatus]
	if sameValues(before[thunderdome.ItemHistoryStatus], status) {
		return nil
	}
	ids, err := watchers(ctx, tx, itemID)
	if err != nil {
		return err
	}

	return notify(ctx, tx, itemID, actorID, thunderdome.NotificationTypeItemStatus, notification.Without(ids, told...),
		statusDetails(status))
}

// tellOfSave follows up on an item being created or edited, given how it was before, nil when it is new. Those newly
// assigned, mentioned or made reporter start watching.
func tellOfSave(ctx context.Context, tx *sql.Tx, itemID string, actorID string, before itemState,
	oldDescription string,
) error {
	after, err := readItemState(ctx, tx, itemID)
	if err != nil {
		return err
	}
	var description string
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(description, '') FROM thunderdome.project_item WHERE id = $1`, itemID,
	).Scan(&description); err != nil {
		return fmt.Errorf("read item description error: %w", err)
	}

	assigned := notification.Without(valueIDs(after[thunderdome.ItemHistoryAssignees]),
		valueIDs(before[thunderdome.ItemHistoryAssignees]))
	reporter := notification.Without(valueIDs(after[thunderdome.ItemHistoryReporter]),
		valueIDs(before[thunderdome.ItemHistoryReporter]))
	mentioned := notification.NewlyMentioned(description, oldDescription, thunderdome.ItemMaxMentions)

	if err := watch(ctx, tx, itemID, reporter, false); err != nil {
		return err
	}
	if err := watch(ctx, tx, itemID, slices.Concat(assigned, mentioned), true); err != nil {
		return err
	}
	if err := notify(ctx, tx, itemID, actorID, thunderdome.NotificationTypeItemAssigned, assigned, nil); err != nil {
		return err
	}
	if err := notify(ctx, tx, itemID, actorID, thunderdome.NotificationTypeItemMentioned,
		notification.Without(mentioned, assigned), nil); err != nil {
		return err
	}
	if before == nil {
		return nil
	}

	return tellStatus(ctx, tx, itemID, actorID, before, after, assigned, mentioned)
}

// tellOfComment follows up on a comment being written or edited. A new comment is told to the author of the one
// replied to and to the item's watchers, an edit only to those it newly mentions.
func tellOfComment(ctx context.Context, tx *sql.Tx, itemID string, actorID string, commentID string, content string,
	oldContent string, isNew bool,
) error {
	mentioned := notification.NewlyMentioned(content, oldContent, thunderdome.ItemMaxMentions)
	data := map[string]string{"commentId": commentID}

	if isNew {
		if err := watch(ctx, tx, itemID, []string{actorID}, false); err != nil {
			return err
		}
	}
	if err := watch(ctx, tx, itemID, mentioned, true); err != nil {
		return err
	}
	if err := notify(ctx, tx, itemID, actorID, thunderdome.NotificationTypeItemMentioned, mentioned,
		data); err != nil {
		return err
	}
	if !isNew {
		return nil
	}

	var repliedTo []string
	var author sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT parent.user_id FROM thunderdome.project_item_comment c
		JOIN thunderdome.project_item_comment parent ON parent.id = c.parent_id
		WHERE c.id = $1`,
		commentID,
	).Scan(&author)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("find comment replied to error: %w", err)
	}
	if author.Valid {
		repliedTo = notification.Without([]string{author.String}, mentioned)
	}
	if err := notify(ctx, tx, itemID, actorID, thunderdome.NotificationTypeItemReply, repliedTo, data); err != nil {
		return err
	}

	ids, err := watchers(ctx, tx, itemID)
	if err != nil {
		return err
	}

	return notify(ctx, tx, itemID, actorID, thunderdome.NotificationTypeItemComment,
		notification.Without(ids, mentioned, repliedTo), data)
}

// tellOfTree tells the watchers of the items archived or restored together, each of them once: about the item the
// change was made to when they watch it, otherwise about one under it that they do
func tellOfTree(ctx context.Context, tx *sql.Tx, ids []string, rootID string, actorID string, kind string) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT DISTINCT ON (user_id) user_id, item_id FROM thunderdome.project_item_watcher
		WHERE item_id = ANY($1::text[]::uuid[]) AND watching
		ORDER BY user_id, item_id <> $2, item_id`,
		ids, rootID,
	)
	if err != nil {
		return fmt.Errorf("list item watchers error: %w", err)
	}
	defer rows.Close()

	told := make(map[string][]string)
	for rows.Next() {
		var userID, itemID string
		if err := rows.Scan(&userID, &itemID); err != nil {
			return fmt.Errorf("scan item watcher error: %w", err)
		}
		told[itemID] = append(told[itemID], userID)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list item watchers error: %w", err)
	}

	for itemID, userIDs := range told {
		if err := notify(ctx, tx, itemID, actorID, kind, userIDs, nil); err != nil {
			return err
		}
	}

	return nil
}

// IsItemWatched gets whether the user watches one of a project's items
func (s *Service) IsItemWatched(ctx context.Context, projectID string, itemID string, userID string) (bool, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return false, err
	}

	var watching bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project_item_watcher
			WHERE item_id = $1 AND user_id = $2 AND watching)`,
		itemID, userID,
	).Scan(&watching); err != nil {
		return false, fmt.Errorf("get item watch error: %w", err)
	}

	return watching, nil
}

// SetItemWatch starts or stops the user watching one of a project's items
func (s *Service) SetItemWatch(ctx context.Context, projectID string, itemID string, userID string,
	watching bool,
) error {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return err
	}

	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_watcher (item_id, user_id, watching) VALUES ($1, $2, $3)
		ON CONFLICT (item_id, user_id) DO UPDATE SET watching = EXCLUDED.watching, updated_at = NOW()`,
		itemID, userID, watching,
	); err != nil {
		return fmt.Errorf("set item watch error: %w", err)
	}

	return nil
}
