package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SetItemFlag flags an item as needing attention, with the reason, or changes the reason of a flag it has. Setting the
// reason it has already changes nothing, and so leaves no history.
func (s *Service) SetItemFlag(ctx context.Context, projectID string, itemID string, userID string, reason string,
) (*thunderdome.ItemFlag, error) {
	reason, err := thunderdome.NormalizeItemFlagReason(reason)
	if err != nil {
		return nil, err
	}

	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var before sql.NullString
		if err := tx.QueryRowContext(ctx,
			`SELECT flag_reason FROM thunderdome.project_item WHERE id = $1`, itemID,
		).Scan(&before); err != nil {
			return fmt.Errorf("get item flag error: %w", err)
		}
		if before.Valid && before.String == reason {
			return nil
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item
			SET flag_reason = $2, flagged_at = NOW(), flagged_by = NULLIF($3, '')::uuid, updated_at = NOW()
			WHERE id = $1`, itemID, reason, userID,
		); err != nil {
			return fmt.Errorf("set item flag error: %w", err)
		}

		var from []thunderdome.ItemHistoryValue
		if before.Valid {
			from = []thunderdome.ItemHistoryValue{{Name: before.String}}
		}

		return addHistory(ctx, tx, itemID, userID, thunderdome.ItemHistoryFlag, from,
			[]thunderdome.ItemHistoryValue{{Name: reason}})
	})
	if err != nil {
		return nil, err
	}

	return s.getFlag(ctx, itemID)
}

// ClearItemFlag takes the flag off an item, with the reason for it if there is one, which is written to the history. An
// item that has no flag is left as it is.
func (s *Service) ClearItemFlag(ctx context.Context, projectID string, itemID string, userID string, reason string,
) error {
	reason, err := thunderdome.NormalizeItemFlagReason(reason)
	if err != nil {
		return err
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var before sql.NullString
		err := tx.QueryRowContext(ctx,
			`SELECT flag_reason FROM thunderdome.project_item WHERE id = $1 FOR UPDATE`, itemID,
		).Scan(&before)
		if err != nil {
			return fmt.Errorf("get item flag error: %w", err)
		}
		if !before.Valid {
			return nil
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item
			SET flag_reason = NULL, flagged_at = NULL, flagged_by = NULL, updated_at = NOW() WHERE id = $1`, itemID,
		); err != nil {
			return fmt.Errorf("clear item flag error: %w", err)
		}

		return addHistory(ctx, tx, itemID, userID, thunderdome.ItemHistoryFlagCleared,
			[]thunderdome.ItemHistoryValue{{Name: before.String}}, []thunderdome.ItemHistoryValue{{Name: reason}})
	})
}

func (s *Service) getFlag(ctx context.Context, itemID string) (*thunderdome.ItemFlag, error) {
	var reason sql.NullString
	var at sql.NullTime
	var by sql.NullString
	var name string
	err := s.DB.QueryRowContext(ctx,
		`SELECT i.flag_reason, i.flagged_at, i.flagged_by, COALESCE(u.name, '')
		FROM thunderdome.project_item i LEFT JOIN thunderdome.users u ON u.id = i.flagged_by WHERE i.id = $1`, itemID,
	).Scan(&reason, &at, &by, &name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item flag error: %w", err)
	}
	if !reason.Valid || !at.Valid {
		return nil, nil
	}

	flag := &thunderdome.ItemFlag{Reason: reason.String, FlaggedAt: at.Time, FlaggedByName: name}
	if by.Valid {
		flag.FlaggedBy = &by.String
	}

	return flag, nil
}
