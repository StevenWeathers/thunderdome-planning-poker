package roadmap

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetRoadmapShare gets the token of a roadmap's share link, empty when it isn't shared, and the admin's lock on
// sharing it, nil when there is none
func (s *Service) GetRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
) (string, *thunderdome.ShareLock, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return "", nil, err
	}

	var token sql.NullString
	var lockedAt sql.NullTime
	var lockReason string
	err = s.DB.QueryRowContext(ctx,
		`SELECT share_token, share_locked_at, share_lock_reason FROM thunderdome.roadmap
		WHERE `+column+` = $1 AND id = $2`, ownerID, roadmapID,
	).Scan(&token, &lockedAt, &lockReason)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, thunderdome.ErrRoadmapNotFound
	}
	if err != nil {
		return "", nil, fmt.Errorf("get roadmap share error: %w", err)
	}

	return token.String, thunderdome.NewShareLock(lockedAt.Time, lockReason), nil
}

// CreateRoadmapShare gives a roadmap a new share link, which replaces any it had
func (s *Service) CreateRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
) (string, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return "", err
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("create roadmap share error: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.roadmap SET share_token = $3
		WHERE `+column+` = $1 AND id = $2 AND share_locked_at IS NULL`, ownerID, roadmapID, token)
	if err != nil {
		return "", fmt.Errorf("create roadmap share error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		if _, lock, lockErr := s.GetRoadmapShare(ctx, scope, roadmapID); lockErr == nil && lock != nil {
			return "", thunderdome.ErrPublicLinkLocked
		}

		return "", errors.Join(thunderdome.ErrRoadmapNotFound, err)
	}

	return token, nil
}

// DeleteRoadmapShare stops sharing a roadmap, so its link no longer works
func (s *Service) DeleteRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.roadmap SET share_token = NULL WHERE `+column+` = $1 AND id = $2`, ownerID, roadmapID)
	if err != nil {
		return fmt.Errorf("delete roadmap share error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrRoadmapNotFound, err)
	}

	return nil
}

// GetSharedRoadmap gets a shared roadmap by its token, as anyone with the link sees it
func (s *Service) GetSharedRoadmap(ctx context.Context, token string) (*thunderdome.SharedRoadmap, error) {
	if len(token) != thunderdome.RoadmapShareTokenLength {
		return nil, thunderdome.ErrRoadmapNotFound
	}

	var id string
	shared := &thunderdome.SharedRoadmap{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT r.id, r.name, r.description,
			COALESCE((SELECT u.health FROM thunderdome.roadmap_update u WHERE u.roadmap_id = r.id
				ORDER BY u.created_at DESC, u.id LIMIT 1), '')
		FROM thunderdome.roadmap r WHERE r.share_token = $1 AND r.share_locked_at IS NULL`, token,
	).Scan(&id, &shared.Name, &shared.Description, &shared.Health)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrRoadmapNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get shared roadmap error: %w", err)
	}

	// listed as a global admin would, to be cut down to what anyone may see
	items, err := s.listItems(ctx, id, thunderdome.ItemViewer{IsAdmin: true}, "")
	if err != nil {
		return nil, err
	}
	shared.Items = make([]*thunderdome.RoadmapItem, 0, len(items))
	for _, item := range items {
		shared.Items = append(shared.Items, &thunderdome.RoadmapItem{
			ID:             item.ID,
			Kind:           item.Kind,
			Position:       item.Position,
			ItemKey:        item.ItemKey,
			Title:          item.Title,
			StartDate:      item.StartDate,
			EndDate:        item.EndDate,
			StatusCategory: item.StatusCategory,
			NotDelivered:   item.NotDelivered,
			Archived:       item.Archived,
			Progress:       item.Progress,
			BlockedBy:      item.BlockedBy,
			Restricted:     true,
		})
	}

	if shared.Health != "" {
		updates, err := s.listUpdates(ctx, id, 1)
		if err != nil {
			return nil, err
		}
		if len(updates) > 0 {
			updates[0].AuthorName = ""
			shared.LatestUpdate = updates[0]
		}
	}

	return shared, nil
}
