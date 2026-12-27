package feedback

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// mailablePortal is the condition of a portal, queried as `f`, whose followers can be sent to it: an open one, of a
// subscribed project where there are subscriptions. A lock is left to the caller, as it only holds emails back.
func (s *Service) mailablePortal() string {
	if !s.SubscriptionsEnabled {
		return openPortal
	}

	return openPortal + ` AND EXISTS (SELECT 1 FROM thunderdome.project
		WHERE project.id = f.project_id AND ` + project.Subscribed() + `)`
}

// discardUnservedEmails gives up on the waiting emails of portals that are no longer served. Those of a locked portal
// are kept until it is unlocked.
func (s *Service) discardUnservedEmails(ctx context.Context) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.feedback_notification n SET discarded_at = NOW()
		FROM thunderdome.feedback_post p
		JOIN thunderdome.feedback_portal f ON f.project_id = p.project_id
		WHERE p.id = n.post_id AND n.sent_at IS NULL AND n.discarded_at IS NULL
			AND f.share_locked_at IS NULL AND NOT (`+s.mailablePortal()+`)`,
	); err != nil {
		return fmt.Errorf("discard feedback emails error: %w", err)
	}

	return nil
}

// queueEmails queues an email about a status to each follower of the posts, in the transaction of the change
func (s *Service) queueEmails(ctx context.Context, tx *sql.Tx, postIDs []string, status string) error {
	if !s.NotifyByEmail || len(postIDs) == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.feedback_notification (post_id, email, token, status)
		SELECT s.post_id, s.email, s.token, $2::varchar FROM thunderdome.feedback_subscriber s
		JOIN thunderdome.feedback_post p ON p.id = s.post_id
		JOIN thunderdome.feedback_portal f ON f.project_id = p.project_id
		-- followers aren't sent to a portal the public isn't served
		WHERE s.post_id = ANY($1) AND `+s.mailablePortal()+` AND f.share_locked_at IS NULL
			-- a follower is told a post shipped once, even when its release is reopened and released again, or the
			-- post they followed was merged into this one
			AND ($2::varchar <> '`+thunderdome.FeedbackStatusShipped+`' OR NOT EXISTS (
				SELECT 1 FROM thunderdome.feedback_notification told
				JOIN thunderdome.feedback_post tp ON tp.id = told.post_id
				WHERE (tp.id = s.post_id OR tp.merged_into_id = s.post_id) AND LOWER(told.email) = LOWER(s.email)
					AND told.status = $2::varchar AND told.discarded_at IS NULL))`,
		postIDs, status); err != nil {
		return fmt.Errorf("queue feedback emails error: %w", err)
	}

	return nil
}

// SyncFeedbackStatuses gives each post tied to a work item or a release the status of that work, and has those who
// follow the post told of a change
func (s *Service) SyncFeedbackStatuses(ctx context.Context) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sync feedback statuses error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx,
		`UPDATE thunderdome.feedback_post p SET status = d.status, updated_at = NOW()
		FROM (
			SELECT p.id,
				CASE WHEN p.item_id IS NOT NULL THEN
					CASE WHEN COALESCE(s.not_delivered, FALSE) THEN 'declined'
						WHEN s.category::text = 'done' THEN 'shipped'
						WHEN s.category::text = 'in_progress' THEN 'in_progress'
						ELSE 'planned' END
				ELSE CASE WHEN r.released_at IS NOT NULL THEN 'shipped' ELSE 'planned' END END AS status
			FROM thunderdome.feedback_post p
			LEFT JOIN thunderdome.project_item i ON i.id = p.item_id
			LEFT JOIN thunderdome.item_status s ON s.id = i.status_id
			LEFT JOIN thunderdome.project_release r ON r.id = p.release_id
			WHERE p.state <> 'merged' AND (p.item_id IS NOT NULL OR p.release_id IS NOT NULL)
		) d
		WHERE p.id = d.id AND p.status <> d.status
		RETURNING p.id, p.status`)
	if err != nil {
		return fmt.Errorf("sync feedback statuses error: %w", err)
	}
	changed := make(map[string][]string)
	for rows.Next() {
		var id, status string
		if err := rows.Scan(&id, &status); err != nil {
			_ = rows.Close()
			return fmt.Errorf("sync feedback statuses error: %w", err)
		}
		changed[status] = append(changed[status], id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("sync feedback statuses error: %w", err)
	}
	_ = rows.Close()

	for status, ids := range changed {
		if err := s.queueEmails(ctx, tx, ids, status); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sync feedback statuses error: %w", err)
	}

	return nil
}

