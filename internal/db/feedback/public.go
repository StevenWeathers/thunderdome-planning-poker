package feedback

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// openPortal is the condition of a portal, queried as `f`, that is on, and whose project is neither archived nor has
// Feedback turned off
const openPortal = `f.enabled
	AND EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = f.project_id AND ` + project.Active + `)
	AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature od
		WHERE od.project_id = f.project_id AND od.feature = '` + thunderdome.ProjectFeatureFeedback + `')`

// servedPortal is the condition of a portal the public is served: an open one that no admin locked. The HTTP layer also
// asks that its project is subscribed.
const servedPortal = openPortal + ` AND f.share_locked_at IS NULL`

// FeedbackPortalProject finds the project whose portal is at an address, when the portal is served
func (s *Service) FeedbackPortalProject(ctx context.Context, slug string) (string, error) {
	var projectID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT f.project_id FROM thunderdome.feedback_portal f WHERE LOWER(f.slug) = LOWER($1) AND `+servedPortal, slug,
	).Scan(&projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrFeedbackPortalNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find feedback portal error: %w", err)
	}

	return projectID, nil
}

// GetPublicFeedbackPortal gets what anyone sees of a project's portal
func (s *Service) GetPublicFeedbackPortal(ctx context.Context, projectID string,
) (*thunderdome.FeedbackPublicPortal, error) {
	portal := &thunderdome.FeedbackPublicPortal{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT f.slug, p.name, f.title, f.description, f.moderate, f.require_login,
			EXISTS (`+publishedNotes+` AND n.project_id = f.project_id)
		FROM thunderdome.feedback_portal f JOIN thunderdome.project p ON p.id = f.project_id
		WHERE f.project_id = $1 AND `+servedPortal, projectID,
	).Scan(&portal.Slug, &portal.ProjectName, &portal.Title, &portal.Description, &portal.Moderated,
		&portal.RequireLogin, &portal.HasReleaseNotes)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrFeedbackPortalNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get public feedback portal error: %w", err)
	}

	categories, err := s.listCategories(ctx, projectID)
	if err != nil {
		return nil, err
	}
	portal.Categories = categories

	return portal, nil
}

const publicSelect = `SELECT p.id, p.title, p.body, p.status, p.state = 'closed', COALESCE(p.category_id::text, ''),
		COALESCE(c.name, ''), p.author_name, p.vote_count,
		$2 <> '' AND EXISTS (SELECT 1 FROM thunderdome.feedback_vote v WHERE v.post_id = p.id AND v.voter_key = $2),
		p.created_at,
		COALESCE((SELECT n.release_id::text ` + publishedNotesFrom + `
				WHERE p.status = 'shipped' AND n.project_id = p.project_id AND ` + publishedNotesWhere + `
					AND n.release_id = COALESCE(p.release_id,
						(SELECT i.release_id FROM thunderdome.project_item i WHERE i.id = p.item_id))), '')
		FROM thunderdome.feedback_post p
	LEFT JOIN thunderdome.feedback_category c ON c.id = p.category_id`

func scanPublicPost(row interface{ Scan(dest ...any) error }) (*thunderdome.FeedbackPublicPost, error) {
	post := &thunderdome.FeedbackPublicPost{}
	err := row.Scan(&post.ID, &post.Title, &post.Body, &post.Status, &post.Closed, &post.CategoryID,
		&post.CategoryName, &post.AuthorName, &post.VoteCount, &post.Voted, &post.CreatedAt,
		&post.ReleaseNotesID)

	return post, err
}

