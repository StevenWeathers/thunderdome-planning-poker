package subscription

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CheckActiveSubscriber looks for an active subscription for the user
// also checks if the user belongs to a team or organization with an active subscription
func (s *Service) CheckActiveSubscriber(ctx context.Context, userID string) error {
	count := 0

	err := s.DB.QueryRowContext(ctx,
		`
				WITH user_teams AS (
					SELECT team_id FROM thunderdome.active_team_user WHERE user_id = $1
				),
				user_organizations AS (
					SELECT organization_id FROM thunderdome.active_organization_user WHERE user_id = $1
				)
				SELECT count(id)
 				FROM thunderdome.subscription
 				WHERE (user_id = $1 AND active = true AND expires > NOW())
 				OR (team_id IN (SELECT team_id FROM user_teams) AND active = true AND expires > NOW())
 				OR (organization_id IN (SELECT organization_id FROM user_organizations) AND active = true AND expires > NOW());
				`,
		userID,
	).Scan(&count)
	if err != nil {
		return fmt.Errorf("error encountered finding users %s active subscriptions:  %v", userID, err)
	}

	if count == 0 {
		return fmt.Errorf("no active subscription(s) found for user id  %s", userID)
	}

	return nil
}

// GetActiveSubscriptionsByUserID retrieves all active subscriptions for a user.
func (s *Service) GetActiveSubscriptionsByUserID(ctx context.Context, userID string) ([]thunderdome.Subscription, error) {
	subs := make([]thunderdome.Subscription, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, user_id, COALESCE(team_id::text, ''), COALESCE(organization_id::text, ''),
				customer_id, subscription_id, active, type, expires, created_date, updated_date
 				FROM thunderdome.subscription WHERE user_id = $1 AND active = true AND expires > NOW();`,
		userID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return subs, nil
		}

		return subs, fmt.Errorf("error getting user %s subscriptions:  %v", userID, err)
	}

	defer rows.Close()
	for rows.Next() {
		var sub thunderdome.Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.UserID,
			&sub.TeamID,
			&sub.OrganizationID,
			&sub.CustomerID,
			&sub.SubscriptionID,
			&sub.Active,
			&sub.Type,
			&sub.Expires,
			&sub.CreatedDate,
			&sub.UpdatedDate,
		); err != nil {
			return subs, fmt.Errorf("error getting user %s subscriptions:  %v", userID, err)
		}

		subs = append(subs, sub)
	}

	return subs, nil
}

// GetSubscriptionByID retrieves a subscription by its ID.
func (s *Service) GetSubscriptionByID(ctx context.Context, subscriptionID string) (thunderdome.Subscription, error) {
	sub := thunderdome.Subscription{}

	err := s.DB.QueryRowContext(ctx,
		`SELECT s.id, s.user_id, COALESCE(team_id::text, ''), COALESCE(organization_id::text, ''), s.customer_id, s.subscription_id, s.active, s.type, s.expires,
 				s.created_date, s.updated_date, u.id, u.name, COALESCE(u.email, '')
 				FROM thunderdome.subscription s
 				LEFT JOIN thunderdome.users u ON s.user_id = u.id
 				WHERE s.id = $1;`,
		subscriptionID,
	).Scan(
		&sub.ID, &sub.UserID, &sub.TeamID, &sub.OrganizationID, &sub.CustomerID, &sub.SubscriptionID,
		&sub.Active, &sub.Type, &sub.Expires, &sub.CreatedDate, &sub.UpdatedDate,
		&sub.User.ID, &sub.User.Name, &sub.User.Email,
	)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return sub, fmt.Errorf("subscription not found %s", subscriptionID)
	case err != nil:
		return sub, fmt.Errorf("error encountered finding subscription: %v", err)
	}

	return sub, nil
}

// GetSubscriptionBySubscriptionID retrieves a subscription by its subscription ID.
func (s *Service) GetSubscriptionBySubscriptionID(ctx context.Context, subscriptionID string) (thunderdome.Subscription, error) {
	sub := thunderdome.Subscription{}

	err := s.DB.QueryRowContext(ctx,
		`SELECT id, user_id, COALESCE(team_id::text, ''), COALESCE(organization_id::text, ''), customer_id, subscription_id, active, type, expires, created_date, updated_date
 				FROM thunderdome.subscription WHERE subscription_id = $1;`,
		subscriptionID,
	).Scan(
		&sub.ID, &sub.UserID, &sub.TeamID, &sub.OrganizationID,
		&sub.CustomerID, &sub.SubscriptionID, &sub.Active, &sub.Type, &sub.Expires,
		&sub.CreatedDate, &sub.UpdatedDate,
	)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return sub, fmt.Errorf("no subscription %s", subscriptionID)
	case err != nil:
		return sub, fmt.Errorf("error encountered finding subscription: %v", err)
	}

	return sub, nil
}

// CreateSubscription creates a new subscription in the database.
// Guests can't own one, so for a guest or unknown user it returns ErrSubscriptionUserNotRegistered.
func (s *Service) CreateSubscription(ctx context.Context, subscription thunderdome.Subscription) (thunderdome.Subscription, error) {
	sub := thunderdome.Subscription{}

	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.subscription
				(user_id, team_id, organization_id, customer_id, subscription_id, type, expires)
				SELECT u.id, NULLIF($2::text,'')::uuid, NULLIF($3::text,'')::uuid, $4, $5, $6, $7
				FROM thunderdome.users u WHERE u.id = $1 AND u.type <> 'GUEST'
				RETURNING id, user_id, COALESCE(team_id::text, ''), COALESCE(organization_id::text, ''), customer_id, subscription_id, active, type, expires, created_date, updated_date;`,
		subscription.UserID, subscription.TeamID, subscription.OrganizationID,
		subscription.CustomerID, subscription.SubscriptionID, subscription.Type, subscription.Expires,
	).Scan(
		&sub.ID, &sub.UserID, &sub.TeamID, &sub.OrganizationID,
		&sub.CustomerID, &sub.SubscriptionID, &sub.Active, &sub.Type, &sub.Expires,
		&sub.CreatedDate, &sub.UpdatedDate,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return sub, thunderdome.ErrSubscriptionUserNotRegistered
	}
	if err != nil {
		return sub, fmt.Errorf("error encountered creating subscription: %v", err)
	}

	return sub, nil
}

