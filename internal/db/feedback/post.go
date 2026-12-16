package feedback

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// postColumns are what an admin's view of a post reads, with the work it is linked to
const postSelect = `SELECT p.id, p.title, p.body, p.state, p.status, COALESCE(p.category_id::text, ''),
		COALESCE(c.name, ''), p.author_name, COALESCE(p.author_email, ''), p.vote_count,
		(SELECT COUNT(*) FROM thunderdome.feedback_subscriber sub WHERE sub.post_id = p.id),
		COALESCE(p.merged_into_id::text, ''), COALESCE(p.item_id::text, ''), COALESCE(i.item_key, ''),
		COALESCE(i.title, ''), COALESCE(p.release_id::text, ''), COALESCE(r.name, ''), p.created_at
	FROM thunderdome.feedback_post p
	LEFT JOIN thunderdome.feedback_category c ON c.id = p.category_id
	LEFT JOIN thunderdome.project_item i ON i.id = p.item_id
	LEFT JOIN thunderdome.project_release r ON r.id = p.release_id`

func scanPost(row interface{ Scan(dest ...any) error }) (*thunderdome.FeedbackPost, error) {
	post := &thunderdome.FeedbackPost{}
	var link thunderdome.FeedbackLink
	if err := row.Scan(&post.ID, &post.Title, &post.Body, &post.State, &post.Status, &post.CategoryID,
		&post.CategoryName, &post.AuthorName, &post.AuthorEmail, &post.VoteCount, &post.Subscribers,
		&post.MergedIntoID, &link.ItemID, &link.ItemKey, &link.ItemTitle, &link.ReleaseID, &link.ReleaseName,
		&post.CreatedAt); err != nil {
		return nil, err
	}
	if link.ItemID != "" || link.ReleaseID != "" {
		post.Link = &link
	}

	return post, nil
}

// likePattern makes text safe to search for with LIKE
func likePattern(text string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

	return "%" + replacer.Replace(text) + "%"
}

