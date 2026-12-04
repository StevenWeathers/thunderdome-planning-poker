package roadmap

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// RecordRoadmapEvent notes what a person did to a roadmap. The oldest events past the limit are dropped.
func (s *Service) RecordRoadmapEvent(ctx context.Context, roadmapID string, userID string, kind string,
	subject string,
) error {
	if len(subject) > thunderdome.RoadmapEventSubjectMaxLength {
		subject = subject[:thunderdome.RoadmapEventSubjectMaxLength]
	}

	if _, err := s.DB.ExecContext(ctx,
		`WITH noted AS (
			INSERT INTO thunderdome.roadmap_event (roadmap_id, kind, subject, created_by)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid) RETURNING id
		)
		DELETE FROM thunderdome.roadmap_event
		WHERE roadmap_id = $1 AND id NOT IN (
			SELECT id FROM thunderdome.roadmap_event WHERE roadmap_id = $1
			ORDER BY created_at DESC, id LIMIT $5 - 1)`,
		roadmapID, kind, subject, userID, thunderdome.RoadmapEventsKept,
	); err != nil {
		return fmt.Errorf("record roadmap event error: %w", err)
	}

	return nil
}

// ListRoadmapEvents gets the latest events of a roadmap, newest first
func (s *Service) ListRoadmapEvents(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
) ([]*thunderdome.RoadmapEvent, error) {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT e.id, e.kind, e.subject, COALESCE(actor.name, ''), e.created_at
		FROM thunderdome.roadmap_event e
		LEFT JOIN thunderdome.users actor ON actor.id = e.created_by
		WHERE e.roadmap_id = $1
		ORDER BY e.created_at DESC, e.id LIMIT $2`, roadmapID, thunderdome.RoadmapEventsLimit)
	if err != nil {
		return nil, fmt.Errorf("list roadmap events error: %w", err)
	}
	defer rows.Close()

	events := make([]*thunderdome.RoadmapEvent, 0)
	for rows.Next() {
		event := &thunderdome.RoadmapEvent{}
		if err := rows.Scan(&event.ID, &event.Kind, &event.Subject, &event.ActorName, &event.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan roadmap event error: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list roadmap events error: %w", err)
	}

	return events, nil
}
