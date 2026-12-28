// Package notification provides the user notification data service
package notification

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the user notification data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// roadmapAdmins selects who administers the owner of the roadmap `r`: those who can post its status updates
const roadmapAdmins = `SELECT pu.user_id FROM thunderdome.active_project_user pu
		WHERE pu.project_id = r.project_id AND pu.role = 'ADMIN'
	UNION SELECT tu.user_id FROM thunderdome.active_team_user tu
		WHERE tu.team_id = r.team_id AND tu.role = 'ADMIN'
	UNION SELECT du.user_id FROM thunderdome.active_department_user du
		WHERE du.department_id = r.department_id AND du.role = 'ADMIN'
	UNION SELECT ou.user_id FROM thunderdome.active_organization_user ou
		WHERE ou.organization_id = r.organization_id AND ou.role = 'ADMIN'`

// OwnerReader is the condition that the user, named by an SQL expression, can see the owner of `r`: a roadmap or a
// wiki, or anything else with the owner ID columns of those
func OwnerReader(user string) string {
	return `(EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id AND ` + project.VisibleTo(user) + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = r.team_id AND tu.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = r.team_id AND (
				EXISTS (SELECT 1 FROM thunderdome.active_department_user du
					WHERE du.department_id = t.department_id AND du.role = 'ADMIN' AND du.user_id = ` + user + `)
				OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
					WHERE ou.organization_id = COALESCE(t.organization_id, od.organization_id) AND ou.role = 'ADMIN'
						AND ou.user_id = ` + user + `)))
		OR EXISTS (SELECT 1 FROM thunderdome.active_department_user du
			WHERE du.department_id = r.department_id AND du.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.organization_department od
			JOIN thunderdome.active_organization_user ou ON ou.organization_id = od.organization_id AND ou.role = 'ADMIN'
			WHERE od.id = r.department_id AND ou.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
			WHERE ou.organization_id = r.organization_id AND ou.user_id = ` + user + `))`
}

// GetUserNotifications gets the user's newest notifications that haven't been dismissed or expired.
// An invite notification is only listed while the invite is still pending for the user's email, so that accepting,
// rejecting, revoking and deleting what the invite is for need no handling of their own.
// It expires along with the invite.
// Being added to a team is listed only while the user is still on it.
// With includeInvites false no invite is listed. With includeProjects false nothing about projects is.
// Work item notifications are listed only while the item exists and the user can open its project, and are given the
// item's current key and title.
// Roadmap notifications are listed only while the roadmap exists and the user can still see it, and are given the
// roadmap's current name.
// Support ticket notifications are listed only while the user is an admin and the ticket exists,
// and an assignment only while the ticket is still assigned to them.
func (s *Service) GetUserNotifications(
	ctx context.Context, userID string, includeInvites bool, includeProjects bool,
) ([]*thunderdome.Notification, error) {
	notifications := make([]*thunderdome.Notification, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT n.id, n.type, n.reference_id, n.data || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object(
					'name', i.item_key || ' ' || i.title, 'projectId', i.project_id, 'actor', actor.name))
				FROM thunderdome.project_item i
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE i.id = n.reference_id AND n.type = ANY($12::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', r.name, 'actor', actor.name))
				FROM thunderdome.roadmap r
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE r.id = n.reference_id AND n.type = $13
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', sb.name, 'actor', actor.name))
				FROM thunderdome.storyboard sb
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE sb.id = n.reference_id AND n.type = ANY($14::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', tm.name, 'actor', actor.name))
				FROM thunderdome.team tm
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE tm.id = n.reference_id AND n.type = ANY($15::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', rt.name, 'actor', actor.name))
				FROM thunderdome.retro rt
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE rt.id = n.reference_id AND n.type = ANY($16::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', pj.name, 'projectId', pj.id, 'actor', actor.name))
				FROM thunderdome.project pj
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE pj.id = n.reference_id AND n.type = ANY($17::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', wp.title, 'actor', actor.name))
				FROM thunderdome.wiki_page wp
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE wp.id = n.reference_id AND n.type = ANY($18::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', wq.title, 'actor', actor.name))
				FROM thunderdome.wiki_question wq
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE wq.id = n.reference_id AND n.type = ANY($19::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('actor', actor.name))
				FROM thunderdome.users actor
				WHERE actor.id = NULLIF(n.data->>'actorId', '')::uuid AND n.type IN ($23, $24, $25)
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', dg.name, 'projectId', dg.project_id,
					'teamId', dg.team_id, 'departmentId', dg.department_id,
					'organizationId', COALESCE(dg.organization_id, dgd.organization_id), 'actor', actor.name))
				FROM thunderdome.diagram dg
				LEFT JOIN thunderdome.organization_department dgd ON dgd.id = dg.department_id
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE dg.id = n.reference_id AND n.type = ANY($34::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', skb.name, 'projectId', skb.project_id,
					'teamId', skb.team_id, 'departmentId', skb.department_id,
					'organizationId', COALESCE(skb.organization_id, od.organization_id), 'actor', actor.name))
				FROM thunderdome.sketchboard skb
				LEFT JOIN thunderdome.organization_department od ON od.id = skb.department_id
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE skb.id = n.reference_id AND n.type = ANY($35::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', rk.title, 'projectId', rk.project_id,
					'teamId', rk.team_id, 'departmentId', COALESCE(rk.department_id, rkt.department_id),
					'organizationId', COALESCE(rk.organization_id, rkt.organization_id, rkd.organization_id),
					'actor', actor.name))
				FROM thunderdome.risk rk
				LEFT JOIN thunderdome.team rkt ON rkt.id = rk.team_id
				LEFT JOIN thunderdome.organization_department rkd ON rkd.id = COALESCE(rk.department_id, rkt.department_id)
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE rk.id = n.reference_id AND n.type = ANY($36::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('name', sr.name, 'actor', actor.name))
				FROM thunderdome.sprint_review sr
				LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(n.data->>'actorId', '')::uuid
				WHERE sr.id = n.reference_id AND n.type = ANY($37::text[])
			), '{}') || COALESCE((
				SELECT jsonb_strip_nulls(jsonb_build_object('actor', actor.name))
				FROM thunderdome.users actor
				WHERE actor.id = NULLIF(n.data->>'actorId', '')::uuid AND n.type = $38
			), '{}'), n.read_date IS NOT NULL, n.created_date, n.expire_date
		FROM thunderdome.notification n
		JOIN thunderdome.users u ON u.id = n.user_id
		WHERE n.user_id = $1 AND n.dismissed_date IS NULL
			AND n.expire_date > CURRENT_TIMESTAMP
			AND CASE
			WHEN n.type = ANY($12::text[]) THEN $3::boolean AND `+itemAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($14::text[]) THEN `+storyboardAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($15::text[]) THEN `+checkinAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($16::text[]) THEN `+retroAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($17::text[]) THEN $3::boolean AND `+projectAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($18::text[]) THEN ($3::boolean OR NOT EXISTS (
					SELECT 1 FROM thunderdome.wiki_page wp JOIN thunderdome.wiki w ON w.id = wp.wiki_id
					WHERE wp.id = n.reference_id AND w.project_id IS NOT NULL))
				AND `+wikiNoticeAudience("n.type", "u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($19::text[]) THEN ($3::boolean OR NOT EXISTS (
					SELECT 1 FROM thunderdome.wiki_question wq JOIN thunderdome.wiki w ON w.id = wq.wiki_id
					WHERE wq.id = n.reference_id AND w.project_id IS NOT NULL))
				AND `+wikiQuestionAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($34::text[]) THEN ($3::boolean OR NOT EXISTS (
					SELECT 1 FROM thunderdome.diagram dg WHERE dg.id = n.reference_id AND dg.project_id IS NOT NULL))
				AND `+diagramAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($35::text[]) THEN ($3::boolean OR NOT EXISTS (
					SELECT 1 FROM thunderdome.sketchboard skb WHERE skb.id = n.reference_id AND skb.project_id IS NOT NULL))
				AND `+sketchboardAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($36::text[]) THEN ($3::boolean OR NOT EXISTS (
					SELECT 1 FROM thunderdome.risk rk WHERE rk.id = n.reference_id AND rk.project_id IS NOT NULL))
				AND `+riskAudience("u", "n.user_id", "n.reference_id")+`
			WHEN n.type = ANY($37::text[]) THEN `+sprintReviewAudience("u", "n.user_id", "n.reference_id")+`
			-- a case of a run stays listed while it is the user's
			WHEN n.type = $38 THEN $3::boolean AND `+testRunAudience("u", "n.user_id", "n.reference_id")+`
				AND EXISTS (SELECT 1 FROM thunderdome.test_run_case rc
					WHERE rc.run_id = n.reference_id AND rc.case_id = n.target_id AND rc.assignee_id = n.user_id)
			WHEN n.type = ANY($22::text[]) THEN EXISTS (
				SELECT 1 FROM thunderdome.active_organization_user ou
				JOIN thunderdome.organization o ON o.id = ou.organization_id
				WHERE ou.organization_id = n.reference_id AND ou.user_id = n.user_id AND o.profiles_enabled)
			-- a reminder of reviews lasts while there is one in the cycle left to write
			WHEN n.type = ANY($26::text[]) THEN EXISTS (
				SELECT 1 FROM thunderdome.review_pairing p
				JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
				WHERE c.id = n.reference_id AND p.reviewer_id = n.user_id AND p.submitted_date IS NULL
					AND c.closed_date IS NULL AND `+db.ReviewWriterCurrent("c", "n.user_id")+`)
			-- named peers await their lead until approved or turned down
			WHEN n.type = ANY($27::text[]) THEN EXISTS (
				SELECT 1 FROM thunderdome.review_peer_nomination m
				JOIN thunderdome.review_cycle c ON c.id = m.cycle_id
				WHERE c.id = n.reference_id AND c.closed_date IS NULL
					AND `+db.ReviewPeerApprover("c", "n.user_id", "m.subject_id")+`
					AND `+db.ReviewPeerPending("c", "m.subject_id", "m.peer_id")+`)
			WHEN n.type = ANY($28::text[]) THEN EXISTS (
				SELECT 1 FROM thunderdome.review_cycle c
				JOIN thunderdome.review_pairing p ON p.cycle_id = c.id
				WHERE c.id = n.reference_id AND NOT `+db.ReviewShared("c", "p.subject_id")+`
					AND `+db.ReviewSharer("c", "n.user_id", "p.subject_id")+`)
			WHEN n.type = ANY($29::text[]) THEN EXISTS (
				SELECT 1 FROM thunderdome.review_cycle c
				WHERE c.id = n.reference_id AND `+db.ReviewWriterCurrent("c", "n.user_id")+`
					AND `+db.ReviewShared("c", "n.user_id")+`)
			ELSE CASE n.type
			WHEN $5 THEN $2::boolean AND EXISTS (
				SELECT 1 FROM thunderdome.organization_user_invite i
				WHERE i.invite_id = n.reference_id AND LOWER(i.email) = LOWER(u.email))
			WHEN $6 THEN $2::boolean AND EXISTS (
				SELECT 1 FROM thunderdome.department_user_invite i
				WHERE i.invite_id = n.reference_id AND LOWER(i.email) = LOWER(u.email))
			WHEN $7 THEN $2::boolean AND EXISTS (
				SELECT 1 FROM thunderdome.team_user_invite i
				WHERE i.invite_id = n.reference_id AND LOWER(i.email) = LOWER(u.email))
			WHEN $8 THEN $2::boolean AND $3::boolean AND EXISTS (
				SELECT 1 FROM thunderdome.project_user_invite i
				WHERE i.invite_id = n.reference_id AND LOWER(i.email) = LOWER(u.email))
			WHEN $9 THEN EXISTS (
				SELECT 1 FROM thunderdome.active_team_user tu
				WHERE tu.team_id = n.reference_id AND tu.user_id = n.user_id)
			WHEN $10 THEN u.type = 'ADMIN' AND EXISTS (
				SELECT 1 FROM thunderdome.support_ticket st
				WHERE st.id = n.reference_id)
			WHEN $11 THEN u.type = 'ADMIN' AND EXISTS (
				SELECT 1 FROM thunderdome.support_ticket st
				WHERE st.id = n.reference_id AND st.assigned_to = n.user_id)
			WHEN $30 THEN u.type = 'ADMIN' AND EXISTS (
				SELECT 1 FROM thunderdome.support_ticket st
				WHERE st.id = n.reference_id)
			WHEN $13 THEN $3::boolean AND EXISTS (
				SELECT 1 FROM thunderdome.roadmap r
				WHERE r.id = n.reference_id AND (u.type = 'ADMIN' OR n.user_id IN (`+roadmapAdmins+`)
					OR `+OwnerReader("n.user_id")+`))
			WHEN $20 THEN EXISTS (
				SELECT 1 FROM thunderdome.active_organization_user ou
				JOIN thunderdome.organization o ON o.id = ou.organization_id
				WHERE ou.organization_id = n.reference_id AND ou.user_id = n.user_id AND o.structure_enabled)
			WHEN $21 THEN EXISTS (
				SELECT 1 FROM thunderdome.active_organization_user ou
				JOIN thunderdome.organization o ON o.id = ou.organization_id
				WHERE ou.organization_id = n.reference_id AND ou.user_id = n.user_id AND o.structure_enabled
					AND ou.role = 'ADMIN')
			WHEN $23 THEN EXISTS (
				SELECT 1 FROM thunderdome.private_feedback f WHERE f.id = n.reference_id AND f.recipient_id = n.user_id
					AND `+db.AboutFeedbackCurrent("f", "n.user_id")+`)
			WHEN $24 THEN EXISTS (
				SELECT 1 FROM thunderdome.private_feedback_request fr
				WHERE fr.id = n.reference_id AND fr.responder_id = n.user_id
					AND `+db.AboutFeedbackCurrent("fr", "fr.requester_id")+`)
			WHEN $25 THEN EXISTS (
				SELECT 1 FROM thunderdome.private_feedback f
				WHERE f.id = n.reference_id AND `+db.SharedFeedbackCurrent("f", "n.user_id")+`)
			WHEN $31 THEN EXISTS (
				SELECT 1 FROM thunderdome.support_ticket st
				WHERE st.id = n.reference_id AND st.user_id = n.user_id)
			WHEN $32 THEN EXISTS (
				SELECT 1 FROM thunderdome.support_ticket st
				WHERE st.id = n.reference_id AND st.user_id = n.user_id)
			-- lasts while sharing is locked and the user still manages it
			WHEN $33 THEN ($3::boolean OR NOT n.data ? 'projectId')
				AND n.user_id IN (`+publicLinkManagers("n.reference_id")+`)
			ELSE TRUE
			END
			END
		ORDER BY n.created_date DESC
		LIMIT $4`,
		userID, includeInvites, includeProjects, thunderdome.NotificationLimit,
		thunderdome.NotificationTypeOrganizationInvite,
		thunderdome.NotificationTypeDepartmentInvite,
		thunderdome.NotificationTypeTeamInvite,
		thunderdome.NotificationTypeProjectInvite,
		thunderdome.NotificationTypeTeamAdded,
		thunderdome.NotificationTypeSupportTicketNew,
		thunderdome.NotificationTypeSupportTicketAssigned,
		thunderdome.ItemNotificationTypes, thunderdome.NotificationTypeRoadmapHealth, thunderdome.StoryboardNotificationTypes,
		thunderdome.TeamNotificationTypes, thunderdome.RetroNotificationTypes, thunderdome.ProjectNotificationTypes,
		thunderdome.WikiNotificationTypes, thunderdome.WikiQuestionNotificationTypes,
		thunderdome.NotificationTypeOrgReportingChanged, thunderdome.NotificationTypeOrgReportsUnassigned,
		[]string{thunderdome.NotificationTypeOrgProfileRemoved, thunderdome.NotificationTypeOrgProfileReview,
			thunderdome.NotificationTypeOrgSkillRejected, thunderdome.NotificationTypeOrgCredentialAdded,
			thunderdome.NotificationTypeOrgCredentialRemoved, thunderdome.NotificationTypeOrgCredentialChanged,
			thunderdome.NotificationTypeOrgCredentialExpiring},
		thunderdome.NotificationTypePrivateFeedbackReceived, thunderdome.NotificationTypePrivateFeedbackRequested,
		thunderdome.NotificationTypePrivateFeedbackShared,
		[]string{thunderdome.NotificationTypeReviewDue, thunderdome.NotificationTypeReviewOverdue,
			thunderdome.NotificationTypeReviewReopened},
		[]string{thunderdome.NotificationTypeReviewPeers},
		[]string{thunderdome.NotificationTypeReviewToShare},
		[]string{thunderdome.NotificationTypeReviewShared},
		thunderdome.NotificationTypeSupportTicketReply,
		thunderdome.NotificationTypeSupportTicketAnswered,
		thunderdome.NotificationTypeSupportTicketResolved,
		thunderdome.NotificationTypePublicLinkLocked,
		thunderdome.DiagramNotificationTypes, thunderdome.SketchboardNotificationTypes, thunderdome.RiskNotificationTypes,
		thunderdome.SprintReviewNotificationTypes, thunderdome.NotificationTypeTestCaseAssigned,
	)
	if err != nil {
		return nil, fmt.Errorf("get user notifications error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var n thunderdome.Notification
		var data []byte
		if err := rows.Scan(
			&n.ID, &n.Type, &n.ReferenceID, &data, &n.Read, &n.CreatedDate, &n.ExpireDate,
		); err != nil {
			return nil, fmt.Errorf("scan user notification error: %w", err)
		}
		if err := json.Unmarshal(data, &n.Data); err != nil {
			return nil, fmt.Errorf("decode user notification data error: %w", err)
		}
		notifications = append(notifications, &n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get user notifications error: %w", err)
	}

	return notifications, nil
}

// MarkNotificationsRead marks the user's listed notifications as read
func (s *Service) MarkNotificationsRead(ctx context.Context, userID string, notificationIDs []string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.notification SET read_date = NOW()
		WHERE user_id = $1 AND id = ANY($2) AND read_date IS NULL`,
		userID, notificationIDs,
	); err != nil {
		return fmt.Errorf("mark notifications read error: %w", err)
	}

	return nil
}

