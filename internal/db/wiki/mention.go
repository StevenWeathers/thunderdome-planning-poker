package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Mentionable gets the people who can be mentioned in a wiki: those who can read it, up to a limit. It goes by the
// owner, as a wiki isn't made until something is written in it.
func (s *Service) Mentionable(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.WikiMentionable, error) {
	// those with any tie to the owner, which is then narrowed to the ones who can read
	rows, err := s.DB.QueryContext(ctx,
		`WITH r AS (
			SELECT NULLIF($1, '')::uuid AS project_id, NULLIF($2, '')::uuid AS team_id,
				NULLIF($3, '')::uuid AS department_id, NULLIF($4, '')::uuid AS organization_id
		), teams AS (
			SELECT team_id AS id FROM r
			UNION SELECT p.team_id FROM r JOIN thunderdome.project p ON p.id = r.project_id
			UNION SELECT pt.team_id FROM r JOIN thunderdome.project_team pt ON pt.project_id = r.project_id
		), departments AS (
			SELECT department_id AS id FROM r
			UNION SELECT p.department_id FROM r JOIN thunderdome.project p ON p.id = r.project_id
			UNION SELECT t.department_id FROM teams JOIN thunderdome.team t ON t.id = teams.id
		), organizations AS (
			SELECT organization_id AS id FROM r
			UNION SELECT p.organization_id FROM r JOIN thunderdome.project p ON p.id = r.project_id
			UNION SELECT t.organization_id FROM teams JOIN thunderdome.team t ON t.id = teams.id
			UNION SELECT od.organization_id FROM departments d JOIN thunderdome.organization_department od ON od.id = d.id
		), candidates AS (
			SELECT pu.user_id FROM r JOIN thunderdome.active_project_user pu ON pu.project_id = r.project_id
			UNION SELECT tu.user_id FROM teams JOIN thunderdome.active_team_user tu ON tu.team_id = teams.id
			UNION SELECT du.user_id FROM departments d JOIN thunderdome.active_department_user du ON du.department_id = d.id
			UNION SELECT ou.user_id FROM organizations o
				JOIN thunderdome.active_organization_user ou ON ou.organization_id = o.id
		)
		SELECT u.id, u.name FROM r CROSS JOIN candidates c JOIN thunderdome.users u ON u.id = c.user_id
		WHERE u.type <> 'GUEST' AND u.disabled IS NOT TRUE AND `+notification.OwnerReader("u.id")+`
		ORDER BY u.name, u.id LIMIT $5`,
		scope.ProjectID, scope.TeamID, scope.DepartmentID, scope.OrganizationID, thunderdome.WikiMentionableMax,
	)
	if err != nil {
		return nil, fmt.Errorf("get wiki mentionable error: %w", err)
	}
	defer rows.Close()

	people := make([]*thunderdome.WikiMentionable, 0)
	for rows.Next() {
		person := &thunderdome.WikiMentionable{}
		if err := rows.Scan(&person.ID, &person.Name); err != nil {
			return nil, fmt.Errorf("scan wiki mentionable error: %w", err)
		}
		people = append(people, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki mentionable rows error: %w", err)
	}

	return people, nil
}

// notifyMentioned tells the people a save mentioned that the version before it didn't, and gets who they are. The page
// is saved by then, so a failure is logged rather than returned.
func (s *Service) notifyMentioned(ctx context.Context, pageID string, actorID string, version int, body string,
) []string {
	mentioned := notification.Mentioned(body, thunderdome.WikiMaxMentions)
	if len(mentioned) == 0 {
		return nil
	}
	told, err := s.sendMentioned(ctx, pageID, actorID, version, mentioned)
	if err != nil {
		s.Logger.Ctx(ctx).Error("notify wiki mentions error", zap.Error(err), zap.String("wiki_page_id", pageID))
	}

	return told
}

func (s *Service) sendMentioned(ctx context.Context, pageID string, actorID string, version int,
	mentioned []string,
) ([]string, error) {
	var before string
	err := s.DB.QueryRowContext(ctx,
		`SELECT body_html FROM thunderdome.wiki_page_version WHERE page_id = $1 AND version = $2`, pageID, version-1,
	).Scan(&before)
	// a new page has none before it
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get previous wiki page version error: %w", err)
	}
	mentioned = notification.Without(mentioned, notification.Mentioned(before, thunderdome.WikiMaxMentions))
	if len(mentioned) == 0 {
		return nil, nil
	}
	s.autoWatch(ctx, pageID, mentioned)

	notice, err := s.pageNotice(ctx, pageID)
	if err != nil {
		return nil, err
	}
	notice.Type, notice.ActorID = thunderdome.NotificationTypeWikiMentioned, actorID

	return mentioned, notification.Notify(ctx, s.DB, notice, mentioned)
}

// pageNotice is a notification about a page, its type and actor left to be filled. It carries the page's owner and
// everything above it, which say where the page is in the app.
func (s *Service) pageNotice(ctx context.Context, pageID string) (notification.Notice, error) {
	var title, projectID, teamID, departmentID, organizationID string
	if err := s.DB.QueryRowContext(ctx,
		`SELECT p.title, COALESCE(w.project_id::text, ''), COALESCE(w.team_id::text, ''),
			COALESCE(w.department_id::text, t.department_id::text, ''),
			COALESCE(w.organization_id::text, od.organization_id::text, t.organization_id::text, td.organization_id::text, '')
		FROM thunderdome.wiki_page p
		JOIN thunderdome.wiki w ON w.id = p.wiki_id
		LEFT JOIN thunderdome.team t ON t.id = w.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = w.department_id
		LEFT JOIN thunderdome.organization_department td ON td.id = t.department_id
		WHERE p.id = $1`, pageID,
	).Scan(&title, &projectID, &teamID, &departmentID, &organizationID); err != nil {
		return notification.Notice{}, fmt.Errorf("get mentioning wiki page error: %w", err)
	}

	data := map[string]string{"name": title}
	for key, value := range map[string]string{
		"projectId": projectID, "teamId": teamID, "departmentId": departmentID, "organizationId": organizationID,
	} {
		if value != "" {
			data[key] = value
		}
	}

	return notification.Notice{ReferenceID: pageID, Data: data}, nil
}
