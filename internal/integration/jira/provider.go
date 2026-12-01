// Package jira connects to Jira Cloud and Jira Data Center
package jira

import (
	"context"
	"errors"
	"net/http"

	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"

	cloud "github.com/StevenWeathers/thunderdome-planning-poker/internal/atlassian/jira"
	datacenter "github.com/StevenWeathers/thunderdome-planning-poker/internal/atlassian/jiraDataCenter"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Cloud provides Jira Cloud, which signs in with an email and API token
type Cloud struct{}

// Descriptor describes Jira Cloud
func (Cloud) Descriptor() integration.Descriptor {
	return integration.Descriptor{
		ID: thunderdome.ProviderJiraCloud, Name: "Jira Cloud", RequiresHTTPS: true, AccountRequired: true,
	}
}

// Open returns a client for the connection
func (Cloud) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	return verifier(func(ctx context.Context) (thunderdome.ExternalAccount, error) {
		token, err := credentials.Token(ctx)
		if err != nil {
			return thunderdome.ExternalAccount{}, err
		}
		client, err := cloud.New(cloud.Config{
			InstanceHost: conn.APIURL, ClientMail: conn.Account, AccessToken: token, HTTPClient: httpClient,
		})
		if err != nil {
			return thunderdome.ExternalAccount{}, err
		}
		id, name, err := client.Myself(ctx)
		if errors.Is(err, models.ErrUnauthorized) {
			return thunderdome.ExternalAccount{}, errors.Join(thunderdome.ErrConnectionUnauthorized, err)
		}

		return thunderdome.ExternalAccount{ID: id, Name: name}, err
	}), nil
}

// DataCenter provides Jira Data Center, which signs in with a personal access token
type DataCenter struct{}

// Descriptor describes Jira Data Center
func (DataCenter) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderJiraDataCenter, Name: "Jira Data Center"}
}

// Open returns a client for the connection
func (DataCenter) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	return verifier(func(ctx context.Context) (thunderdome.ExternalAccount, error) {
		token, err := credentials.Token(ctx)
		if err != nil {
			return thunderdome.ExternalAccount{}, err
		}
		client, err := datacenter.New(datacenter.Config{
			InstanceHost: conn.APIURL, AccessToken: token, HTTPClient: httpClient,
		})
		if err != nil {
			return thunderdome.ExternalAccount{}, err
		}
		id, name, err := client.Myself(ctx)
		if errors.Is(err, datacenter.ErrUnauthorized) {
			return thunderdome.ExternalAccount{}, errors.Join(thunderdome.ErrConnectionUnauthorized, err)
		}

		return thunderdome.ExternalAccount{ID: id, Name: name}, err
	}), nil
}

type verifier func(ctx context.Context) (thunderdome.ExternalAccount, error)

// Verify checks the credentials by asking who they belong to
func (v verifier) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	return v(ctx)
}
