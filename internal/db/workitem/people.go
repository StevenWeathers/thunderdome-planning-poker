package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// reporterCandidates gets who the viewer may name as reporter in the project. Everyone may pick from those with access
// to it. Members of the project's organization, or of its team when it has none, may also pick anyone there. People
// brought in from outside therefore can't look through the organization's names.
func reporterCandidates(ctx context.Context, q querier, projectID string, viewerID string, isAdmin bool,
	search string, onlyID string,
) ([]*thunderdome.ItemAssignee, error) {
	users := make([]*thunderdome.ItemAssignee, 0)

	rows, err := q.QueryContext(ctx,
		`WITH scope AS (
			SELECT p.id AS project_id, p.team_id,
				COALESCE(p.organization_id, t.organization_id, od.organization_id) AS organization_id
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			WHERE p.id = $1
		), owner_users AS (
			SELECT ou.user_id FROM thunderdome.active_organization_user ou, scope s WHERE ou.organization_id = s.organization_id
			UNION
			SELECT tu.user_id FROM thunderdome.active_team_user tu, scope s
			WHERE s.organization_id IS NULL AND tu.team_id = s.team_id
		)
		SELECT `+assigneeColumns+`
		FROM thunderdome.users u
		WHERE (
				($3::boolean OR NULLIF($2::text, '')::uuid IN (SELECT user_id FROM owner_users))
					AND u.id IN (SELECT user_id FROM owner_users)
				OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = $1 AND `+project.VisibleTo("u.id")+`)
			)
			AND NOT `+db.DisabledInProject("$1::uuid", "u.id")+`
			-- strpos has no wildcards for the search to trip over, and only names are searched
			AND ($4::text = '' OR strpos(lower(u.name), lower($4::text)) > 0)
			AND ($5::text = '' OR u.id = NULLIF($5::text, '')::uuid)
		ORDER BY lower(u.name), u.id
		LIMIT $6`,
		projectID, viewerID, isAdmin, search, onlyID, thunderdome.ItemReporterSearchLimit,
	)
	if err != nil {
		return nil, fmt.Errorf("search reporters error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		u := &thunderdome.ItemAssignee{}
		if err := scanAssignee(rows, u); err != nil {
			return nil, fmt.Errorf("scan reporter error: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("search reporters error: %w", err)
	}

	return users, nil
}

// SearchItemReporters finds by name who the user may name as the reporter of the project's items
func (s *Service) SearchItemReporters(ctx context.Context, projectID string, userID string, isAdmin bool,
	search string,
) ([]*thunderdome.ItemAssignee, error) {
	return reporterCandidates(ctx, s.DB, projectID, userID, isAdmin, search, "")
}

// checkReporter confirms whoever is saving may name this reporter, which naming themselves always is
func checkReporter(ctx context.Context, tx *sql.Tx, projectID string, reporterID string,
	input thunderdome.ItemInput,
) error {
	if reporterID == input.ActorID {
		return nil
	}
	found, err := reporterCandidates(ctx, tx, projectID, input.ActorID, input.ActorIsAdmin, "", reporterID)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return thunderdome.ErrItemReporterInvalid
	}

	return nil
}
