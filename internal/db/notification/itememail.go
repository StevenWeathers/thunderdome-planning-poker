package notification

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ItemEmailMaxAge is how old a notification can be and still be emailed, so that turning emailing on, or mail coming
// back after being down, doesn't send what is no longer news
const ItemEmailMaxAge = "24 hours"

// wikiSaveQuietWindow is how long a wiki page must go without another save before its watchers are emailed of them.
// A newer save replaces the notice and starts the wait again, so a live editing session or a run of saves sends one.
const wikiSaveQuietWindow = "5 minutes"

// GetItemEmailPreferences gets what the user wants emailed about work items, everything unless they chose otherwise
func (s *Service) GetItemEmailPreferences(ctx context.Context, userID string) (thunderdome.ItemEmailPreferences, error) {
	prefs := thunderdome.ItemEmailPreferences{Assigned: true, Mentioned: true, Watched: true, Replies: true, Roadmaps: true, Wiki: true,
		WikiAutoWatch: true, Retros: true, SprintReviews: true, Digests: true}

	err := s.DB.QueryRowContext(ctx,
		`SELECT assigned, mentioned, watched, replies, roadmaps, wiki, wiki_auto_watch, retros, sprint_reviews FROM thunderdome.user_item_email_preference WHERE user_id = $1`,
		userID,
	).Scan(&prefs.Assigned, &prefs.Mentioned, &prefs.Watched, &prefs.Replies, &prefs.Roadmaps, &prefs.Wiki, &prefs.WikiAutoWatch, &prefs.Retros,
		&prefs.SprintReviews)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return prefs, fmt.Errorf("get item email preferences error: %w", err)
	}

	err = s.DB.QueryRowContext(ctx,
		`SELECT digests FROM thunderdome.user_digest_preference WHERE user_id = $1`, userID,
	).Scan(&prefs.Digests)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return prefs, fmt.Errorf("get digest preference error: %w", err)
	}

	return prefs, nil
}

// SetItemEmailPreferences saves what the user wants emailed about work items
func (s *Service) SetItemEmailPreferences(
	ctx context.Context, userID string, prefs thunderdome.ItemEmailPreferences,
) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.user_item_email_preference (user_id, assigned, mentioned, watched, replies, roadmaps, wiki, wiki_auto_watch, retros, sprint_reviews)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (user_id) DO UPDATE SET assigned = EXCLUDED.assigned, mentioned = EXCLUDED.mentioned,
			watched = EXCLUDED.watched, replies = EXCLUDED.replies, roadmaps = EXCLUDED.roadmaps, wiki = EXCLUDED.wiki,
			wiki_auto_watch = EXCLUDED.wiki_auto_watch, retros = EXCLUDED.retros,
			sprint_reviews = EXCLUDED.sprint_reviews, updated_date = NOW()`,
		userID, prefs.Assigned, prefs.Mentioned, prefs.Watched, prefs.Replies, prefs.Roadmaps, prefs.Wiki, prefs.WikiAutoWatch, prefs.Retros,
		prefs.SprintReviews,
	); err != nil {
		return fmt.Errorf("set item email preferences error: %w", err)
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.user_digest_preference (user_id, digests) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET digests = EXCLUDED.digests`, userID, prefs.Digests,
	); err != nil {
		return fmt.Errorf("set digest preference error: %w", err)
	}

	return nil
}