// ListPublicFeedbackPosts lists the posts a portal shows: those that were approved, as people asked for them
func (s *Service) ListPublicFeedbackPosts(ctx context.Context, projectID string, query thunderdome.FeedbackPublicQuery,
) (*thunderdome.FeedbackPublicPage, error) {
	query.Normalize()
	search := ""
	if query.Search != "" {
		search = likePattern(query.Search)
	}
	filter := `p.project_id = $1 AND p.state IN ('open', 'closed')
		AND ($3 = '' OR p.title ILIKE $3 OR p.body ILIKE $3)
		AND ($4 = '' OR p.category_id::text = $4) AND ($5 = '' OR p.status = $5)`
	order := `p.vote_count DESC, p.created_at DESC`
	if query.Sort == thunderdome.FeedbackSortRecent {
		order = `p.created_at DESC`
	}

	page := &thunderdome.FeedbackPublicPage{Posts: make([]*thunderdome.FeedbackPublicPost, 0)}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.feedback_post p WHERE `+filter+` AND $2::text IS NOT NULL`,
		projectID, query.VoterKey, search, query.CategoryID, query.Status).Scan(&page.Total); err != nil {
		return nil, fmt.Errorf("count public feedback posts error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		publicSelect+` WHERE `+filter+` ORDER BY `+order+` LIMIT $6 OFFSET $7`,
		projectID, query.VoterKey, search, query.CategoryID, query.Status, query.Limit, query.Offset)
	if err != nil {
		return nil, fmt.Errorf("list public feedback posts error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		post, err := scanPublicPost(rows)
		if err != nil {
			return nil, fmt.Errorf("scan public feedback post error: %w", err)
		}
		page.Posts = append(page.Posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list public feedback posts error: %w", err)
	}

	return page, nil
}

func (s *Service) getPublicPost(ctx context.Context, projectID string, postID string, voterKey string,
) (*thunderdome.FeedbackPublicPost, error) {
	post, err := scanPublicPost(s.DB.QueryRowContext(ctx,
		publicSelect+` WHERE p.project_id = $1 AND p.id = $3 AND p.state IN ('open', 'closed')`,
		projectID, voterKey, postID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrFeedbackPostNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get public feedback post error: %w", err)
	}

	return post, nil
}

// subscribe has the address told of a post's progress, once
func subscribe(ctx context.Context, tx *sql.Tx, postID string, email string) error {
	if email == "" {
		return nil
	}
	token, err := newToken()
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.feedback_subscriber (post_id, email, token) VALUES ($1, $2, $3)
		ON CONFLICT (post_id, LOWER(email)) DO NOTHING`, postID, email, token); err != nil {
		return fmt.Errorf("subscribe to feedback post error: %w", err)
	}

	return nil
}

func recount(ctx context.Context, tx *sql.Tx, postID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.feedback_post SET
			vote_count = (SELECT COUNT(*) FROM thunderdome.feedback_vote WHERE post_id = $1) WHERE id = $1`,
		postID); err != nil {
		return fmt.Errorf("count feedback votes error: %w", err)
	}

	return nil
}

// CreateFeedbackPost takes a post from the public. It waits for a moderator when the portal has them approve posts,
// and the person who made it votes for it.
func (s *Service) CreateFeedbackPost(ctx context.Context, projectID string, input thunderdome.FeedbackPostInput,
	voter thunderdome.FeedbackVoter,
) (*thunderdome.FeedbackSubmission, error) {
	title := s.plain(input.Title)
	if title == "" {
		return nil, thunderdome.ErrFeedbackPostInvalid
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create feedback post error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var moderate bool
	err = tx.QueryRowContext(ctx,
		`SELECT f.moderate FROM thunderdome.feedback_portal f WHERE f.project_id = $1 AND `+servedPortal, projectID,
	).Scan(&moderate)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrFeedbackPortalNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("create feedback post error: %w", err)
	}

	state := thunderdome.FeedbackStateOpen
	// a post the checks doubt waits for a moderator even where the portal doesn't ask for it, and takes a place in the
	// queue like any other
	if moderate || input.Hold {
		state = thunderdome.FeedbackStatePending
		var waiting int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.feedback_post WHERE project_id = $1 AND state = 'pending'`, projectID,
		).Scan(&waiting); err != nil {
			return nil, fmt.Errorf("create feedback post error: %w", err)
		}
		if waiting >= thunderdome.FeedbackMaxPendingPosts {
			return nil, thunderdome.ErrFeedbackQueueFull
		}
	}

	if input.CategoryID != "" {
		var found bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.feedback_category WHERE project_id = $1 AND id = $2)`,
			projectID, input.CategoryID).Scan(&found); err != nil {
			return nil, fmt.Errorf("create feedback post error: %w", err)
		}
		if !found {
			return nil, thunderdome.ErrFeedbackCategoryNotFound
		}
	}

	name := s.plain(input.AuthorName)
	if name == "" {
		name = voter.Name
	}
	email := voter.Email
	if email == "" {
		email = input.AuthorEmail
	}

	var postID string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.feedback_post
			(project_id, category_id, title, body, state, author_name, author_email, author_user_id)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, NULLIF($7, ''), NULLIF($8, '')::uuid) RETURNING id`,
		projectID, input.CategoryID, title, s.plain(input.Body), state, name, email, voter.UserID,
	).Scan(&postID)
	if err != nil {
		return nil, fmt.Errorf("create feedback post error: %w", err)
	}
	if voter.Key != "" {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.feedback_vote (post_id, voter_key) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			postID, voter.Key); err != nil {
			return nil, fmt.Errorf("create feedback post error: %w", err)
		}
		if err := recount(ctx, tx, postID); err != nil {
			return nil, err
		}
	}
	if err := subscribe(ctx, tx, postID, email); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create feedback post error: %w", err)
	}

	submission := &thunderdome.FeedbackSubmission{Pending: state == thunderdome.FeedbackStatePending}
	if !submission.Pending {
		if submission.Post, err = s.getPublicPost(ctx, projectID, postID, voter.Key); err != nil {
			return nil, err
		}
	}

	return submission, nil
}

