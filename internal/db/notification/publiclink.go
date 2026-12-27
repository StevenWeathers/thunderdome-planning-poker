package notification

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// publicLinkManagers selects the users who manage the public sharing of what has the ID given by an SQL expression,
// while it is locked: the admins of a wiki page's or roadmap's owner, or for a storyboard, its team admins with the
// owner and facilitators, who on a team board must be on the team or administer it. When there are none, the admins of
// the organization and department above are. A project's and its feedback portal's are its own admins and those of
// the organization, department or team that owns it.
func publicLinkManagers(id string) string {
	return `WITH owned AS (
			SELECT c.project_id, COALESCE(c.team_id, pj.team_id) AS team_id,
				COALESCE(c.department_id, pj.department_id) AS department_id,
				COALESCE(c.organization_id, pj.organization_id) AS organization_id
			FROM (
				SELECT w.project_id, w.team_id, w.department_id, w.organization_id
				FROM thunderdome.wiki_page p JOIN thunderdome.wiki w ON w.id = p.wiki_id
				WHERE p.id = ` + id + ` AND p.share_locked_at IS NOT NULL
				UNION ALL
				SELECT rm.project_id, rm.team_id, rm.department_id, rm.organization_id
				FROM thunderdome.roadmap rm WHERE rm.id = ` + id + ` AND rm.share_locked_at IS NOT NULL
				UNION ALL
				SELECT dg.project_id, dg.team_id, dg.department_id, dg.organization_id
				FROM thunderdome.diagram dg WHERE dg.id = ` + id + ` AND dg.share_locked_at IS NOT NULL
				UNION ALL
				SELECT sk.project_id, sk.team_id, sk.department_id, sk.organization_id
				FROM thunderdome.sketchboard sk WHERE sk.id = ` + id + ` AND sk.share_locked_at IS NOT NULL
				UNION ALL
				SELECT fp.project_id, NULL, NULL, NULL
				FROM thunderdome.feedback_portal fp
				WHERE fp.project_id = ` + id + ` AND fp.share_locked_at IS NOT NULL
				UNION ALL
				SELECT NULL, sb.team_id, NULL, NULL
				FROM thunderdome.storyboard sb WHERE sb.id = ` + id + ` AND sb.share_locked_at IS NOT NULL
			) c
			LEFT JOIN thunderdome.project pj ON pj.id = c.project_id
		), direct AS (
			SELECT pu.user_id FROM owned JOIN thunderdome.active_project_user pu
				ON pu.project_id = owned.project_id AND pu.role = 'ADMIN'
			UNION SELECT tu.user_id FROM owned JOIN thunderdome.active_team_user tu
				ON tu.team_id = owned.team_id AND tu.role = 'ADMIN'
			UNION SELECT du.user_id FROM owned JOIN thunderdome.active_department_user du
				ON du.department_id = owned.department_id AND du.role = 'ADMIN'
			UNION SELECT ou.user_id FROM owned JOIN thunderdome.active_organization_user ou
				ON ou.organization_id = owned.organization_id AND ou.role = 'ADMIN'
		), above AS (
			SELECT du.user_id FROM owned JOIN thunderdome.team t ON t.id = owned.team_id
				JOIN thunderdome.active_department_user du ON du.department_id = t.department_id AND du.role = 'ADMIN'
			UNION SELECT ou.user_id FROM owned
				LEFT JOIN thunderdome.team t ON t.id = owned.team_id
				LEFT JOIN thunderdome.organization_department d
					ON d.id = COALESCE(t.department_id, owned.department_id)
				JOIN thunderdome.active_organization_user ou
					ON ou.organization_id = COALESCE(t.organization_id, d.organization_id) AND ou.role = 'ADMIN'
		), board AS (
			SELECT id, owner_id, team_id FROM thunderdome.storyboard
			WHERE id = ` + id + ` AND share_locked_at IS NOT NULL
		)
		, keeper AS (
			SELECT m.user_id FROM (
				SELECT id AS storyboard_id, owner_id AS user_id FROM board
				UNION SELECT f.storyboard_id, f.user_id FROM thunderdome.storyboard_facilitator f
					JOIN board ON board.id = f.storyboard_id
			) m JOIN board ON board.id = m.storyboard_id
			WHERE board.team_id IS NULL OR m.user_id IN (SELECT user_id FROM above) OR EXISTS (
				SELECT 1 FROM thunderdome.active_team_user tu
				WHERE tu.team_id = board.team_id AND tu.user_id = m.user_id)
		)
		SELECT user_id FROM direct
		UNION SELECT user_id FROM keeper
		UNION SELECT user_id FROM above
			WHERE NOT EXISTS (SELECT 1 FROM direct) AND NOT EXISTS (SELECT 1 FROM keeper)`
}