// MarkNotificationsUnread marks the user's listed notifications as unread
func (s *Service) MarkNotificationsUnread(ctx context.Context, userID string, notificationIDs []string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.notification SET read_date = NULL WHERE user_id = $1 AND id = ANY($2)`,
		userID, notificationIDs,
	); err != nil {
		return fmt.Errorf("mark notifications unread error: %w", err)
	}

	return nil
}

// DismissNotifications stops listing the user's listed notifications, leaving what they're about as it is
func (s *Service) DismissNotifications(ctx context.Context, userID string, notificationIDs []string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.notification SET dismissed_date = NOW()
		WHERE user_id = $1 AND id = ANY($2) AND dismissed_date IS NULL`,
		userID, notificationIDs,
	); err != nil {
		return fmt.Errorf("dismiss notifications error: %w", err)
	}

	return nil
}

// NotifyAddedToTeam tells a user that they are now on an organization or department team.
// Being added to any other team is not notified.
func (s *Service) NotifyAddedToTeam(ctx context.Context, teamID string, userID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		SELECT tu.user_id, $3::text, t.id, jsonb_strip_nulls(jsonb_build_object(
			'name', t.name,
			'organizationId', COALESCE(t.organization_id, d.organization_id),
			'departmentId', t.department_id))
		FROM thunderdome.active_team_user tu
		JOIN thunderdome.team t ON t.id = tu.team_id
		LEFT JOIN thunderdome.organization_department d ON d.id = t.department_id
		WHERE tu.team_id = $1 AND tu.user_id = $2 AND COALESCE(t.organization_id, d.organization_id) IS NOT NULL
		-- being added again, after being removed, is news again
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL`,
		teamID, userID, thunderdome.NotificationTypeTeamAdded,
	); err != nil {
		return fmt.Errorf("notify added to team error: %w", err)
	}

	return nil
}

// NotifyNewSupportTicket tells every enabled admin that a support ticket was submitted
func (s *Service) NotifyNewSupportTicket(ctx context.Context, ticketID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		SELECT u.id, $2::text, st.id, jsonb_build_object('name', st.full_name)
		FROM thunderdome.support_ticket st
		CROSS JOIN thunderdome.users u
		WHERE st.id = $1 AND u.type = 'ADMIN' AND u.disabled IS NOT TRUE`,
		ticketID, thunderdome.NotificationTypeSupportTicketNew,
	); err != nil {
		return fmt.Errorf("notify new support ticket error: %w", err)
	}

	return nil
}

