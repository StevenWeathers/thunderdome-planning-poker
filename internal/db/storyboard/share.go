package storyboard

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetStoryboardShare gets the token of a storyboard's share link, empty when it isn't shared, and the admin's lock
// on sharing it, nil when there is none
func (d *Service) GetStoryboardShare(ctx context.Context, storyboardID string,
) (string, *thunderdome.ShareLock, error) {
	var token sql.NullString
	var lockedAt sql.NullTime
	var lockReason string
	err := d.DB.QueryRowContext(ctx,
		`SELECT share_token, share_locked_at, share_lock_reason FROM thunderdome.storyboard WHERE id = $1`,
		storyboardID,
	).Scan(&token, &lockedAt, &lockReason)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, thunderdome.ErrStoryboardNotFound
	}
	if err != nil {
		return "", nil, fmt.Errorf("get storyboard share error: %w", err)
	}

	return token.String, thunderdome.NewShareLock(lockedAt.Time, lockReason), nil
}

// CreateStoryboardShare gives a storyboard a new share link, which replaces any it had
func (d *Service) CreateStoryboardShare(ctx context.Context, storyboardID string) (string, bool, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", false, fmt.Errorf("create storyboard share error: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	// the row is locked so that of two made together one is seen to replace the other
	var replaced bool
	err := d.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.storyboard s SET share_token = $2
		FROM (SELECT id, share_token FROM thunderdome.storyboard WHERE id = $1 FOR UPDATE) old
		WHERE s.id = old.id AND s.share_locked_at IS NULL
		RETURNING old.share_token IS NOT NULL`,
		storyboardID, token,
	).Scan(&replaced)
	if errors.Is(err, sql.ErrNoRows) {
		if _, lock, lockErr := d.GetStoryboardShare(ctx, storyboardID); lockErr == nil && lock != nil {
			return "", false, thunderdome.ErrPublicLinkLocked
		}

		return "", false, thunderdome.ErrStoryboardNotFound
	}
	if err != nil {
		return "", false, fmt.Errorf("create storyboard share error: %w", err)
	}

	return token, replaced, nil
}

// DeleteStoryboardShare stops sharing a storyboard, reporting whether it had a link
func (d *Service) DeleteStoryboardShare(ctx context.Context, storyboardID string) (bool, error) {
	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard SET share_token = NULL WHERE id = $1 AND share_token IS NOT NULL`, storyboardID)
	if err != nil {
		return false, fmt.Errorf("delete storyboard share error: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete storyboard share error: %w", err)
	}

	return count > 0, nil
}

// GetSharedStoryboard gets a shared storyboard by its token, as anyone with the link sees it
func (d *Service) GetSharedStoryboard(ctx context.Context, token string) (*thunderdome.SharedStoryboard, error) {
	if len(token) != thunderdome.StoryboardShareTokenLength {
		return nil, thunderdome.ErrStoryboardNotFound
	}

	var colorLegend string
	board := &thunderdome.Storyboard{}
	err := d.DB.QueryRowContext(ctx,
		`SELECT id, name, color_legend FROM thunderdome.storyboard WHERE share_token = $1 AND share_locked_at IS NULL`,
		token,
	).Scan(&board.ID, &board.Name, &colorLegend)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrStoryboardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get shared storyboard error: %w", err)
	}
	if err := json.Unmarshal([]byte(colorLegend), &board.ColorLegend); err != nil {
		return nil, fmt.Errorf("get shared storyboard color legend error: %w", err)
	}

	board.Goals = d.GetStoryboardGoals(board.ID)
	board.Personas = d.GetStoryboardPersonas(board.ID)
	if board.Releases, err = d.GetStoryboardReleases(ctx, board.ID); err != nil {
		return nil, err
	}
	if board.Labels, err = d.GetStoryboardLabels(ctx, board.ID); err != nil {
		return nil, err
	}
	if board.Journey, err = d.GetStoryboardJourney(ctx, board.ID); err != nil {
		return nil, err
	}

	var statuses []*thunderdome.ItemLookup
	projectID, err := d.linkedProjectID(ctx, board.ID)
	if err != nil {
		return nil, err
	}
	if projectID != "" && d.ProjectLookups != nil {
		lookups, err := d.ProjectLookups.GetProjectItemLookups(ctx, projectID)
		if err != nil {
			return nil, fmt.Errorf("get shared storyboard statuses error: %w", err)
		}
		statuses = lookups.Statuses
	}

	return thunderdome.NewSharedStoryboard(board, statuses), nil
}
