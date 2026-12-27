// Package feedback holds the public feedback portals of projects: the posts people make, their votes, who follows each
// post, and the emails that tell them of its progress.
package feedback

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"math/big"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the PostgreSQL implementation of the feedback portal data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	// HTMLSanitizerPolicy strips markup from what the public sends, which is kept as plain text
	HTMLSanitizerPolicy *bluemonday.Policy
	// NotifyByEmail keeps the emails to send when a post changes status, which is only where mail is sent
	NotifyByEmail bool
	// SubscriptionsEnabled sends emails only for the portals of subscribed projects
	SubscriptionsEnabled bool
}

const slugAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// plain strips markup from text the public sent
func (s *Service) plain(text string) string {
	if s.HTMLSanitizerPolicy == nil {
		return text
	}

	return html.UnescapeString(s.HTMLSanitizerPolicy.Sanitize(text))
}

// newSlug makes up an address no one has asked for
func newSlug() (string, error) {
	slug := make([]byte, 10)
	for i := range slug {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(slugAlphabet))))
		if err != nil {
			return "", fmt.Errorf("make feedback slug error: %w", err)
		}
		slug[i] = slugAlphabet[n.Int64()]
	}

	return string(slug), nil
}

// newToken makes up the secret of an unsubscribe link
func newToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("make feedback token error: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// GetFeedbackPortal gets how a project's portal is set up. A project that never set one up has it off.
func (s *Service) GetFeedbackPortal(ctx context.Context, projectID string) (*thunderdome.FeedbackPortal, error) {
	portal := &thunderdome.FeedbackPortal{ProjectID: projectID, Moderate: true}
	var lockedAt sql.NullTime
	var lockReason string
	err := s.DB.QueryRowContext(ctx,
		`SELECT enabled, slug, title, description, moderate, require_login, share_locked_at, share_lock_reason
		FROM thunderdome.feedback_portal WHERE project_id = $1`,
		projectID,
	).Scan(&portal.Enabled, &portal.Slug, &portal.Title, &portal.Description, &portal.Moderate, &portal.RequireLogin,
		&lockedAt, &lockReason)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get feedback portal error: %w", err)
	}

	portal.Lock = thunderdome.NewShareLock(lockedAt.Time, lockReason)

	categories, err := s.listCategories(ctx, projectID)
	if err != nil {
		return nil, err
	}
	portal.Categories = categories
	if portal.Blocked, err = s.blockedCounts(ctx, projectID); err != nil {
		return nil, err
	}

	return portal, nil
}

// RecordFeedbackBlocked counts a post or vote the checks against bots turned away
func (s *Service) RecordFeedbackBlocked(ctx context.Context, projectID string, reason string) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.feedback_blocked (project_id, reason, total) VALUES ($1, $2, 1)
		ON CONFLICT (project_id, day, reason) DO UPDATE SET total = thunderdome.feedback_blocked.total + 1`,
		projectID, reason); err != nil {
		return fmt.Errorf("record feedback blocked error: %w", err)
	}

	return nil
}

// blockedCounts sums what was turned away lately, by reason
func (s *Service) blockedCounts(ctx context.Context, projectID string) (thunderdome.FeedbackBlockedCounts, error) {
	counts := thunderdome.FeedbackBlockedCounts{}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT reason, SUM(total)::int FROM thunderdome.feedback_blocked
		WHERE project_id = $1 AND day > CURRENT_DATE - $2::int GROUP BY reason`,
		projectID, thunderdome.FeedbackBlockedDays)
	if err != nil {
		return nil, fmt.Errorf("get feedback blocked counts error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var reason string
		var total int
		if err := rows.Scan(&reason, &total); err != nil {
			return nil, fmt.Errorf("scan feedback blocked count error: %w", err)
		}
		counts[reason] = total
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get feedback blocked counts error: %w", err)
	}

	return counts, nil
}

