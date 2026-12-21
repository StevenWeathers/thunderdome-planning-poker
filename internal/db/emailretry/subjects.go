package emailretry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// queryWanted runs a query for the one row that says a queued email is still wanted, false when there is none
func (s *Service) queryWanted(ctx context.Context, action string, query string, args []any, dest ...any) (bool, error) {
	err := s.DB.QueryRowContext(ctx, query, args...).Scan(dest...)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("email retry %s query error: %w", action, err)
	}

	return true, nil
}

// EmailRetryHealthCheck gets what to invite a member of its team to an open health check with, nil for anyone else
func (s *Service) EmailRetryHealthCheck(
	ctx context.Context, healthCheckID string, email string,
) (*thunderdome.HealthCheckEmail, error) {
	hc := &thunderdome.HealthCheckEmail{}
	ok, err := s.queryWanted(ctx, "health check",
		`SELECT u.name, t.name, h.name, h.deadline
		FROM thunderdome.health_check h
		JOIN thunderdome.team t ON t.id = h.team_id
		JOIN thunderdome.active_team_user tu ON tu.team_id = h.team_id
		JOIN thunderdome.users u ON u.id = tu.user_id
		WHERE h.id = $1 AND u.email = $2 AND u.disabled IS NOT TRUE AND h.deadline > NOW()`,
		[]any{healthCheckID, email}, &hc.UserName, &hc.TeamName, &hc.Name, &hc.Deadline)
	if !ok {
		return nil, err
	}

	return hc, nil
}

// EmailRetryTeam gets the name of a team, empty once it is deleted
func (s *Service) EmailRetryTeam(ctx context.Context, teamID string) (string, error) {
	var name string
	_, err := s.queryWanted(ctx, "team", `SELECT name FROM thunderdome.team WHERE id = $1`, []any{teamID}, &name)

	return name, err
}

// EmailRetryProject gets the name of a project the person still has a role on, empty if they don't
func (s *Service) EmailRetryProject(ctx context.Context, projectID string, email string) (string, error) {
	var name string
	_, err := s.queryWanted(ctx, "project",
		`SELECT p.name
		FROM thunderdome.project p
		JOIN thunderdome.active_project_user pu ON pu.project_id = p.id
		JOIN thunderdome.users u ON u.id = pu.user_id
		WHERE p.id = $1 AND u.email = $2 AND u.disabled IS NOT TRUE`,
		[]any{projectID, email}, &name)

	return name, err
}

// EmailRetrySubmitter is whether a support ticket still exists and its submitter is still told of it at the address
func (s *Service) EmailRetrySubmitter(ctx context.Context, ticketID string, email string) (bool, error) {
	var id string

	return s.queryWanted(ctx, "support ticket",
		`SELECT st.id FROM thunderdome.support_ticket st
		JOIN thunderdome.users u ON u.id = st.user_id
		WHERE st.id = $1 AND u.disabled IS NOT TRUE
			AND CASE WHEN u.type = 'GUEST' THEN st.email ELSE u.email END = $2`,
		[]any{ticketID, email}, &id)
}

// EmailRetryAdmin gets the admin to tell of a support ticket that still exists, nil if they are no longer one
func (s *Service) EmailRetryAdmin(ctx context.Context, ticketID string, email string) (*thunderdome.User, error) {
	admin := &thunderdome.User{Email: email}
	ok, err := s.queryWanted(ctx, "support ticket admin",
		`SELECT u.id, u.name FROM thunderdome.users u
		WHERE u.email = $2 AND u.type = 'ADMIN' AND u.disabled IS NOT TRUE
			AND EXISTS (SELECT 1 FROM thunderdome.support_ticket WHERE id = $1)`,
		[]any{ticketID, email}, &admin.ID, &admin.Name)
	if !ok {
		return nil, err
	}

	return admin, nil
}

// EmailRetrySubscriber gets the name of the person whose subscription is active, or not, as given, empty once that has
// changed
func (s *Service) EmailRetrySubscriber(
	ctx context.Context, email string, subscriptionID string, active bool,
) (string, error) {
	var name string
	_, err := s.queryWanted(ctx, "subscriber",
		`SELECT u.name
		FROM thunderdome.subscription s
		JOIN thunderdome.users u ON u.id = s.user_id
		WHERE u.email = $1 AND u.disabled IS NOT TRUE AND s.subscription_id = $2 AND s.active = $3
		LIMIT 1`,
		[]any{email, subscriptionID, active}, &name)

	return name, err
}
