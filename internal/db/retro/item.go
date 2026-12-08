package retro

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// CreateRetroItem adds a feedback item to the retro
func (d *Service) CreateRetroItem(retroID string, userID string, itemType string, content string) ([]*thunderdome.RetroItem, error) {
	var groupID string
	tx, err := d.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("create retro item begin error: %v", err)
	}
	defer tx.Rollback() // no-op once committed

	err = tx.QueryRow(
		`INSERT INTO thunderdome.retro_group
		(retro_id)
		VALUES ($1) RETURNING id;`,
		retroID,
	).Scan(&groupID)
	if err != nil {
		return nil, fmt.Errorf("insert retro group error: %v", err)
	}

	// the group is rolled back with a failed item so no empty group is left behind
	if _, err := tx.Exec(
		`INSERT INTO thunderdome.retro_item
		(retro_id, group_id, type, content, user_id)
		VALUES ($1, $2, $3, $4, $5);`,
		retroID, groupID, itemType, content, userID,
	); err != nil {
		return nil, fmt.Errorf("insert retro item error: %v", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create retro item commit error: %v", err)
	}

	items := d.GetRetroItems(retroID)

	return items, nil
}

// GroupRetroItem moves a card to another group of the retro, or to a group made for it when groupID is empty. Groups
// left without cards are removed.
func (d *Service) GroupRetroItem(retroID string, itemID string, groupID string) (thunderdome.RetroGroupMove, error) {
	move := thunderdome.RetroGroupMove{}

	tx, err := d.DB.Begin()
	if err != nil {
		return move, fmt.Errorf("group retro item begin error: %v", err)
	}
	defer tx.Rollback() // no-op once committed

	var current string
	if err := tx.QueryRow(
		`SELECT group_id FROM thunderdome.retro_item WHERE retro_id = $1 AND id = $2 FOR UPDATE;`, retroID, itemID,
	).Scan(&current); err != nil {
		d.Logger.Error("move (group) retro item error", zap.Error(err))
		return move, err
	}

	created := false
	if groupID == "" {
		if err := tx.QueryRow(
			`INSERT INTO thunderdome.retro_group (retro_id) VALUES ($1) RETURNING id;`, retroID,
		).Scan(&groupID); err != nil {
			return move, fmt.Errorf("insert retro group error: %v", err)
		}
		created = true
	}

	if err := tx.QueryRow(
		`UPDATE thunderdome.retro_item SET group_id = $3
 				WHERE retro_id = $1 AND id = $2
 				AND EXISTS (SELECT 1 FROM thunderdome.retro_group WHERE id = $3 AND retro_id = $1)
 				RETURNING id, user_id, group_id, content, type;`,
		retroID, itemID, groupID,
	).Scan(&move.Item.ID, &move.Item.UserID, &move.Item.GroupID, &move.Item.Content, &move.Item.Type); err != nil {
		d.Logger.Error("move (group) retro item error", zap.Error(err))
		return move, err
	}

	removed, err := removeEmptyGroups(tx, retroID)
	if err != nil {
		return move, err
	}
	if err := tx.Commit(); err != nil {
		return move, fmt.Errorf("group retro item commit error: %v", err)
	}

	move.GroupsChanged = created || removed > 0
	if move.GroupsChanged {
		move.Groups = d.GetRetroGroups(retroID)
	}

	return move, nil
}

// DeleteRetroItem removes the user's own item from the current board
func (d *Service) DeleteRetroItem(retroID string, userID string, itemType string, itemID string) ([]*thunderdome.RetroItem, error) {
	result, err := d.DB.Exec(
		`DELETE FROM thunderdome.retro_item WHERE id = $1 AND type = $2 AND retro_id = $3 AND user_id = $4;`,
		itemID, itemType, retroID, userID)
	if err := requireChange(result, err, "ITEM_CHANGE_NOT_ALLOWED"); err != nil {
		return nil, err
	}

	items := d.GetRetroItems(retroID)

	return items, nil
}

