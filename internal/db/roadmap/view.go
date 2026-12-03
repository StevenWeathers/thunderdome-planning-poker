package roadmap

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListRoadmapViews gets the views the user saved of a roadmap, by name
func (s *Service) ListRoadmapViews(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	userID string,
) ([]*thunderdome.RoadmapSavedView, error) {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, name, view, created_at FROM thunderdome.roadmap_view
		WHERE roadmap_id = $1 AND user_id = $2 ORDER BY LOWER(name), id`, roadmapID, userID)
	if err != nil {
		return nil, fmt.Errorf("list roadmap views error: %w", err)
	}
	defer rows.Close()

	views := make([]*thunderdome.RoadmapSavedView, 0)
	for rows.Next() {
		view := &thunderdome.RoadmapSavedView{}
		var settings []byte
		if err := rows.Scan(&view.ID, &view.Name, &settings, &view.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan roadmap view error: %w", err)
		}
		if err := json.Unmarshal(settings, &view.Settings); err != nil {
			return nil, fmt.Errorf("decode roadmap view error: %w", err)
		}
		views = append(views, view)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list roadmap views error: %w", err)
	}

	return views, nil
}

// CreateRoadmapView saves a view of a roadmap for the user. The input must be normalized.
func (s *Service) CreateRoadmapView(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	userID string, input thunderdome.RoadmapSavedViewInput,
) (*thunderdome.RoadmapSavedView, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	settings, err := json.Marshal(input.Settings)
	if err != nil {
		return nil, fmt.Errorf("encode roadmap view error: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create roadmap view error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the roadmap row is locked so that the limit holds for saves at the same time
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.roadmap WHERE `+column+` = $1 AND id = $2 FOR UPDATE`, ownerID, roadmapID,
	).Scan(&locked); errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrRoadmapNotFound
	} else if err != nil {
		return nil, fmt.Errorf("create roadmap view error: %w", err)
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.roadmap_view WHERE roadmap_id = $1 AND user_id = $2`, roadmapID, userID,
	).Scan(&count); err != nil {
		return nil, fmt.Errorf("count roadmap views error: %w", err)
	}
	if count >= thunderdome.RoadmapViewMaxPerUser {
		return nil, thunderdome.ErrRoadmapViewLimitReached
	}

	view := &thunderdome.RoadmapSavedView{Name: input.Name, Settings: input.Settings}
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.roadmap_view (roadmap_id, user_id, name, view) VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`, roadmapID, userID, input.Name, settings,
	).Scan(&view.ID, &view.CreatedAt); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, thunderdome.ErrRoadmapViewExists
		}

		return nil, fmt.Errorf("create roadmap view error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create roadmap view error: %w", err)
	}

	return view, nil
}

// DeleteRoadmapView removes a view the user saved of a roadmap
func (s *Service) DeleteRoadmapView(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	userID string, viewID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.roadmap_view v USING thunderdome.roadmap r
		WHERE v.roadmap_id = r.id AND r.`+column+` = $1 AND r.id = $2 AND v.user_id = $3 AND v.id = $4`,
		ownerID, roadmapID, userID, viewID)
	if err != nil {
		return fmt.Errorf("delete roadmap view error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrRoadmapViewNotFound, err)
	}

	return nil
}