// NotifySupportTicketAssigned tells an enabled admin that a support ticket is now assigned to them
func (s *Service) NotifySupportTicketAssigned(ctx context.Context, ticketID string, userID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		SELECT u.id, $3::text, st.id, jsonb_build_object('name', st.full_name)
		FROM thunderdome.support_ticket st
		JOIN thunderdome.users u ON u.id = st.assigned_to
		WHERE st.id = $1 AND u.id = $2 AND u.type = 'ADMIN' AND u.disabled IS NOT TRUE
		-- being assigned again, after being unassigned, is news again
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL`,
		ticketID, userID, thunderdome.NotificationTypeSupportTicketAssigned,
	); err != nil {
		return fmt.Errorf("notify support ticket assigned error: %w", err)
	}

	return nil
}

// NotifyRoadmapUpdate tells those who follow a roadmap that a status update was posted, and with admins those who
// administer its owner too, except the person who posted it. A newer update replaces the one before it.
func (s *Service) NotifyRoadmapUpdate(ctx context.Context, roadmapID string, actorID string, health string,
	admins bool,
) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, data, email_pending)
		SELECT u.id, $3::text, r.id, jsonb_strip_nulls(jsonb_build_object(
			'name', r.name,
			'health', $4::text,
			'actorId', $2::text,
			'projectId', r.project_id,
			'teamId', r.team_id,
			'departmentId', COALESCE(r.department_id, t.department_id),
			'organizationId', COALESCE(r.organization_id, od.organization_id, t.organization_id, td.organization_id))),
			-- what is emailed is decided here, by who verified an email and what they chose
			COALESCE(u.email, '') <> '' AND u.verified AND COALESCE((
				SELECT p.roadmaps FROM thunderdome.user_item_email_preference p WHERE p.user_id = u.id), true)
		FROM thunderdome.roadmap r
		LEFT JOIN thunderdome.team t ON t.id = r.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = r.department_id
		LEFT JOIN thunderdome.organization_department td ON td.id = t.department_id
		JOIN thunderdome.users u ON u.id IN (
			SELECT w.user_id FROM thunderdome.roadmap_watcher w WHERE w.roadmap_id = r.id
			UNION SELECT a.user_id FROM (`+roadmapAdmins+`) a WHERE $5::boolean)
		WHERE r.id = $1 AND u.disabled IS NOT TRUE AND u.type <> 'GUEST'
			AND u.id IS DISTINCT FROM NULLIF($2::text, '')::uuid
			AND (u.type = 'ADMIN' OR u.id IN (`+roadmapAdmins+`) OR `+OwnerReader("u.id")+`)
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL,
			email_pending = EXCLUDED.email_pending, email_attempts = 0, email_last_attempt_date = NULL,
			email_last_error = ''`,
		roadmapID, actorID, thunderdome.NotificationTypeRoadmapHealth, health, admins,
	); err != nil {
		return fmt.Errorf("notify roadmap update error: %w", err)
	}

	return nil
}