// DeleteRetroItemAsFacilitator removes any item from the retro
func (d *Service) DeleteRetroItemAsFacilitator(retroID string, itemID string) ([]*thunderdome.RetroItem, error) {
	result, err := d.DB.Exec(
		`DELETE FROM thunderdome.retro_item WHERE id = $1 AND retro_id = $2;`,
		itemID, retroID)
	if err := requireChangeOr(result, err, thunderdome.ErrRetroItemNotAllowed); err != nil {
		return nil, err
	}

	return d.GetRetroItems(retroID), nil
}

// UpdateRetroItem changes the content of the user's own item, or of any item when anyAuthor is set
func (d *Service) UpdateRetroItem(retroID string, itemID string, userID string, anyAuthor bool, content string) ([]*thunderdome.RetroItem, error) {
	result, err := d.DB.Exec(
		`UPDATE thunderdome.retro_item SET content = $4
			WHERE id = $1 AND retro_id = $2 AND ($5 OR user_id = $3);`,
		itemID, retroID, userID, content, anyAuthor)
	if err := requireChangeOr(result, err, thunderdome.ErrRetroItemNotAllowed); err != nil {
		return nil, err
	}

	return d.GetRetroItems(retroID), nil
}

// GetRetroItems retrieves retro items
func (d *Service) GetRetroItems(retroID string) []*thunderdome.RetroItem {
	var items = make([]*thunderdome.RetroItem, 0)

	itemRows, itemsErr := d.DB.Query(
		`SELECT
				ri.id, ri.user_id, ri.group_id, ri.content, ri.type, array_to_json(ri.tags) AS tags,
				COALESCE(
					(
						SELECT json_agg(
								to_jsonb(rc) || jsonb_build_object('reactions', COALESCE((
									SELECT json_agg(rcr ORDER BY rcr.created_date)
									FROM thunderdome.retro_item_comment_reaction rcr
									WHERE rcr.comment_id = rc.id
								), '[]'::json))
								ORDER BY rc.created_date
							)
						FROM thunderdome.retro_item_comment rc
						WHERE rc.item_id = ri.id
					),
					'[]'
				) AS comments,
				COALESCE(
					(
						SELECT json_agg(rr ORDER BY rr.created_date)
						FROM thunderdome.retro_item_reaction rr
						WHERE rr.item_id = ri.id
					),
					'[]'
				) AS reactions
			FROM thunderdome.retro_item ri
			WHERE ri.retro_id = $1
			ORDER BY ri.created_date ASC;`,
		retroID,
	)
	if itemsErr == nil {
		defer itemRows.Close()
		for itemRows.Next() {
			var tags string
			var comments string
			var reactions string
			var ri = &thunderdome.RetroItem{
				Tags:      make([]string, 0),
				Comments:  make([]*thunderdome.RetroItemComment, 0),
				Reactions: make([]*thunderdome.RetroItemReaction, 0),
			}
			if err := itemRows.Scan(&ri.ID, &ri.UserID, &ri.GroupID, &ri.Content, &ri.Type, &tags, &comments, &reactions); err != nil {
				d.Logger.Error("get retro items query scan error", zap.Error(err))
			} else {
				jsonErr := json.Unmarshal([]byte(tags), &ri.Tags)
				if jsonErr != nil {
					d.Logger.Error("retro item tags json error", zap.Error(jsonErr))
				}
				jsonErr = json.Unmarshal([]byte(comments), &ri.Comments)
				if jsonErr != nil {
					d.Logger.Error("retro item comments json error", zap.Error(jsonErr))
				}
				jsonErr = json.Unmarshal([]byte(reactions), &ri.Reactions)
				if jsonErr != nil {
					d.Logger.Error("retro item reactions json error", zap.Error(jsonErr))
				}
				items = append(items, ri)
			}
		}
	} else {
		d.Logger.Error("get retro items query error", zap.Error(itemsErr))
	}

	return items
}

// GetRetroGroups retrieves retro groups
func (d *Service) GetRetroGroups(retroID string) []*thunderdome.RetroGroup {
	var groups = make([]*thunderdome.RetroGroup, 0)

	itemRows, itemsErr := d.DB.Query(
		`SELECT id, COALESCE(name, ''), discussed FROM thunderdome.retro_group WHERE retro_id = $1 ORDER BY created_date ASC;`,
		retroID,
	)
	if itemsErr == nil {
		defer itemRows.Close()
		for itemRows.Next() {
			var ri = &thunderdome.RetroGroup{}
			if err := itemRows.Scan(&ri.ID, &ri.Name, &ri.Discussed); err != nil {
				d.Logger.Error("get retro groups query scan error", zap.Error(err))
			} else {
				groups = append(groups, ri)
			}
		}
	} else {
		d.Logger.Error("get retro groups query error", zap.Error(itemsErr))
	}

	return groups
}

