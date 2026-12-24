package diagram

import (
	"context"
	"fmt"
	"strconv"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsDiagramWatched gets whether the user is told of new versions of a project's diagram
func (s *Service) IsDiagramWatched(ctx context.Context, projectID string, diagramID string,
	userID string) (bool, error) {
	if _, err := s.GetDiagram(ctx, projectID, diagramID); err != nil {
		return false, err
	}

	var watching bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.diagram_watcher WHERE diagram_id = $1 AND user_id = $2)`,
		diagramID, userID,
	).Scan(&watching); err != nil {
		return false, fmt.Errorf("get diagram watch error: %w", err)
	}

	return watching, nil
}

// SetDiagramWatch starts or stops telling the user of new versions of a project's diagram
func (s *Service) SetDiagramWatch(ctx context.Context, projectID string, diagramID string, userID string,
	watching bool) error {
	if _, err := s.GetDiagram(ctx, projectID, diagramID); err != nil {
		return err
	}

	query := `DELETE FROM thunderdome.diagram_watcher WHERE diagram_id = $1 AND user_id = $2`
	if watching {
		query = `INSERT INTO thunderdome.diagram_watcher (diagram_id, user_id) VALUES ($1, $2)
			ON CONFLICT (diagram_id, user_id) DO NOTHING`
	}
	if _, err := s.DB.ExecContext(ctx, query, diagramID, userID); err != nil {
		return fmt.Errorf("set diagram watch error: %w", err)
	}

	return nil
}

// tellWatchers tells those watching a diagram of a version of it, never the one who published it. The version is saved
// by then, so a failure is logged rather than returned.
func (s *Service) tellWatchers(ctx context.Context, diagramID string, actorID string, version int) {
	ctx = context.WithoutCancel(ctx)
	err := func() error {
		var ids []string
		rows, err := s.DB.QueryContext(ctx,
			`SELECT user_id FROM thunderdome.diagram_watcher WHERE diagram_id = $1`, diagramID)
		if err != nil {
			return fmt.Errorf("list diagram watchers error: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return fmt.Errorf("scan diagram watcher error: %w", err)
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("list diagram watchers error: %w", err)
		}

		return notification.Notify(ctx, s.DB, notification.Notice{
			Type:        thunderdome.NotificationTypeDiagramPublished,
			ReferenceID: diagramID,
			ActorID:     actorID,
			Data:        map[string]string{"version": strconv.Itoa(version)},
		}, ids)
	}()
	if err != nil {
		s.Logger.Ctx(ctx).Error("notify diagram watchers error", zap.Error(err), zap.String("diagram_id", diagramID))
	}
}