func (s *Service) listCategories(ctx context.Context, projectID string) ([]*thunderdome.FeedbackCategory, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, name, position FROM thunderdome.feedback_category WHERE project_id = $1
		ORDER BY position, LOWER(name)`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list feedback categories error: %w", err)
	}
	defer rows.Close()

	categories := make([]*thunderdome.FeedbackCategory, 0)
	for rows.Next() {
		category := &thunderdome.FeedbackCategory{}
		if err := rows.Scan(&category.ID, &category.Name, &category.Position); err != nil {
			return nil, fmt.Errorf("scan feedback category error: %w", err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list feedback categories error: %w", err)
	}

	return categories, nil
}

// SaveFeedbackPortal sets up a project's portal. It is given an address when it has none and none is asked for. One
// an admin locked can't be turned on, though the rest of it can change.
func (s *Service) SaveFeedbackPortal(ctx context.Context, projectID string, input thunderdome.FeedbackPortalInput,
) (*thunderdome.FeedbackPortal, error) {
	slug := input.Slug
	if slug == "" {
		err := s.DB.QueryRowContext(ctx,
			`SELECT slug FROM thunderdome.feedback_portal WHERE project_id = $1`, projectID).Scan(&slug)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("save feedback portal error: %w", err)
		}
	}

	// a made up address can in theory be taken, so it is tried again a few times
	for attempt := 0; ; attempt++ {
		candidate := slug
		if candidate == "" {
			var err error
			if candidate, err = newSlug(); err != nil {
				return nil, err
			}
		}
		result, err := s.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.feedback_portal (project_id, enabled, slug, title, description, moderate, require_login)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (project_id) DO UPDATE SET enabled = EXCLUDED.enabled, slug = EXCLUDED.slug,
				title = EXCLUDED.title, description = EXCLUDED.description, moderate = EXCLUDED.moderate, require_login = EXCLUDED.require_login,
				updated_at = NOW()
			WHERE feedback_portal.share_locked_at IS NULL OR feedback_portal.enabled OR NOT EXCLUDED.enabled`,
			projectID, input.Enabled, candidate, input.Title, input.Description, input.Moderate, input.RequireLogin)
		if err == nil {
			count, err := result.RowsAffected()
			if err != nil {
				return nil, fmt.Errorf("save feedback portal error: %w", err)
			}
			if count == 0 {
				return nil, thunderdome.ErrPublicLinkLocked
			}
			break
		}
		if !isUniqueViolation(err) {
			return nil, fmt.Errorf("save feedback portal error: %w", err)
		}
		if slug != "" || attempt >= 4 {
			return nil, thunderdome.ErrFeedbackSlugTaken
		}
	}

	return s.GetFeedbackPortal(ctx, projectID)
}

// CreateFeedbackCategory adds a category to a project's portal
func (s *Service) CreateFeedbackCategory(ctx context.Context, projectID string, input thunderdome.FeedbackCategoryInput,
) (*thunderdome.FeedbackCategory, error) {
	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.feedback_category WHERE project_id = $1`, projectID).Scan(&count); err != nil {
		return nil, fmt.Errorf("create feedback category error: %w", err)
	}
	if count >= thunderdome.FeedbackMaxCategories {
		return nil, thunderdome.ErrFeedbackLimitReached
	}

	category := &thunderdome.FeedbackCategory{Name: input.Name, Position: count}
	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.feedback_category (project_id, name, position) VALUES ($1, $2, $3) RETURNING id`,
		projectID, input.Name, count).Scan(&category.ID)
	if isUniqueViolation(err) {
		return nil, thunderdome.ErrFeedbackCategoryExists
	}
	if err != nil {
		return nil, fmt.Errorf("create feedback category error: %w", err)
	}

	return category, nil
}

// UpdateFeedbackCategory renames a category
func (s *Service) UpdateFeedbackCategory(ctx context.Context, projectID string, categoryID string,
	input thunderdome.FeedbackCategoryInput,
) (*thunderdome.FeedbackCategory, error) {
	category := &thunderdome.FeedbackCategory{}
	err := s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.feedback_category SET name = $3 WHERE project_id = $1 AND id = $2
		RETURNING id, name, position`, projectID, categoryID, input.Name,
	).Scan(&category.ID, &category.Name, &category.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrFeedbackCategoryNotFound
	}
	if isUniqueViolation(err) {
		return nil, thunderdome.ErrFeedbackCategoryExists
	}
	if err != nil {
		return nil, fmt.Errorf("update feedback category error: %w", err)
	}

	return category, nil
}

// DeleteFeedbackCategory removes a category, leaving its posts without one
func (s *Service) DeleteFeedbackCategory(ctx context.Context, projectID string, categoryID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.feedback_category WHERE project_id = $1 AND id = $2`, projectID, categoryID)
	if err != nil {
		return fmt.Errorf("delete feedback category error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrFeedbackCategoryNotFound, err)
	}

	return nil
}