// NotifyProjectUpdate tells the users that a status update was posted on a project, except the person who posted it
// and those who can no longer open the project. A newer update replaces the one before it.
func (s *Service) NotifyProjectUpdate(ctx context.Context, projectID string, actorID string, health string,
	userIDs []string,
) error {
	return Notify(ctx, s.DB, Notice{
		Type: thunderdome.NotificationTypeProjectHealth, ReferenceID: projectID, ActorID: actorID,
		Data: map[string]string{"health": health},
	}, userIDs)
}

// NotifySupportTicketReply tells admins that the submitter replied to a support ticket: its assignee when they are
// still an enabled admin, otherwise every enabled admin. It returns those told.
func (s *Service) NotifySupportTicketReply(ctx context.Context, ticketID string) ([]*thunderdome.User, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH st AS (
			SELECT id, full_name, (
				SELECT u.id FROM thunderdome.users u
				WHERE u.id = assigned_to AND u.type = 'ADMIN' AND u.disabled IS NOT TRUE
			) AS assignee
			FROM thunderdome.support_ticket WHERE id = $1
		), recipient AS (
			SELECT u.id, u.name, COALESCE(u.email, '') AS email FROM thunderdome.users u, st
			WHERE u.type = 'ADMIN' AND u.disabled IS NOT TRUE AND (st.assignee IS NULL OR u.id = st.assignee)
		), told AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
			SELECT recipient.id, $2::text, st.id, jsonb_build_object('name', st.full_name)
			FROM recipient, st
			-- a further reply is news again
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL
		)
		SELECT id, name, email FROM recipient`,
		ticketID, thunderdome.NotificationTypeSupportTicketReply,
	)
	if err != nil {
		return nil, fmt.Errorf("notify support ticket reply error: %w", err)
	}
	defer rows.Close()

	recipients := make([]*thunderdome.User, 0)
	for rows.Next() {
		u := &thunderdome.User{}
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, fmt.Errorf("scan support ticket reply recipient error: %w", err)
		}
		recipients = append(recipients, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("notify support ticket reply error: %w", err)
	}

	return recipients, nil
}

// NotifySupportTicketSubmitter tells the submitter of a ticket about what actorID did to it, unless that is
// themselves. It returns where to email them, empty when they aren't to be told: the account email, or for a guest,
// who has none and no notifications, the email on the ticket.
func (s *Service) NotifySupportTicketSubmitter(
	ctx context.Context, ticketID string, notificationType string, actorID string,
) (string, error) {
	var email string
	err := s.DB.QueryRowContext(ctx,
		`WITH submitter AS (
			SELECT u.id, u.type, st.id AS ticket_id, left(st.inquiry, 80) AS inquiry,
				CASE WHEN u.type = 'GUEST' THEN st.email ELSE COALESCE(u.email, '') END AS email
			FROM thunderdome.support_ticket st
			JOIN thunderdome.users u ON u.id = st.user_id
			WHERE st.id = $1 AND u.id <> $3 AND u.disabled IS NOT TRUE
		), told AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
			SELECT id, $2::text, ticket_id, jsonb_build_object('name', inquiry)
			FROM submitter WHERE type <> 'GUEST'
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL
		)
		SELECT email FROM submitter`,
		ticketID, notificationType, actorID,
	).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("notify support ticket submitter error: %w", err)
	}

	return email, nil
}