// ListFeedbackPosts lists a project's posts for its admins, the most voted first
func (s *Service) ListFeedbackPosts(ctx context.Context, projectID string, filter thunderdome.FeedbackPostFilter,
) ([]*thunderdome.FeedbackPost, error) {
	search := ""
	if filter.Search != "" {
		search = likePattern(filter.Search)
	}
	rows, err := s.DB.QueryContext(ctx,
		postSelect+` WHERE p.project_id = $1
			AND (($2 <> '' AND p.state = $2) OR ($2 = '' AND p.state <> 'merged'))
			AND ($3 = '' OR p.title ILIKE $3 OR p.body ILIKE $3)
		ORDER BY (p.state = 'pending') DESC, p.vote_count DESC, p.created_at DESC LIMIT 500`,
		projectID, filter.State, search)
	if err != nil {
		return nil, fmt.Errorf("list feedback posts error: %w", err)
	}
	defer rows.Close()

	posts := make([]*thunderdome.FeedbackPost, 0)
	for rows.Next() {
		post, err := scanPost(rows)
		if err != nil {
			return nil, fmt.Errorf("scan feedback post error: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list feedback posts error: %w", err)
	}

	return posts, nil
}

// GetFeedbackPost gets a post for the admins of its project
func (s *Service) GetFeedbackPost(ctx context.Context, projectID string, postID string,
) (*thunderdome.FeedbackPost, error) {
	post, err := scanPost(s.DB.QueryRowContext(ctx, postSelect+` WHERE p.project_id = $1 AND p.id = $2`,
		projectID, postID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrFeedbackPostNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get feedback post error: %w", err)
	}

	return post, nil
}

// UpdateFeedbackPost edits a post, moves it between states, or sets its status. A post tied to work has the status of
// that work, so it can't be set by hand.
func (s *Service) UpdateFeedbackPost(ctx context.Context, projectID string, postID string,
	patch thunderdome.FeedbackPostPatch,
) (*thunderdome.FeedbackPost, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("update feedback post error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var state, status string
	var linked bool
	err = tx.QueryRowContext(ctx,
		`SELECT state, status, item_id IS NOT NULL OR release_id IS NOT NULL
		FROM thunderdome.feedback_post WHERE project_id = $1 AND id = $2 FOR UPDATE`, projectID, postID,
	).Scan(&state, &status, &linked)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrFeedbackPostNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update feedback post error: %w", err)
	}
	if state == thunderdome.FeedbackStateMerged {
		return nil, thunderdome.ErrFeedbackPostInvalid
	}
	if patch.Status != nil && linked && *patch.Status != status {
		return nil, thunderdome.ErrFeedbackPostInvalid
	}

	if patch.Title != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.feedback_post SET title = $2 WHERE id = $1`,
			postID, s.plain(*patch.Title)); err != nil {
			return nil, fmt.Errorf("update feedback post error: %w", err)
		}
	}
	if patch.Body != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.feedback_post SET body = $2 WHERE id = $1`,
			postID, s.plain(*patch.Body)); err != nil {
			return nil, fmt.Errorf("update feedback post error: %w", err)
		}
	}
	if patch.CategoryID != nil {
		var category any
		if *patch.CategoryID != "" {
			category = *patch.CategoryID
			var found bool
			if err := tx.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM thunderdome.feedback_category WHERE project_id = $1 AND id = $2)`,
				projectID, *patch.CategoryID).Scan(&found); err != nil {
				return nil, fmt.Errorf("update feedback post error: %w", err)
			}
			if !found {
				return nil, thunderdome.ErrFeedbackCategoryNotFound
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.feedback_post SET category_id = $2 WHERE id = $1`,
			postID, category); err != nil {
			return nil, fmt.Errorf("update feedback post error: %w", err)
		}
	}
	if patch.State != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.feedback_post SET state = $2 WHERE id = $1`,
			postID, *patch.State); err != nil {
			return nil, fmt.Errorf("update feedback post error: %w", err)
		}
	}
	if patch.Status != nil && *patch.Status != status {
		if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.feedback_post SET status = $2 WHERE id = $1`,
			postID, *patch.Status); err != nil {
			return nil, fmt.Errorf("update feedback post error: %w", err)
		}
		if err := s.queueEmails(ctx, tx, []string{postID}, *patch.Status); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.feedback_post SET updated_at = NOW() WHERE id = $1`,
		postID); err != nil {
		return nil, fmt.Errorf("update feedback post error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("update feedback post error: %w", err)
	}

	return s.GetFeedbackPost(ctx, projectID, postID)
}

// LinkFeedbackPost ties a post to a work item or a release of its project, or to neither, and has it take on the
// status of the work
func (s *Service) LinkFeedbackPost(ctx context.Context, projectID string, postID string,
	input thunderdome.FeedbackLinkInput,
) (*thunderdome.FeedbackPost, error) {
	if input.ItemID != "" && input.ReleaseID != "" {
		return nil, thunderdome.ErrFeedbackLinkInvalid
	}
	if input.ItemID != "" {
		var found bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_item WHERE project_id = $1 AND id = $2)`,
			projectID, input.ItemID).Scan(&found); err != nil {
			return nil, fmt.Errorf("link feedback post error: %w", err)
		}
		if !found {
			return nil, thunderdome.ErrFeedbackLinkInvalid
		}
	}
	if input.ReleaseID != "" {
		var found bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_release WHERE project_id = $1 AND id = $2)`,
			projectID, input.ReleaseID).Scan(&found); err != nil {
			return nil, fmt.Errorf("link feedback post error: %w", err)
		}
		if !found {
			return nil, thunderdome.ErrFeedbackLinkInvalid
		}
	}

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.feedback_post SET item_id = NULLIF($3, '')::uuid, release_id = NULLIF($4, '')::uuid,
			updated_at = NOW()
		WHERE project_id = $1 AND id = $2 AND state <> 'merged'`,
		projectID, postID, input.ItemID, input.ReleaseID)
	if err != nil {
		return nil, fmt.Errorf("link feedback post error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return nil, errors.Join(thunderdome.ErrFeedbackPostNotFound, err)
	}
	if err := s.SyncFeedbackStatuses(ctx); err != nil {
		return nil, err
	}

	return s.GetFeedbackPost(ctx, projectID, postID)
}

