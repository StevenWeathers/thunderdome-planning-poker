package project

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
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

// GetLinkableSessions retrieves a page of the sessions the user facilitates that aren't on the project yet, newest
// first, optionally limited to names containing the search text. Only these can be linked by the user.
func (s *Service) GetLinkableSessions(ctx context.Context, kind thunderdome.ProjectSessionKind, projectID string, userID string, search string, limit int, offset int) ([]*thunderdome.ProjectSession, int, error) {
	// the kind names the tables, so only known values may reach the query
	// what keeps a session off the list: being on the project already, or for a sprint already having one
	linked := "l.project_id = $1"
	switch kind {
	case thunderdome.ProjectSessionPoker, thunderdome.ProjectSessionRetro, thunderdome.ProjectSessionStoryboard:
	case thunderdome.ProjectSessionSprintlessRetro:
		// the project is named in every case, as the query is given it
		kind, linked = thunderdome.ProjectSessionRetro, "l.sprint_id IS NOT NULL AND $1::uuid IS NOT NULL"
	default:
		return nil, 0, fmt.Errorf("unknown project session kind %q", kind)
	}

	from := fmt.Sprintf(`FROM thunderdome.%[1]s s
		JOIN thunderdome.%[1]s_facilitator f ON f.%[1]s_id = s.id AND f.user_id = $2
		WHERE NOT EXISTS (
			SELECT 1 FROM thunderdome.project_%[1]s l WHERE l.%[1]s_id = s.id AND %[2]s
		) AND ($3::text = '' OR STRPOS(LOWER(s.name), LOWER($3::text)) > 0)
		AND NOT `, kind, linked) + db.SessionDisabled(string(kind), "s", "$2")

	sessions := make([]*thunderdome.ProjectSession, 0)
	var count int

	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+from, projectID, userID, search).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count linkable sessions error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT s.id, s.name `+from+` ORDER BY s.created_date DESC, s.id LIMIT $4 OFFSET $5`,
		projectID, userID, search, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list linkable sessions error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		session := &thunderdome.ProjectSession{}
		if err := rows.Scan(&session.ID, &session.Name); err != nil {
			return nil, 0, fmt.Errorf("scan linkable session error: %w", err)
		}
		sessions = append(sessions, session)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list linkable sessions error: %w", err)
	}

	return sessions, count, nil
}