// NotifyPublicLinkLocked tells those who manage something that an admin locked public sharing of it, except the admin.
// It returns its name and those told, for them to be emailed.
func (s *Service) NotifyPublicLinkLocked(ctx context.Context, linkType string, id string, actorID string,
) (*thunderdome.PublicLinkNotice, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH item AS (
			SELECT p.id, p.title::text AS name, p.share_lock_reason AS reason, w.project_id
			FROM thunderdome.wiki_page p JOIN thunderdome.wiki w ON w.id = p.wiki_id
			WHERE $2::text = '`+thunderdome.PublicLinkWikiPage+`' AND p.id = $1 AND p.share_locked_at IS NOT NULL
			UNION ALL
			SELECT id, COALESCE(name, '')::text, share_lock_reason, NULL::uuid FROM thunderdome.storyboard
			WHERE $2::text = '`+thunderdome.PublicLinkStoryboard+`' AND id = $1 AND share_locked_at IS NOT NULL
			UNION ALL
			SELECT id, name::text, share_lock_reason, project_id FROM thunderdome.roadmap
			WHERE $2::text = '`+thunderdome.PublicLinkRoadmap+`' AND id = $1 AND share_locked_at IS NOT NULL
			UNION ALL
			SELECT id, name::text, share_lock_reason, project_id FROM thunderdome.diagram
			WHERE $2::text = '`+thunderdome.PublicLinkDiagram+`' AND id = $1 AND share_locked_at IS NOT NULL
			UNION ALL
			SELECT id, name::text, share_lock_reason, project_id FROM thunderdome.sketchboard
			WHERE $2::text = '`+thunderdome.PublicLinkSketchboard+`' AND id = $1 AND share_locked_at IS NOT NULL
			UNION ALL
			SELECT pj.id, pj.name::text, fp.share_lock_reason, pj.id
			FROM thunderdome.feedback_portal fp JOIN thunderdome.project pj ON pj.id = fp.project_id
			WHERE $2::text = '`+thunderdome.PublicLinkFeedbackPortal+`' AND pj.id = $1 AND fp.share_locked_at IS NOT NULL
		), recipient AS (
			SELECT u.id, u.name, CASE WHEN u.verified THEN COALESCE(u.email, '') ELSE '' END AS email
			FROM thunderdome.users u
			WHERE u.id IN (`+publicLinkManagers("$1::uuid")+`)
				AND u.disabled IS NOT TRUE AND u.type <> 'GUEST' AND u.id IS DISTINCT FROM NULLIF($3::text, '')::uuid
		), told AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
			SELECT recipient.id, $4::text, item.id, jsonb_strip_nulls(jsonb_build_object(
				'name', item.name, 'itemType', $2::text, 'reason', item.reason, 'projectId', item.project_id))
			FROM recipient, item
			-- being locked again is news again
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL
		)
		SELECT item.name, recipient.id, recipient.name, recipient.email FROM item, recipient`,
		id, linkType, actorID, thunderdome.NotificationTypePublicLinkLocked,
	)
	if err != nil {
		return nil, fmt.Errorf("notify public link locked error: %w", err)
	}
	defer rows.Close()

	notice := &thunderdome.PublicLinkNotice{Recipients: make([]*thunderdome.User, 0)}
	for rows.Next() {
		u := &thunderdome.User{}
		if err := rows.Scan(&notice.Name, &u.ID, &u.Name, &u.Email); err != nil {
			return nil, fmt.Errorf("scan public link locked recipient error: %w", err)
		}
		notice.Recipients = append(notice.Recipients, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("notify public link locked error: %w", err)
	}

	return notice, nil
}