// ItemEmailClaim takes up to limit work item notifications that are due an email, waiting retryDelay per try made
// between tries and giving up after maxAttempts. Each claim counts as an attempt, so that one that crashes the sender
// can't be tried forever, and instances running together don't take the same ones.
// What is no longer to be emailed is let go: read or dismissed already, or the item or the user's access to it gone.
func (s *Service) ItemEmailClaim(
	ctx context.Context, maxAttempts int, retryDelay time.Duration, limit int,
) ([]thunderdome.QueuedItemEmail, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH claimed AS (
			UPDATE thunderdome.notification n
			SET email_attempts = n.email_attempts + 1, email_last_attempt_date = NOW()
			WHERE n.id IN (
				SELECT id FROM thunderdome.notification
				WHERE email_pending AND type = ANY($4::text[]) AND email_attempts < $1
					AND read_date IS NULL AND dismissed_date IS NULL
					AND GREATEST(created_date, email_retry_date) > NOW() - $5::interval
					AND (type <> $13 OR created_date < NOW() - $14::interval)
					-- one retried by an admin waits as after a first try, as that send may still be under way
					AND (email_last_attempt_date IS NULL
						OR email_last_attempt_date < NOW() - GREATEST(email_attempts, 1) * $2::interval)
				ORDER BY created_date LIMIT $3
				FOR UPDATE SKIP LOCKED
			)
			RETURNING n.id, n.user_id, n.type, n.reference_id, n.target_id, n.data, n.email_attempts
		)
		SELECT c.id, c.type, u.name, u.email, COALESCE(actor.name, ''), COALESCE(i.id::text, ''), COALESCE(i.item_key, ''),
			COALESCE(i.title, ''), COALESCE(project.id::text, hp.id::text, ''), COALESCE(project.name, hp.name, ''),
			COALESCE(dg.id::text, ''), COALESCE(dg.name, ''), COALESCE(c.data->>'version', ''),
			COALESCE(c.data->>'status', ''), COALESCE(r.id::text, ''), COALESCE(r.name, ''), COALESCE(c.data->>'health', ''),
			COALESCE(c.data->>'projectId', skb.project_id::text, dg.project_id::text, rk.project_id::text, ''),
			COALESCE(c.data->>'teamId', skb.team_id::text, dg.team_id::text, rk.team_id::text, ''),
			COALESCE(c.data->>'departmentId', skb.department_id::text, dg.department_id::text,
				rk.department_id::text, rkt.department_id::text, ''),
			COALESCE(c.data->>'organizationId', skb.organization_id::text, dg.organization_id::text,
				skbd.organization_id::text, rk.organization_id::text, rkt.organization_id::text, rkd.organization_id::text, ''),
			COALESCE(rk.id::text, ''), COALESCE(rk.title, ''),
			COALESCE(skb.id::text, ''), COALESCE(skb.name, ''),
			COALESCE(sb.id::text, ''), COALESCE(sb.name, ''), COALESCE(c.data->>'storyId', ''), COALESCE(story.name, ''),
			COALESCE(tm.id::text, ''), COALESCE(tm.name, ''), COALESCE(rt.id::text, ''), COALESCE(rt.name, ''),
			COALESCE(c.data->>'checkinId', ''), COALESCE(c.data->>'checkinDate', ''),
			COALESCE(c.data->>'itemId', ''), COALESCE(c.data->>'actionId', ''),
			COALESCE(wp.id::text, wq.id::text, ''), COALESCE(wp.title, wq.title, ''),
			COALESCE(mc.name, ''), COALESCE(to_char(mc.expiry_date, 'YYYY-MM-DD'), ''), COALESCE(org.name, ''),
			COALESCE(c.data->>'userId', ''), COALESCE(rc.name, ''),
			COALESCE(sr.id::text, ''), COALESCE(sr.name, ''), COALESCE(c.data->>'itemId', ''),
			COALESCE(trc.run_id::text, ''), COALESCE(trc.case_id::text, ''),
			CASE WHEN trc.run_id IS NULL THEN '' ELSE COALESCE(c.data->>'name', '') END, c.email_attempts,
			-- whether there is still something to send, and someone to send it to
			COALESCE(u.disabled IS NOT TRUE AND COALESCE(u.email, '') <> ''
			AND ((i.id IS NOT NULL AND `+itemAudience("u", "c.user_id", "c.reference_id")+`)
				OR (r.id IS NOT NULL AND (u.type = 'ADMIN' OR c.user_id IN (`+roadmapAdmins+`)
					OR `+OwnerReader("c.user_id")+`))
				OR (wp.id IS NOT NULL AND `+wikiNoticeAudience("c.type", "u", "c.user_id", "c.reference_id")+`)
				OR (wq.id IS NOT NULL AND `+wikiQuestionAudience("u", "c.user_id", "c.reference_id")+`)
				OR (dg.id IS NOT NULL AND `+diagramAudience("u", "c.user_id", "c.reference_id")+`)
				OR (skb.id IS NOT NULL AND `+sketchboardAudience("u", "c.user_id", "c.reference_id")+`)
				OR (rk.id IS NOT NULL AND `+riskAudience("u", "c.user_id", "c.reference_id")+`)
				OR (hp.id IS NOT NULL AND `+projectAudience("u", "c.user_id", "c.reference_id")+`)
				OR (sb.id IS NOT NULL AND `+storyboardAudience("u", "c.user_id", "c.reference_id")+`)
				OR (tm.id IS NOT NULL AND `+checkinAudience("u", "c.user_id", "c.reference_id")+`)
				OR (rt.id IS NOT NULL AND `+retroAudience("u", "c.user_id", "c.reference_id")+`)
				OR (rc.id IS NOT NULL AND `+db.ReviewWriterCurrent("rc", "c.user_id")+`)
				OR (sr.id IS NOT NULL AND `+sprintReviewAudience("u", "c.user_id", "c.reference_id")+`)
				OR (trc.run_id IS NOT NULL AND `+testRunAudience("u", "c.user_id", "c.reference_id")+`)
				OR org.id IS NOT NULL), FALSE)
		FROM claimed c
		JOIN thunderdome.users u ON u.id = c.user_id
		LEFT JOIN thunderdome.project_item i ON i.id = c.reference_id AND c.type = ANY($10::text[])
		LEFT JOIN thunderdome.diagram dg ON dg.id = c.reference_id AND c.type = ANY($19::text[])
		LEFT JOIN thunderdome.project ON project.id = COALESCE(i.project_id, dg.project_id)
		LEFT JOIN thunderdome.sketchboard skb ON skb.id = c.reference_id AND c.type = ANY($20::text[])
		LEFT JOIN thunderdome.organization_department skbd ON skbd.id = COALESCE(skb.department_id, dg.department_id)
		LEFT JOIN thunderdome.risk rk ON rk.id = c.reference_id AND c.type = ANY($21::text[])
		LEFT JOIN thunderdome.team rkt ON rkt.id = rk.team_id
		LEFT JOIN thunderdome.organization_department rkd ON rkd.id = COALESCE(rk.department_id, rkt.department_id)
		LEFT JOIN thunderdome.roadmap r ON r.id = c.reference_id AND c.type = $6
		LEFT JOIN thunderdome.storyboard sb ON sb.id = c.reference_id AND c.type = ANY($7::text[])
		LEFT JOIN thunderdome.storyboard_story story ON story.id = NULLIF(c.data->>'storyId', '')::uuid AND story.storyboard_id = sb.id
		LEFT JOIN thunderdome.team tm ON tm.id = c.reference_id AND c.type = ANY($8::text[])
		LEFT JOIN thunderdome.retro rt ON rt.id = c.reference_id AND c.type = ANY($9::text[])
		LEFT JOIN thunderdome.project hp ON hp.id = c.reference_id AND c.type = ANY($11::text[])
		LEFT JOIN thunderdome.wiki_page wp ON wp.id = c.reference_id AND c.type = ANY($12::text[])
		LEFT JOIN thunderdome.wiki_question wq ON wq.id = c.reference_id AND c.type = ANY($15::text[])
		-- a record whose expiry has since changed has no reminder outstanding
		LEFT JOIN thunderdome.organization_member_credential mc ON mc.id = c.target_id AND c.type = $16
			AND mc.user_id = c.user_id AND mc.reminded_days > 0
		LEFT JOIN thunderdome.organization org ON org.id = mc.organization_id AND org.profiles_enabled
			AND EXISTS (SELECT 1 FROM thunderdome.active_organization_user a
				WHERE a.organization_id = mc.organization_id AND a.user_id = c.user_id)
		-- a reminder of reviews since submitted, or of a cycle since closed, is let go
		LEFT JOIN thunderdome.review_cycle rc ON rc.id = c.reference_id AND c.type = ANY($17::text[])
			AND rc.closed_date IS NULL AND EXISTS (SELECT 1 FROM thunderdome.review_pairing rp
				WHERE rp.cycle_id = rc.id AND rp.reviewer_id = c.user_id AND rp.submitted_date IS NULL
					AND CASE c.type WHEN $18 THEN rp.overdue_reminded_date ELSE rp.due_reminded_date END IS NOT NULL)
		LEFT JOIN thunderdome.sprint_review sr ON sr.id = c.reference_id AND c.type = ANY($22::text[])
		-- a case since given to someone else is let go
		LEFT JOIN thunderdome.test_run_case trc ON trc.run_id = c.reference_id AND c.type = $23
			AND trc.case_id = c.target_id AND trc.assignee_id = c.user_id
		LEFT JOIN thunderdome.users actor ON actor.id = NULLIF(c.data->>'actorId', '')::uuid
		ORDER BY c.id`,
		maxAttempts, fmt.Sprintf("%d seconds", int(retryDelay.Seconds())), limit,
		append(slices.Concat(thunderdome.ItemNotificationTypes, thunderdome.StoryboardNotificationTypes,
			thunderdome.TeamNotificationTypes, thunderdome.RetroNotificationTypes,
			thunderdome.ReviewReminderNotificationTypes, thunderdome.DiagramNotificationTypes,
			thunderdome.SketchboardNotificationTypes, thunderdome.RiskNotificationTypes,
			thunderdome.SprintReviewNotificationTypes),
			thunderdome.NotificationTypeRoadmapHealth, thunderdome.NotificationTypeProjectHealth,
			thunderdome.NotificationTypeWikiMentioned, thunderdome.NotificationTypeWikiCommentMentioned,
			thunderdome.NotificationTypeWikiCommentReply, thunderdome.NotificationTypeWikiPageUpdated,
			thunderdome.NotificationTypeWikiPageCommented, thunderdome.NotificationTypeWikiPageMoved,
			thunderdome.NotificationTypeWikiPageDeleted, thunderdome.NotificationTypeWikiPageReviewDue,
			thunderdome.NotificationTypeWikiPageVerifyExpiring, thunderdome.NotificationTypeWikiPageVerifyExpired,
			thunderdome.NotificationTypeWikiApprovalRequested, thunderdome.NotificationTypeWikiApprovalDecided,
			thunderdome.NotificationTypeWikiQuestionAnswered, thunderdome.NotificationTypeWikiAnswerAccepted,
			thunderdome.NotificationTypeWikiQuestionMentioned, thunderdome.NotificationTypeOrgCredentialExpiring,
			thunderdome.NotificationTypeTestCaseAssigned), ItemEmailMaxAge,
		thunderdome.NotificationTypeRoadmapHealth, thunderdome.StoryboardNotificationTypes,
		thunderdome.TeamNotificationTypes, thunderdome.RetroNotificationTypes, thunderdome.ItemNotificationTypes,
		thunderdome.ProjectNotificationTypes, thunderdome.WikiNotificationTypes,
		thunderdome.NotificationTypeWikiPageUpdated, wikiSaveQuietWindow, thunderdome.WikiQuestionNotificationTypes,
		thunderdome.NotificationTypeOrgCredentialExpiring, thunderdome.ReviewReminderNotificationTypes,
		thunderdome.NotificationTypeReviewOverdue, thunderdome.DiagramNotificationTypes,
		thunderdome.SketchboardNotificationTypes, thunderdome.RiskNotificationTypes,
		thunderdome.SprintReviewNotificationTypes, thunderdome.NotificationTypeTestCaseAssigned,
	)
	if err != nil {
		return nil, fmt.Errorf("item email claim query error: %w", err)
	}
	defer rows.Close()

	claimed := make([]thunderdome.QueuedItemEmail, 0)
	letGo := make([]string, 0)
	for rows.Next() {
		var q thunderdome.QueuedItemEmail
		var attempts int
		var sendable bool
		if err := rows.Scan(
			&q.ID, &q.Type, &q.UserName, &q.UserEmail, &q.Actor, &q.ItemID, &q.ItemKey, &q.ItemTitle, &q.ProjectID,
			&q.ProjectName, &q.DiagramID, &q.DiagramName, &q.Version, &q.Status, &q.RoadmapID, &q.RoadmapName, &q.Health, &q.OwnerProjectID, &q.OwnerTeamID,
			&q.OwnerDepartmentID, &q.OwnerOrgID, &q.RiskID, &q.RiskTitle, &q.SketchboardID, &q.SketchboardName, &q.StoryboardID, &q.StoryboardName, &q.StoryID, &q.StoryName,
			&q.CheckinTeamID, &q.CheckinTeamName, &q.RetroID, &q.RetroName, &q.CheckinID, &q.CheckinDate,
			&q.RetroItemID, &q.RetroActionID, &q.PageID, &q.PageTitle, &q.CredentialName, &q.CredentialExpiry,
			&q.OrganizationName, &q.ProfileUserID, &q.ReviewCycleName, &q.SprintReviewID, &q.SprintReviewName, &q.SprintReviewItemID,
			&q.TestRunID, &q.TestCaseID, &q.TestCaseTitle, &attempts, &sendable,
		); err != nil {
			return nil, fmt.Errorf("item email claim scan error: %w", err)
		}
		switch {
		case sendable:
			claimed = append(claimed, q)
		case attempts >= maxAttempts:
			letGo = append(letGo, q.ID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("item email claim rows error: %w", err)
	}

	// nothing was tried for these, so they haven't failed
	if len(letGo) > 0 {
		if _, err := s.DB.ExecContext(ctx,
			`UPDATE thunderdome.notification SET email_pending = false WHERE id = ANY($1::uuid[])`, letGo,
		); err != nil {
			return nil, fmt.Errorf("item email let go error: %w", err)
		}
	}

	return claimed, nil
}

// ItemEmailSent marks a notification's email sent
func (s *Service) ItemEmailSent(ctx context.Context, notificationID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.notification SET email_pending = false, email_last_error = '' WHERE id = $1`,
		notificationID,
	); err != nil {
		return fmt.Errorf("item email mark sent error: %w", err)
	}

	return nil
}

// ItemEmailFailed keeps why sending a notification's email failed, for it to be tried again until it has used its
// attempts
func (s *Service) ItemEmailFailed(ctx context.Context, notificationID string, reason string) error {
	if len(reason) > 500 {
		reason = reason[:500]
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.notification SET email_last_error = $2 WHERE id = $1`, notificationID, reason,
	); err != nil {
		return fmt.Errorf("item email mark failed error: %w", err)
	}

	return nil
}
