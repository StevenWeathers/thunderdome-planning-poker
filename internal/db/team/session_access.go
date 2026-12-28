package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sessionTables are the tables of each kind of session. Only these fixed names are ever put into SQL.
var sessionTables = map[thunderdome.SessionType]struct{ session, facilitator, project, id string }{
	thunderdome.SessionTypePoker:      {"poker", "poker_facilitator", "project_poker", "poker_id"},
	thunderdome.SessionTypeRetro:      {"retro", "retro_facilitator", "project_retro", "retro_id"},
	thunderdome.SessionTypeStoryboard: {"storyboard", "storyboard_facilitator", "project_storyboard", "storyboard_id"},
	thunderdome.SessionTypeSprintReview: {
		"sprint_review", "sprint_review_facilitator", "project_sprint_review", "sprint_review_id",
	},
}

// ViewerSessionScope gets what decides whether the user may take part in a session. It returns nil when nothing could
// stop them: they are a site admin, hold no viewer role anywhere and aren't disabled where the session belongs, or
// the session doesn't exist.
func (d *Service) ViewerSessionScope(ctx context.Context, sessionType thunderdome.SessionType, sessionID string,
	userID string,
) (*thunderdome.SessionScope, error) {
	tables, ok := sessionTables[sessionType]
	if !ok {
		return nil, fmt.Errorf("unknown session type %q", sessionType)
	}

	var scope thunderdome.SessionScope
	var projectIDs []byte
	disabled := db.SessionDisabled(string(sessionType), "s", "$2")

	// nearly everyone has no viewer role, which keeps this cheap enough to run for every session event
	err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(s.team_id::text, ''),
			COALESCE(s.owner_id = $2, FALSE) OR EXISTS (
				SELECT 1 FROM thunderdome.`+tables.facilitator+` f WHERE f.`+tables.id+` = s.id AND f.user_id = $2
			),
			COALESCE((SELECT json_agg(p.project_id) FROM thunderdome.`+tables.project+` p
				WHERE p.`+tables.id+` = s.id), '[]'),
			`+disabled+`, COALESCE(s.join_code, '') <> ''
		FROM thunderdome.`+tables.session+` s
		WHERE s.id = $1
			AND EXISTS (SELECT 1 FROM thunderdome.users u WHERE u.id = $2 AND u.type <> 'ADMIN')
			AND (
				`+disabled+`
				OR EXISTS (SELECT 1 FROM thunderdome.active_team_user WHERE user_id = $2 AND role = 'VIEWER')
				OR EXISTS (SELECT 1 FROM thunderdome.active_department_user WHERE user_id = $2 AND role = 'VIEWER')
				OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user WHERE user_id = $2 AND role = 'VIEWER')
				OR EXISTS (SELECT 1 FROM thunderdome.active_project_user WHERE user_id = $2 AND role = 'VIEWER')
			)`,
		sessionID, userID,
	).Scan(&scope.TeamID, &scope.OwnsSession, &projectIDs, &scope.Disabled, &scope.Private)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get viewer session scope error: %w", err)
	}

	if err := json.Unmarshal(projectIDs, &scope.ProjectIDs); err != nil {
		return nil, fmt.Errorf("decode session projects error: %w", err)
	}

	return &scope, nil
}