// GroupNameChange changes retro item group name
func (d *Service) GroupNameChange(retroID string, groupID string, name string) (thunderdome.RetroGroup, error) {
	rg := thunderdome.RetroGroup{}

	err := d.DB.QueryRow(
		`UPDATE thunderdome.retro_group SET name = $3
				WHERE retro_id = $1 AND id = $2
				RETURNING id, name;`,
		retroID, groupID, name,
	).Scan(&rg.ID, &rg.Name)

	if err != nil {
		d.Logger.Error("update retro group name error", zap.Error(err))
		return rg, err
	}

	return rg, nil
}

// ItemTagAdd adds a tag to a retro item, ignoring tags it already has (regardless of case)
func (d *Service) ItemTagAdd(retroID string, itemID string, tag string) ([]*thunderdome.RetroItem, error) {
	// a single statement so that concurrent changes to the same item don't overwrite each other
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.retro_item SET tags = array_append(tags, $3::text), updated_date = NOW()
		WHERE retro_id = $1 AND id = $2 AND cardinality(tags) < $4
			AND NOT EXISTS (SELECT 1 FROM unnest(tags) AS existing WHERE lower(existing) = lower($3::text));`,
		retroID, itemID, tag, thunderdome.RetroItemMaxTags,
	); err != nil {
		return nil, fmt.Errorf("ItemTagAdd query error: %v", err)
	}

	items := d.GetRetroItems(retroID)

	return items, nil
}

// ItemTagRemove removes a tag from a retro item
func (d *Service) ItemTagRemove(retroID string, itemID string, tag string) ([]*thunderdome.RetroItem, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.retro_item SET tags = array_remove(tags, $3::text), updated_date = NOW()
		WHERE retro_id = $1 AND id = $2;`,
		retroID, itemID, tag,
	); err != nil {
		return nil, fmt.Errorf("ItemTagRemove query error: %v", err)
	}

	items := d.GetRetroItems(retroID)

	return items, nil
}

// itemVisibleToUser is true for an item, i, the user may react to: not someone else's while the retro keeps
// brainstorm feedback hidden, as they can't read it. $2 is the user.
const itemVisibleToUser = `(i.user_id = $2::uuid OR NOT EXISTS (
	SELECT 1 FROM thunderdome.retro r
	WHERE r.id = i.retro_id AND r.phase = 'brainstorm' AND r.brainstorm_visibility = 'hidden'
))`

// ItemCommentAdd adds a comment to a retro item
// parentID is the comment it replies to, empty for one that starts a thread
func (d *Service) ItemCommentAdd(retroID string, itemID string, userID string, comment string, parentID string) ([]*thunderdome.RetroItem, error) {
	comment = d.sanitizeComment(comment)
	replyTo, err := d.commentParentAuthor(
		`SELECT c.user_id FROM thunderdome.retro_item_comment c
		JOIN thunderdome.retro_item i ON i.id = c.item_id
		WHERE c.id = $1 AND c.item_id = $2 AND i.retro_id = $3 AND c.parent_id IS NULL;`,
		parentID, itemID, retroID,
	)
	if err != nil {
		return nil, err
	}
	result, err := d.DB.Exec(
		`INSERT INTO thunderdome.retro_item_comment (item_id, user_id, comment, parent_id)
		SELECT i.id, $2::uuid, $3, $5::uuid FROM thunderdome.retro_item i
		WHERE i.id = $1 AND i.retro_id = $4 AND `+itemVisibleToUser+`;`,
		itemID,
		userID,
		comment,
		retroID,
		nullIfEmpty(parentID),
	)
	if err := requireChangeOr(result, err, thunderdome.ErrRetroItemNotAllowed); err != nil {
		return nil, err
	}

	d.notifyOfComment(context.Background(), retroID, userID, comment, "", replyTo, "itemId", itemID)
	items := d.GetRetroItems(retroID)

	return items, nil
}

