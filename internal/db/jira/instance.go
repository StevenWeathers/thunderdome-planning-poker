package jira

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Jira instances are the Jira connections, kept in this shape for the jira-instances API

// the columns of a JiraInstance, without its token
const instanceColumns = `id, user_id, base_url, account, provider = '` + thunderdome.ProviderJiraDataCenter + `',
	status, created_at, updated_at`

// limits queries to the Jira connections among all of them
const jiraProviders = `provider IN ('` + thunderdome.ProviderJiraCloud + `', '` + thunderdome.ProviderJiraDataCenter + `')`

type scanner interface{ Scan(dest ...any) error }

func scanInstance(row scanner, extra ...any) (thunderdome.JiraInstance, error) {
	instance := thunderdome.JiraInstance{}
	err := row.Scan(append([]any{
		&instance.ID, &instance.UserID, &instance.Host, &instance.ClientMail, &instance.JiraDataCenter,
		&instance.Status, &instance.CreatedDate, &instance.UpdatedDate,
	}, extra...)...)

	return instance, err
}

// FindInstancesByUserID returns all JiraInstances for a given user ID, without their tokens.
func (s *Service) FindInstancesByUserID(ctx context.Context, userID string) ([]thunderdome.JiraInstance, error) {
	instances := make([]thunderdome.JiraInstance, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+instanceColumns+` FROM thunderdome.integration_connection
			WHERE user_id = $1 AND `+jiraProviders+` ORDER BY created_at, id;`,
		userID,
	)
	if err != nil {
		return instances, fmt.Errorf("find jira instance by user id query error: %v", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		instance, err := scanInstance(rows)
		if err != nil {
			return instances, fmt.Errorf("find jira instance by user id row scan error: %v", err)
		}
		instances = append(instances, instance)
	}
	if err := rows.Err(); err != nil {
		return instances, fmt.Errorf("find jira instance by user id rows error: %v", err)
	}

	return instances, nil
}

// GetInstanceByID returns a JiraInstance for a given instance ID with its token, for calling Jira with. When the token
// can no longer be decrypted the instance asks to be reconnected and has no token.
func (s *Service) GetInstanceByID(ctx context.Context, instanceID string) (thunderdome.JiraInstance, error) {
	var stored string
	var version int
	instance, err := scanInstance(s.DB.QueryRowContext(ctx,
		`SELECT `+instanceColumns+`, secret, secret_version FROM thunderdome.integration_connection
			WHERE id = $1 AND `+jiraProviders+`;`,
		instanceID,
	), &stored, &version)
	if err != nil {
		return instance, fmt.Errorf("error encountered getting jira_instance %s:  %v", instanceID, err)
	}

	secret, err := integration.OpenSecret(stored, version, s.AESHashKey)
	if err != nil {
		s.Logger.Ctx(ctx).Warn("jira token can't be decrypted, was config.aes_hashkey changed? " + err.Error())
		instance.Status = thunderdome.ConnectionStatusReconnect
		return instance, nil
	}
	instance.AccessToken = secret.Token

	return instance, nil
}

// CreateInstance creates a new JiraInstance.
func (s *Service) CreateInstance(ctx context.Context, userID string, host string, clientMail string, accessToken string, jiraDataCenter bool) (thunderdome.JiraInstance, error) {
	sealed, err := integration.SealSecret(thunderdome.ConnectionSecret{Token: accessToken}, s.AESHashKey)
	if err != nil {
		return thunderdome.JiraInstance{}, fmt.Errorf("error encountered creating jira_instance:  %v", err)
	}
	provider := thunderdome.ProviderJiraCloud
	if jiraDataCenter {
		provider = thunderdome.ProviderJiraDataCenter
	}

	instance, err := scanInstance(s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.integration_connection
			(user_id, provider, name, base_url, api_url, account, secret, secret_version)
			VALUES ($1, $2, $3, $3, $3, $4, $5, $6)
			RETURNING `+instanceColumns+`;`,
		userID, provider, host, clientMail, sealed, integration.SecretVersion,
	))
	if err != nil {
		return instance, fmt.Errorf("error encountered creating jira_instance:  %v", err)
	}

	return instance, nil
}

// UpdateInstance updates an existing JiraInstance.
func (s *Service) UpdateInstance(ctx context.Context, userID string, instanceID string, host string, clientMail string, accessToken string) (thunderdome.JiraInstance, error) {
	sealed, err := integration.SealSecret(thunderdome.ConnectionSecret{Token: accessToken}, s.AESHashKey)
	if err != nil {
		return thunderdome.JiraInstance{}, fmt.Errorf("error encountered updating jira_instance:  %v", err)
	}

	// a name that was only the old address follows the new one
	instance, err := scanInstance(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.integration_connection
			SET name = CASE WHEN name = base_url THEN $2 ELSE name END, base_url = $2, api_url = $2, account = $3,
				secret = $4, secret_version = $5, status = 'ok', last_error = '', expires_at = NULL, updated_at = NOW()
			WHERE id = $1 AND user_id = $6 AND `+jiraProviders+`
			RETURNING `+instanceColumns+`;`,
		instanceID, host, clientMail, sealed, integration.SecretVersion, userID,
	))
	if err != nil {
		return instance, fmt.Errorf("error encountered updating jira_instance:  %v", err)
	}

	return instance, nil
}

// DeleteInstance deletes an existing JiraInstance.
func (s *Service) DeleteInstance(ctx context.Context, userID string, instanceID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.integration_connection WHERE id = $1 AND user_id = $2 AND `+jiraProviders+`;`,
		instanceID, userID)
	if err != nil {
		return fmt.Errorf("delete jira instance query error: %v", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete jira instance rows error: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("delete jira instance expected to affect 1 row, affected %d", rows)
	}

	return nil
}