// VoteFeedbackPost counts a vote for a post, once per voter
func (s *Service) VoteFeedbackPost(ctx context.Context, projectID string, postID string, voter thunderdome.FeedbackVoter,
) (*thunderdome.FeedbackPublicPost, error) {
	if voter.Key == "" {
		return nil, thunderdome.ErrFeedbackPostInvalid
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("vote for feedback post error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockOpenPost(ctx, tx, projectID, postID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.feedback_vote (post_id, voter_key) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		postID, voter.Key); err != nil {
		return nil, fmt.Errorf("vote for feedback post error: %w", err)
	}
	if err := recount(ctx, tx, postID); err != nil {
		return nil, err
	}
	if err := subscribe(ctx, tx, postID, voter.Email); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("vote for feedback post error: %w", err)
	}

	return s.getPublicPost(ctx, projectID, postID, voter.Key)
}

// RemoveFeedbackVote takes a voter's vote back
func (s *Service) RemoveFeedbackVote(ctx context.Context, projectID string, postID string, voterKey string,
) (*thunderdome.FeedbackPublicPost, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("remove feedback vote error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockOpenPost(ctx, tx, projectID, postID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.feedback_vote WHERE post_id = $1 AND voter_key = $2`, postID, voterKey); err != nil {
		return nil, fmt.Errorf("remove feedback vote error: %w", err)
	}
	if err := recount(ctx, tx, postID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("remove feedback vote error: %w", err)
	}

	return s.getPublicPost(ctx, projectID, postID, voterKey)
}

// lockOpenPost holds a post that is shown and takes votes, on a portal that is served
func lockOpenPost(ctx context.Context, tx *sql.Tx, projectID string, postID string) error {
	var state string
	// the portal may have closed since the request found it
	var served bool
	err := tx.QueryRowContext(ctx,
		`SELECT state, EXISTS (SELECT 1 FROM thunderdome.feedback_portal f
			WHERE f.project_id = $1 AND `+servedPortal+`)
		FROM thunderdome.feedback_post WHERE project_id = $1 AND id = $2 FOR UPDATE`, projectID, postID,
	).Scan(&state, &served)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrFeedbackPostNotFound
	}
	if err != nil {
		return fmt.Errorf("lock feedback post error: %w", err)
	}
	if !served {
		return thunderdome.ErrFeedbackPortalNotFound
	}
	switch state {
	case thunderdome.FeedbackStateOpen:
		return nil
	case thunderdome.FeedbackStateClosed:
		return thunderdome.ErrFeedbackPostClosed
	}

	return thunderdome.ErrFeedbackPostNotFound
}

// UnsubscribeFeedback stops the emails to the address an unsubscribe link was sent to, about every post of that
// portal
func (s *Service) UnsubscribeFeedback(ctx context.Context, token string) error {
	if len(token) != thunderdome.FeedbackUnsubscribeTokenLength {
		return thunderdome.ErrFeedbackUnsubscribeNotFound
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.feedback_subscriber s USING thunderdome.feedback_post p, thunderdome.feedback_subscriber t,
			thunderdome.feedback_post tp
		WHERE t.token = $1 AND tp.id = t.post_id AND p.id = s.post_id AND p.project_id = tp.project_id
			AND LOWER(s.email) = LOWER(t.email)`, token)
	if err != nil {
		return fmt.Errorf("unsubscribe feedback error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrFeedbackUnsubscribeNotFound, err)
	}

	return nil
}

// FeedbackPortalRequiresLogin tells whether the portal of a project asks for an account to post and vote
func (s *Service) FeedbackPortalRequiresLogin(ctx context.Context, projectID string) (bool, error) {
	var required bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT f.require_login FROM thunderdome.feedback_portal f WHERE f.project_id = $1 AND `+servedPortal, projectID,
	).Scan(&required)
	if errors.Is(err, sql.ErrNoRows) {
		return false, thunderdome.ErrFeedbackPortalNotFound
	}
	if err != nil {
		return false, fmt.Errorf("get feedback portal login setting error: %w", err)
	}

	return required, nil
}