// ItemCommentEdit edits the user's own retro item comment
func (d *Service) ItemCommentEdit(retroID string, userID string, commentID string, comment string) ([]*thunderdome.RetroItem, error) {
	comment = d.sanitizeComment(comment)
	var before, itemID string
	if err := d.DB.QueryRow(
		`SELECT COALESCE(c.comment, ''), c.item_id FROM thunderdome.retro_item_comment c
		JOIN thunderdome.retro_item i ON i.id = c.item_id WHERE c.id = $1 AND i.retro_id = $2;`,
		commentID, retroID,
	).Scan(&before, &itemID); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("retro item comment lookup query error: %v", err)
	}
	result, err := d.DB.Exec(
		`UPDATE thunderdome.retro_item_comment c SET comment = $4, updated_date = NOW()
		FROM thunderdome.retro_item i
		WHERE c.id = $1 AND i.id = c.item_id AND i.retro_id = $2 AND c.user_id = $3;`,
		commentID,
		retroID,
		userID,
		comment,
	)
	if err := requireChange(result, err, "COMMENT_CHANGE_NOT_ALLOWED"); err != nil {
		return nil, err
	}

	// only those the edit newly mentions are told
	d.notifyOfComment(context.Background(), retroID, userID, comment, before, "", "itemId", itemID)
	items := d.GetRetroItems(retroID)

	return items, nil
}

// ItemCommentDelete deletes the user's own retro item comment
func (d *Service) ItemCommentDelete(retroID string, userID string, commentID string) ([]*thunderdome.RetroItem, error) {
	result, err := d.DB.Exec(
		`DELETE FROM thunderdome.retro_item_comment c
		USING thunderdome.retro_item i
		WHERE c.id = $1 AND i.id = c.item_id AND i.retro_id = $2 AND c.user_id = $3;`,
		commentID,
		retroID,
		userID,
	)
	if err := requireChange(result, err, "COMMENT_CHANGE_NOT_ALLOWED"); err != nil {
		return nil, err
	}

	items := d.GetRetroItems(retroID)

	return items, nil
}

