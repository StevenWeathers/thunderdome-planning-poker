package project

import (
	"context"
	"fmt"
)

// associate links a session to a project, doing nothing when they are already linked
func (s *Service) associate(ctx context.Context, query string, projectID string, sessionID string) error {
	if _, err := s.DB.ExecContext(ctx, query, sessionID, projectID); err != nil {
		return fmt.Errorf("associate with project error: %w", err)
	}

	return nil
}

// listSessions scans each session linked to a project
func (s *Service) listSessions(ctx context.Context, query string, projectID string, limit int, offset int, scan func(rowScanner) error) error {
	rows, err := s.DB.QueryContext(ctx, query, projectID, limit, offset)
	if err != nil {
		return fmt.Errorf("list project sessions error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("scan project session error: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list project sessions error: %w", err)
	}

	return nil
}