// UpdateSubscription updates an existing subscription in the database, the owner doesn't change.
// A UserID that isn't the owner's returns ErrSubscriptionUserNotRegistered if it is a guest or unknown. The owner's
// passes, so that what a guest owned before that was refused can still be updated.
func (s *Service) UpdateSubscription(ctx context.Context, subscriptionID string, subscription thunderdome.Subscription) (thunderdome.Subscription, error) {
	sub := thunderdome.Subscription{}

	err := s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.subscription SET customer_id = $2, subscription_id = $3, active = $4,
 				type = $5, expires = $6, team_id = NULLIF($7::text,'')::uuid, organization_id = NULLIF($8::text,'')::uuid,
 				updated_date = NOW()
 				WHERE id = $1 AND ($9::text = '' OR user_id = NULLIF($9::text, '')::uuid OR EXISTS (
					SELECT 1 FROM thunderdome.users u WHERE u.id = NULLIF($9::text, '')::uuid AND u.type <> 'GUEST'))
				RETURNING id, user_id, COALESCE(team_id::text, ''), COALESCE(organization_id::text, ''), customer_id, subscription_id, active, type, expires, created_date, updated_date;`,
		subscriptionID, subscription.CustomerID, subscription.SubscriptionID, subscription.Active,
		subscription.Type, subscription.Expires, subscription.TeamID, subscription.OrganizationID,
		subscription.UserID,
	).Scan(
		&sub.ID, &sub.UserID, &sub.TeamID, &sub.OrganizationID,
		&sub.CustomerID, &sub.SubscriptionID, &sub.Active, &sub.Type, &sub.Expires,
		&sub.CreatedDate, &sub.UpdatedDate,
	)
	if errors.Is(err, sql.ErrNoRows) {
		// either there is no such subscription or the owner was refused
		if _, getErr := s.GetSubscriptionByID(ctx, subscriptionID); getErr == nil {
			return sub, thunderdome.ErrSubscriptionUserNotRegistered
		}
	}
	if err != nil {
		return sub, fmt.Errorf("error encountered updating subscription: %v", err)
	}

	return sub, nil
}

func (s *Service) GetSubscriptions(ctx context.Context, filter thunderdome.SubscriptionFilter, limit int, offset int) ([]thunderdome.Subscription, int, error) {
	var count int

	const where = `
		WHERE ($1::text = '' OR CASE $1::text
				WHEN 'active' THEN s.active AND s.expires > NOW()
				WHEN 'expiring' THEN s.active AND s.expires > NOW() AND s.expires <= NOW() + make_interval(days => $6)
				WHEN 'expired' THEN s.active AND s.expires <= NOW()
				WHEN 'inactive' THEN NOT s.active
			END)
			AND ($2::text = '' OR s.type = $2::text)
			AND ($3::text = '' OR s.user_id = NULLIF($3::text, '')::uuid)
			AND ($4::text = '' OR s.team_id = NULLIF($4::text, '')::uuid OR s.organization_id = (
				SELECT COALESCE(t.organization_id, od.organization_id)
				FROM thunderdome.team t
				LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
				WHERE t.id = NULLIF($4::text, '')::uuid
			))
			AND ($5::text = '' OR s.organization_id = NULLIF($5::text, '')::uuid)`
	args := []any{
		filter.Status, filter.Type, filter.UserID, filter.TeamID, filter.OrganizationID,
		thunderdome.SubscriptionExpiringDays,
	}

	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.subscription s`+where,
		args...,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("error counting subscriptions: %w", err)
	}

	subs := make([]thunderdome.Subscription, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT s.id, s.user_id, COALESCE(s.team_id::text, ''), COALESCE(s.organization_id::text, ''),
 				s.customer_id, s.subscription_id, s.active, s.type, s.expires,
 				s.created_date, s.updated_date, u.id, u.name, COALESCE(u.email, '')
 				FROM thunderdome.subscription s
 				LEFT JOIN thunderdome.users u ON s.user_id = u.id`+where+`
 				ORDER BY s.created_date ASC LIMIT $7 OFFSET $8;`,
		append(args, limit, offset)...,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return subs, count, nil
		}

		return subs, count, fmt.Errorf("error getting subscriptions:  %v", err)
	}

	defer rows.Close()
	for rows.Next() {
		var sub thunderdome.Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.UserID,
			&sub.TeamID,
			&sub.OrganizationID,
			&sub.CustomerID,
			&sub.SubscriptionID,
			&sub.Active,
			&sub.Type,
			&sub.Expires,
			&sub.CreatedDate,
			&sub.UpdatedDate,
			&sub.User.ID,
			&sub.User.Name,
			&sub.User.Email,
		); err != nil {
			return subs, count, fmt.Errorf("error getting subscriptions:  %v", err)
		}

		subs = append(subs, sub)
	}
	if err := rows.Err(); err != nil {
		return subs, count, fmt.Errorf("error getting subscriptions: %w", err)
	}

	return subs, count, nil
}

// DeleteSubscription removes a subscription from the database.
func (s *Service) DeleteSubscription(ctx context.Context, id string) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.subscription WHERE id = $1;`,
		id); err != nil {
		return fmt.Errorf("error deleting subscription: %v", err)
	}

	return nil
}

// ProjectIsSubscribed checks if a project is subscribed to any active subscriptions.
func (s *Service) ProjectIsSubscribed(ctx context.Context, projectID string) (bool, error) {
	var subscribed bool

	// A team subscription covers the team's projects. An organization subscription covers the projects of the
	// organization, its departments and its teams.
	err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			JOIN thunderdome.subscription s ON s.team_id = p.team_id
				OR s.organization_id = COALESCE(p.organization_id, t.organization_id, od.organization_id)
			WHERE p.id = $1 AND s.active = TRUE AND s.expires > CURRENT_TIMESTAMP
		)`,
		projectID,
	).Scan(&subscribed)
	if err != nil {
		return false, fmt.Errorf("error getting project subscription: %v", err)
	}

	return subscribed, nil
}