// ItemCommentReactionAdd adds the user's reaction to a retro item comment, ignoring one they already made
func (d *Service) ItemCommentReactionAdd(retroID string, commentID string, userID string, reaction string) ([]*thunderdome.RetroItem, error) {
	result, err := d.DB.Exec(
		`INSERT INTO thunderdome.retro_item_comment_reaction (comment_id, user_id, reaction)
		SELECT c.id, $3::uuid, $4
		FROM thunderdome.retro_item_comment c
		JOIN thunderdome.retro_item i ON i.id = c.item_id
		WHERE c.id = $1 AND i.retro_id = $2
		ON CONFLICT (user_id, comment_id, reaction) DO NOTHING;`,
		commentID,
		retroID,
		userID,
		reaction,
	)
	if err != nil {
		return nil, fmt.Errorf("retro item comment reaction add query error: %v", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("retro item comment reaction add rows affected error: %v", err)
	}
	if rows == 0 {
		// nothing was added, either because the user already reacted that way or the comment is not there
		var exists bool
		if err := d.DB.QueryRow(
			`SELECT EXISTS (
				SELECT 1 FROM thunderdome.retro_item_comment c
				JOIN thunderdome.retro_item i ON i.id = c.item_id
				WHERE c.id = $1 AND i.retro_id = $2
			);`,
			commentID, retroID,
		).Scan(&exists); err != nil {
			return nil, fmt.Errorf("retro item comment lookup query error: %v", err)
		}
		if !exists {
			return nil, errors.New("RETRO_ITEM_COMMENT_NOT_FOUND")
		}
	}

	return d.GetRetroItems(retroID), nil
}

// ItemCommentReactionDelete removes the user's own reaction from a retro item comment
func (d *Service) ItemCommentReactionDelete(retroID string, userID string, reactionID string) ([]*thunderdome.RetroItem, error) {
	result, err := d.DB.Exec(
		`DELETE FROM thunderdome.retro_item_comment_reaction rr
		USING thunderdome.retro_item_comment c, thunderdome.retro_item i
		WHERE rr.id = $1 AND c.id = rr.comment_id AND i.id = c.item_id AND i.retro_id = $2 AND rr.user_id = $3;`,
		reactionID,
		retroID,
		userID,
	)
	if err := requireChange(result, err, "REACTION_CHANGE_NOT_ALLOWED"); err != nil {
		return nil, err
	}

	return d.GetRetroItems(retroID), nil
}

// ItemReactionAdd adds a reaction to a retro item
func (d *Service) ItemReactionAdd(retroID string, itemID string, userID string, reaction string) ([]*thunderdome.RetroItem, error) {
	result, err := d.DB.Exec(
		`INSERT INTO thunderdome.retro_item_reaction (item_id, user_id, reaction)
		SELECT i.id, $2::uuid, $3 FROM thunderdome.retro_item i
		WHERE i.id = $1 AND i.retro_id = $4 AND `+itemVisibleToUser+`;`,
		itemID,
		userID,
		reaction,
		retroID,
	)
	if err := requireChangeOr(result, err, thunderdome.ErrRetroItemNotAllowed); err != nil {
		return nil, err
	}

	items := d.GetRetroItems(retroID)

	return items, nil
}

// requireChange fails when a write errored or its ownership conditions matched nothing
func requireChange(result sql.Result, execErr error, refused string) error {
	if execErr != nil {
		return fmt.Errorf("retro write query error: %v", execErr)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("retro write rows affected error: %v", err)
	}
	if rows == 0 {
		return errors.New(refused)
	}

	return nil
}

// ItemReactionDelete removes the user's own reaction from a retro item
func (d *Service) ItemReactionDelete(retroID string, userID string, reactionID string) ([]*thunderdome.RetroItem, error) {
	result, err := d.DB.Exec(
		`DELETE FROM thunderdome.retro_item_reaction r
		USING thunderdome.retro_item i
		WHERE r.id = $1 AND i.id = r.item_id AND i.retro_id = $2 AND r.user_id = $3;`,
		reactionID,
		retroID,
		userID,
	)
	if err := requireChange(result, err, "REACTION_CHANGE_NOT_ALLOWED"); err != nil {
		return nil, err
	}

	items := d.GetRetroItems(retroID)

	return items, nil
}

// requireChangeOr is requireChange for a sentinel error callers can match
func requireChangeOr(result sql.Result, execErr error, refused error) error {
	if err := requireChange(result, execErr, refused.Error()); err != nil {
		if execErr == nil && err.Error() == refused.Error() {
			return refused
		}
		return err
	}

	return nil
}

// RetroFocusGroup has everyone look at the group while the retro is discussing and starts its time over, returning
// when that was
func (d *Service) RetroFocusGroup(ctx context.Context, retroID string, groupID string) (time.Time, error) {
	var phaseTimeStart time.Time

	err := d.DB.QueryRowContext(ctx, `
		UPDATE thunderdome.retro r
		SET focus_group_id = g.id, phase_time_start = NOW(), updated_date = NOW()
		FROM thunderdome.retro_group g
		WHERE r.id = $1 AND g.id = $2 AND g.retro_id = r.id AND r.phase = 'discuss'
		RETURNING r.phase_time_start;`,
		retroID, groupID,
	).Scan(&phaseTimeStart)
	if errors.Is(err, sql.ErrNoRows) {
		return phaseTimeStart, thunderdome.ErrRetroGroupNotDiscussable
	}
	if err != nil {
		return phaseTimeStart, fmt.Errorf("retro focus group query error: %w", err)
	}

	return phaseTimeStart, nil
}

// RetroGroupDiscussed marks a group as talked through, or not, while the retro is discussing
func (d *Service) RetroGroupDiscussed(ctx context.Context, retroID string, groupID string, discussed bool) error {
	result, err := d.DB.ExecContext(ctx, `
		UPDATE thunderdome.retro_group g SET discussed = $3
		FROM thunderdome.retro r
		WHERE g.id = $2 AND g.retro_id = $1 AND r.id = g.retro_id AND r.phase = 'discuss';`,
		retroID, groupID, discussed,
	)
	if err != nil {
		return fmt.Errorf("retro group discussed query error: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("retro group discussed rows affected error: %w", err)
	}
	if rows == 0 {
		return thunderdome.ErrRetroGroupNotDiscussable
	}

	return nil
}