// MergeFeedbackPost folds a post into another that asks for the same, which takes its votes and followers
func (s *Service) MergeFeedbackPost(ctx context.Context, projectID string, postID string, intoID string,
) (*thunderdome.FeedbackPost, error) {
	if postID == intoID {
		return nil, thunderdome.ErrFeedbackMergeInvalid
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, state FROM thunderdome.feedback_post WHERE project_id = $1 AND id = ANY($2) ORDER BY id FOR UPDATE`,
		projectID, []string{postID, intoID})
	if err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	states := make(map[string]string, 2)
	for rows.Next() {
		var id, state string
		if err := rows.Scan(&id, &state); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("merge feedback post error: %w", err)
		}
		states[id] = state
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	if len(states) != 2 {
		return nil, thunderdome.ErrFeedbackPostNotFound
	}
	if states[postID] == thunderdome.FeedbackStateMerged || states[intoID] == thunderdome.FeedbackStateMerged {
		return nil, thunderdome.ErrFeedbackMergeInvalid
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.feedback_vote (post_id, voter_key, created_at)
		SELECT $2, voter_key, created_at FROM thunderdome.feedback_vote WHERE post_id = $1
		ON CONFLICT DO NOTHING`, postID, intoID); err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	// followers keep their unsubscribe links, those the other post already has are dropped
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.feedback_subscriber s SET post_id = $2 WHERE s.post_id = $1
			AND NOT EXISTS (SELECT 1 FROM thunderdome.feedback_subscriber o
				WHERE o.post_id = $2 AND LOWER(o.email) = LOWER(s.email))`, postID, intoID); err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.feedback_subscriber WHERE post_id = $1`,
		postID); err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.feedback_post SET merged_into_id = $2 WHERE merged_into_id = $1`, postID, intoID,
	); err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.feedback_post SET state = 'merged', merged_into_id = $2, item_id = NULL, release_id = NULL,
			updated_at = NOW() WHERE id = $1`, postID, intoID); err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.feedback_post SET updated_at = NOW(),
			vote_count = (SELECT COUNT(*) FROM thunderdome.feedback_vote WHERE post_id = $1) WHERE id = $1`, intoID,
	); err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("merge feedback post error: %w", err)
	}

	return s.GetFeedbackPost(ctx, projectID, intoID)
}

// DeleteFeedbackPost removes a post, with its votes and followers
func (s *Service) DeleteFeedbackPost(ctx context.Context, projectID string, postID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.feedback_post WHERE project_id = $1 AND id = $2`, projectID, postID)
	if err != nil {
		return fmt.Errorf("delete feedback post error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrFeedbackPostNotFound, err)
	}

	return nil
}

// GetItemFeedbackSummary counts what the portal's posts linked to a work item got, for those who work on it
func (s *Service) GetItemFeedbackSummary(ctx context.Context, projectID string, itemID string,
) (*thunderdome.FeedbackItemSummary, error) {
	summary := &thunderdome.FeedbackItemSummary{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(DISTINCT p.id), COUNT(v.voter_key), COUNT(DISTINCT v.voter_key)
		FROM thunderdome.feedback_post p
		LEFT JOIN thunderdome.feedback_vote v ON v.post_id = p.id
		WHERE p.project_id = $1 AND p.item_id = $2 AND p.state IN ('open', 'closed')`, projectID, itemID,
	).Scan(&summary.Posts, &summary.Votes, &summary.Requesters)
	if err != nil {
		return nil, fmt.Errorf("get item feedback summary error: %w", err)
	}

	return summary, nil
}