// ClaimFeedbackEmails takes the emails that are waiting to be sent, counting a try for each so that one that keeps
// failing is given up on. Those of a locked portal wait until it is unlocked, and those of a portal that isn't served
// are dropped.
func (s *Service) ClaimFeedbackEmails(ctx context.Context, maxAttempts int, retryDelay time.Duration, limit int,
) ([]thunderdome.QueuedFeedbackEmail, error) {
	if err := s.discardUnservedEmails(ctx); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`WITH claimed AS (
			UPDATE thunderdome.feedback_notification n
			SET attempts = n.attempts + 1, last_attempt_at = NOW()
			WHERE n.id IN (
				SELECT id FROM thunderdome.feedback_notification
				WHERE sent_at IS NULL AND discarded_at IS NULL AND attempts < $1
					-- one retried by an admin waits as after a first try, as that send may still be under way
					AND (last_attempt_at IS NULL OR last_attempt_at < NOW() - GREATEST(attempts, 1) * $2::interval)
					AND NOT EXISTS (SELECT 1 FROM thunderdome.feedback_post lp
						JOIN thunderdome.feedback_portal lf ON lf.project_id = lp.project_id
						WHERE lp.id = post_id AND lf.share_locked_at IS NOT NULL)
				ORDER BY created_at LIMIT $3
				FOR UPDATE SKIP LOCKED
			)
			RETURNING n.id, n.post_id, n.email, n.token, n.status, n.created_at
		)
		SELECT c.id, c.post_id, c.email, c.token, c.status, p.title, project.name, f.slug,
			COALESCE((SELECT n.release_id::text `+publishedNotesFrom+`
				WHERE c.status = '`+thunderdome.FeedbackStatusShipped+`' AND n.project_id = p.project_id
					AND `+publishedNotesWhere+`
					AND n.release_id = COALESCE(p.release_id,
						(SELECT i.release_id FROM thunderdome.project_item i WHERE i.id = p.item_id))), '')
		FROM claimed c
		JOIN thunderdome.feedback_post p ON p.id = c.post_id
		JOIN thunderdome.project ON project.id = p.project_id
		JOIN thunderdome.feedback_portal f ON f.project_id = p.project_id
		ORDER BY c.created_at, c.id`,
		maxAttempts, fmt.Sprintf("%d seconds", int(retryDelay.Seconds())), limit)
	if err != nil {
		return nil, fmt.Errorf("claim feedback emails error: %w", err)
	}
	defer rows.Close()

	queued := make([]thunderdome.QueuedFeedbackEmail, 0)
	for rows.Next() {
		var q thunderdome.QueuedFeedbackEmail
		if err := rows.Scan(&q.ID, &q.PostID, &q.Email, &q.Token, &q.Status, &q.PostTitle, &q.ProjectName,
			&q.PortalSlug, &q.ReleaseNotesID); err != nil {
			return nil, fmt.Errorf("scan feedback email error: %w", err)
		}
		queued = append(queued, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("claim feedback emails error: %w", err)
	}

	return queued, nil
}

// FeedbackEmailSent records that an email went out
func (s *Service) FeedbackEmailSent(ctx context.Context, id string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.feedback_notification SET sent_at = NOW(), last_error = NULL WHERE id = $1`, id); err != nil {
		return fmt.Errorf("record feedback email sent error: %w", err)
	}

	return nil
}

// FeedbackEmailFailed records why an email couldn't be sent
func (s *Service) FeedbackEmailFailed(ctx context.Context, id string, reason string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.feedback_notification SET last_error = $2 WHERE id = $1`, id, reason); err != nil {
		return fmt.Errorf("record feedback email failure error: %w", err)
	}

	return nil
}
